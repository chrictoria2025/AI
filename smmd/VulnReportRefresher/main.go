package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials/stscreds"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	ddbtypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"google.golang.org/api/sheets/v4"
)

type CVEAttributes struct {
	GoogleSpreadsheetID  string `dynamodbav:"GoogleSpreadsheetID"`
	GoogleSpreadsheetURL string `dynamodbav:"GoogleSpreadsheetURL"`
	JiraIssueURL         string `dynamodbav:"JiraIssueURL"`
}

type S3Event struct {
	Version string `json:"version"`
	Bucket  struct {
		Name string `json:"name"`
	} `json:"bucket"`
	Object struct {
		Key       string `json:"key"`
		Size      int    `json:"size"`
		Etag      string `json:"etag"`
		Sequencer string `json:"sequencer"`
	} `json:"object"`
	RequestID       string `json:"request-id"`
	Requester       string `json:"requester"`
	SourceIPAddress string `json:"source-ip-address"`
	Reason          string `json:"reason"`
}

func Handler(ctx context.Context, event events.CloudWatchEvent) {

	log.Println(string(event.Detail))
	var s3Event S3Event
	var cveAtt CVEAttributes
	err := json.Unmarshal(event.Detail, &s3Event)
	if err != nil {
		log.Printf("ERROR: %v", err)
		return
	}

	b := s3Event.Bucket.Name
	k := s3Event.Object.Key
	log.Printf("Bucket: %s", b)
	log.Printf("Key: %s", k)

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Printf("ERROR: Unable to load sdk config: %v", err)
		return
	}

	dynamoClient := dynamodb.NewFromConfig(cfg)
	ddbTable := "svmk-secops-cve-receiver-vuln-reporting"

	//extract CVE ID from object key
	cveid := strings.Split(k, "/")[0]

	ddbgio, err := checkIfCveExists(ddbTable, dynamoClient, cveid)
	if err != nil {
		log.Printf("ERROR: %v", err)
		return
	}

	if ddbgio.Item != nil {
		err = attributevalue.UnmarshalMap(ddbgio.Item, &cveAtt)
		if err != nil {
			log.Printf("ERROR: %v", err)
			return
		}

		log.Println("CVE ID: ", cveid)
		log.Println("Google Spreadsheet ID: ", cveAtt.GoogleSpreadsheetID)
		log.Println("Google Spreadsheet URL: ", cveAtt.GoogleSpreadsheetURL)
		log.Println("Jira Issue URL: ", cveAtt.JiraIssueURL)
	} else {
		log.Println("No data for CVEID found in dynamodb cannot proceed.")
		return
	}

	s3Client, err := createS3Client(ctx, b)
	if err != nil {
		log.Printf("ERROR: %v", err)
		return
	}

	//Read the contents of the S3 object key
	records, err := readCSVFromS3(ctx, s3Client, b, k)
	if err != nil {
		log.Printf("ERROR: %v", err)
		return
	}

	var sheetName string

	switch b {
	case "svmk-secops-inspector2-exports":
		sheetName = "US Org us-west-2"
	case "svmk-secops-crwd-spotlight-vuln-data-us-west-2":
		sheetName = "Crowdstrike Spotlight"
	case "svmk-secops-inspector2-exports-ca-central-1":
		sheetName = "US Org ca-central-1"
	case "svmk-secops-inspector2-exports-eu-west-1":
		sheetName = "US Org eu-west-1"
	case "svmk-secops-eu-inspector2-exports-eu-west-1":
		sheetName = "EU Org eu-west-1"
	default:
		sheetName = "Sheet1"
	}

	err = writeToGoogleSheet(ctx, cveAtt.GoogleSpreadsheetID, sheetName, records, cveid)
	if err != nil {
		log.Printf("ERROR: %v", err)
		return
	}

}

