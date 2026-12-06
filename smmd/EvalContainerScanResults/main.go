package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"strconv"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/codepipeline"
	"github.com/aws/aws-sdk-go-v2/service/codepipeline/types"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	ddbtypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type InspectorScanResults struct {
	ScanStatus            string `json:"scan-status"`
	RepositoryName        string `json:"repository-name"`
	FindingSeverityCounts struct {
		Critical int `json:"CRITICAL"`
		High     int `json:"HIGH"`
		Medium   int `json:"MEDIUM"`
		Total    int `json:"TOTAL"`
	} `json:"finding-severity-counts"`
	ImageDigest string   `json:"image-digest"`
	ImageTags   []string `json:"image-tags"`
}

//Handler is called from main - below snippet is for an event from EventBridge rule
func Handler(ctx context.Context, event events.CloudWatchEvent) {

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatalf("Unable to load SDK config, %v", err)
	}

	cpsvc := codepipeline.NewFromConfig(cfg)

	log.Print(string(event.Detail))
	CRITICAL, _ := strconv.Atoi(os.Getenv("Critical_Finding_Threshold"))
	HIGH, _ := strconv.Atoi(os.Getenv("High_Finding_Threshold"))
	MEDIUM, _ := strconv.Atoi(os.Getenv("Medium_Finding_Threshold"))
	LOW, _ := strconv.Atoi(os.Getenv("Low_Finding_Threshold"))

	log.Println("Critical Vulnerabilities Threshold: ", CRITICAL)
	log.Println("High Vulnerabilities Threshold: ", HIGH)
	log.Println("Medium Vulnerabilities Threshold: ", MEDIUM)
	log.Println("Low Vulnerabilities Threshold: ", LOW)

	var inspectorscanresults InspectorScanResults
	err = json.Unmarshal([]byte(string(event.Detail)), &inspectorscanresults)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	imagedigest := inspectorscanresults.ImageDigest
	//get pipeline details from ddb and populate the fields below and update codepipeline
	ddbop, err := retrieveImageApprovalDetails(ctx, cfg, imagedigest)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	if len(ddbop.Item) > 0 {
		item := struct {
			Pipeline       string `dynamodbav:"pipeline"`
			Token          string `dynamodbav:"token"`
			Stage          string `dynamodbav:"stage"`
			ApprovalAction string `dynamodbav:"approvalaction"`
		}{}

		err := attributevalue.UnmarshalMap(ddbop.Item, &item)
		if err != nil {
			log.Fatalf("ERROR: Attribute unmarshal failed, %v", err)
		}

		if inspectorscanresults.FindingSeverityCounts.Critical <= CRITICAL && inspectorscanresults.FindingSeverityCounts.High <= HIGH && inspectorscanresults.FindingSeverityCounts.Medium <= MEDIUM {
			pari := &codepipeline.PutApprovalResultInput{
				ActionName:   aws.String(item.ApprovalAction),
				PipelineName: aws.String(item.Pipeline),
				Result: &types.ApprovalResult{
					Status:  "Approved",
					Summary: aws.String("Vulnerability threshold not exceeded, assessed by Inspectorv2"),
				},
				StageName: aws.String(item.Stage),
				Token:     aws.String(item.Token),
			}

			_, err := cpsvc.PutApprovalResult(ctx, pari)
			if err != nil {
				log.Fatalf("ERROR: %v", err)
			}
		} else {
			pari := &codepipeline.PutApprovalResultInput{
				ActionName:   aws.String(item.ApprovalAction),
				PipelineName: aws.String(item.Pipeline),
				Result: &types.ApprovalResult{
					Status:  "Rejected",
					Summary: aws.String("Vulnerability threshold exceeded, assessed by Inspectorv2"),
				},
				StageName: aws.String(item.Stage),
				Token:     aws.String(item.Token),
			}

			_, err := cpsvc.PutApprovalResult(ctx, pari)
			if err != nil {
				log.Fatalf("ERROR: %v", err)
			}
		}
	}
	//else no need to do anything
}

func retrieveImageApprovalDetails(ctx context.Context, cfg aws.Config, imagedigest string) (*dynamodb.GetItemOutput, error) {
	dynamosvc := dynamodb.NewFromConfig(cfg)
	pk := "APP#CONTAINERAPPROVALS"
	sk := "IMAGEDIGEST#" + imagedigest
	table := "dynamo"

	input := &dynamodb.GetItemInput{
		TableName: aws.String(table),
		Key: map[string]ddbtypes.AttributeValue{
			"PK": &ddbtypes.AttributeValueMemberS{Value: pk},
			"SK": &ddbtypes.AttributeValueMemberS{Value: sk},
		},
	}

	output, err := dynamosvc.GetItem(ctx, input)
	if err != nil {
		log.Printf("ERROR: %v", err)
		return nil, err
	}
	return output, nil
}

func main() {
	lambda.Start(Handler)
}