func writeToGoogleSheet(ctx context.Context, ssid string, sheetName string, records [][]string, cveid string) error {
	sheetsService, err := sheets.NewService(ctx)
	if err != nil {
		return err
	}

	//Get the spreadsheet by ID
	spreadsheet, err := sheetsService.Spreadsheets.Get(ssid).Do()
	if err != nil {
		return err
	}

	//current spreadsheet title
	//currentTitle := spreadsheet.Properties.Title

	//new spreadsheet title
	newTitle := fmt.Sprintf("%s report - updated on %s", cveid, time.Now().Format("01022006"))

	var sheetID int64 = -1
	for _, sheet := range spreadsheet.Sheets {
		if sheet.Properties.Title == sheetName {
			sheetID = sheet.Properties.SheetId
			break
		}
	}

	//If sheetID is not -1 (invalid sheetID) delete the sheetID we have from the block above that matched the sheet name, we will add the sheet back with new data.

	if sheetID != -1 {
		deleteRequest := &sheets.Request{
			DeleteSheet: &sheets.DeleteSheetRequest{
				SheetId: sheetID,
			},
		}

		_, err = sheetsService.Spreadsheets.BatchUpdate(ssid, &sheets.BatchUpdateSpreadsheetRequest{
			Requests: []*sheets.Request{deleteRequest},
		}).Do()
		if err != nil {
			return err
		}
	}

	//Add a new sheet with the sheetName
	addRequest := &sheets.Request{
		AddSheet: &sheets.AddSheetRequest{
			Properties: &sheets.SheetProperties{
				Title: sheetName,
			},
		},
	}

	_, err = sheetsService.Spreadsheets.BatchUpdate(ssid, &sheets.BatchUpdateSpreadsheetRequest{
		Requests: []*sheets.Request{addRequest},
	}).Do()
	if err != nil {
		return err
	}

	//write new data
	var data [][]interface{}

	//loop over each row in records
	for _, record := range records {
		//convert each []string to []interface{}
		row := make([]interface{}, len(record))
		for i, v := range record {
			row[i] = v
		}

		data = append(data, row)
	}

	valueRange := &sheets.ValueRange{
		Values: data,
	}

	writeRange := fmt.Sprintf("%s!A1", sheetName)

	_, err = sheetsService.Spreadsheets.Values.Update(ssid, writeRange, valueRange).ValueInputOption("RAW").Do()
	if err != nil {
		return err
	}

	//Update the spreadsheet title (Get current spreadsheet title and append " - updated on mmddyyyy UTC")

	//Prepare the update request
	updateRequest := &sheets.SpreadsheetProperties{
		Title: newTitle,
	}

	//Create the update request
	request := &sheets.BatchUpdateSpreadsheetRequest{
		Requests: []*sheets.Request{
			{
				UpdateSpreadsheetProperties: &sheets.UpdateSpreadsheetPropertiesRequest{
					Properties: updateRequest,
					Fields:     "title",
				},
			},
		},
	}

	//Execute the spreadsheet title update request
	_, err = sheetsService.Spreadsheets.BatchUpdate(ssid, request).Do()
	if err != nil {
		log.Printf("ERROR: %v", err)
	}

	log.Printf("Google Spreadsheet %s SheetName %s updated successfully", ssid, sheetName)
	log.Printf("Google Spreadsheet title has been updated to: %s\n", newTitle)
	return nil
}

func readCSVFromS3(ctx context.Context, s3Client *s3.Client, b, k string) ([][]string, error) {
	getobjoutput, err := s3Client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(b),
		Key:    aws.String(k),
	})
	if err != nil {
		log.Printf("ERROR: %v", err)
		return nil, err
	}

	defer getobjoutput.Body.Close()

	//Read the csv content
	reader := csv.NewReader(getobjoutput.Body)
	records, err := reader.ReadAll()
	if err != nil {
		log.Printf("ERROR: %v", err)
		return nil, err
	}

	return records, nil
}

func createS3Client(ctx context.Context, b string) (*s3.Client, error) {

	switch b {
	case "svmk-secops-inspector2-exports", "svmk-secops-crwd-spotlight-vuln-data-us-west-2":
		cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("us-west-2"))
		if err != nil {
			log.Printf("ERROR: Unable to load sdk config: %v", err)
			return nil, err
		}
		return s3.NewFromConfig(cfg), nil
	case "svmk-secops-inspector2-exports-ca-central-1":
		cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("ca-central-1"))
		if err != nil {
			log.Printf("ERROR: Unable to load sdk config: %v", err)
			return nil, err
		}
		return s3.NewFromConfig(cfg), nil
	case "svmk-secops-inspector2-exports-eu-west-1":
		cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("eu-west-1"))
		if err != nil {
			log.Printf("ERROR: Unable to load sdk config: %v", err)
			return nil, err
		}
		return s3.NewFromConfig(cfg), nil
	case "svmk-secops-eu-inspector2-exports-eu-west-1":
		//this bucket is in EU audit and lambda needs to assume role
		cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("eu-west-1"))
		if err != nil {
			log.Printf("ERROR: Unable to load sdk config: %v", err)
			return nil, err
		}
		stsClient := sts.NewFromConfig(cfg)
		roleArn := "arn:aws:iam::770287052800:role/SVMKAdhocInspectorReporting"
		creds := stscreds.NewAssumeRoleProvider(stsClient, roleArn)
		cfg.Credentials = aws.NewCredentialsCache(creds)
		return s3.NewFromConfig(cfg), nil
	default:
		return nil, fmt.Errorf("nnknown bucket: %s", b)

	}

}

func checkIfCveExists(ddbTable string, dynamoClient *dynamodb.Client, cveid string) (*dynamodb.GetItemOutput, error) {
	//Check if item exists
	getItemInput := &dynamodb.GetItemInput{
		TableName: aws.String(ddbTable),
		Key: map[string]ddbtypes.AttributeValue{
			"PK": &ddbtypes.AttributeValueMemberS{Value: cveid},
		},
	}

	getItemOutput, err := dynamoClient.GetItem(context.TODO(), getItemInput)
	if err != nil {
		return nil, err
	}

	return getItemOutput, nil
}

func main() {
	lambda.Start(Handler)
}
