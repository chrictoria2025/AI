package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials/stscreds"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	ddbtypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/inspector2"
	"github.com/aws/aws-sdk-go-v2/service/inspector2/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/sns"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/crowdstrike/gofalcon/falcon"
	"github.com/crowdstrike/gofalcon/falcon/client/spotlight_vulnerabilities"
	"github.com/crowdstrike/gofalcon/falcon/models"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/sheets/v4"
)

var (
	ErrCVEIdInvalid = errors.New("CVE ID Invalid Format")
	ErrNVDAPI       = errors.New("NVD API Error")
)

// CVE details from NVD NIST API
type CVE struct {
	ResultsPerPage  int    `json:"resultsPerPage"`
	StartIndex      int    `json:"startIndex"`
	TotalResults    int    `json:"totalResults"`
	Format          string `json:"format"`
	Version         string `json:"version"`
	Timestamp       string `json:"timestamp"`
	Vulnerabilities []struct {
		Cve struct {
			ID               string `json:"id"`
			SourceIdentifier string `json:"sourceIdentifier"`
			Published        string `json:"published"`
			LastModified     string `json:"lastModified"`
			VulnStatus       string `json:"vulnStatus"`
			CveTags          []any  `json:"cveTags"`
			Descriptions     []struct {
				Lang  string `json:"lang"`
				Value string `json:"value"`
			} `json:"descriptions"`
			Metrics struct {
				CvssMetricV31 []struct {
					Source   string `json:"source"`
					Type     string `json:"type"`
					CvssData struct {
						Version               string  `json:"version"`
						VectorString          string  `json:"vectorString"`
						AttackVector          string  `json:"attackVector"`
						AttackComplexity      string  `json:"attackComplexity"`
						PrivilegesRequired    string  `json:"privilegesRequired"`
						UserInteraction       string  `json:"userInteraction"`
						Scope                 string  `json:"scope"`
						ConfidentialityImpact string  `json:"confidentialityImpact"`
						IntegrityImpact       string  `json:"integrityImpact"`
						AvailabilityImpact    string  `json:"availabilityImpact"`
						BaseScore             float64 `json:"baseScore"`
						BaseSeverity          string  `json:"baseSeverity"`
					} `json:"cvssData"`
					ExploitabilityScore float64 `json:"exploitabilityScore"`
					ImpactScore         float64 `json:"impactScore"`
				} `json:"cvssMetricV31"`
			} `json:"metrics"`
			Weaknesses []struct {
				Source      string `json:"source"`
				Type        string `json:"type"`
				Description []struct {
					Lang  string `json:"lang"`
					Value string `json:"value"`
				} `json:"description"`
			} `json:"weaknesses"`
			Configurations []struct {
				Nodes []struct {
					Operator string `json:"operator"`
					Negate   bool   `json:"negate"`
					CpeMatch []struct {
						Vulnerable          bool   `json:"vulnerable"`
						Criteria            string `json:"criteria"`
						VersionEndExcluding string `json:"versionEndExcluding,omitempty"`
						MatchCriteriaID     string `json:"matchCriteriaId"`
					} `json:"cpeMatch"`
				} `json:"nodes"`
			} `json:"configurations"`
			References []struct {
				URL    string   `json:"url"`
				Source string   `json:"source"`
				Tags   []string `json:"tags"`
			} `json:"references"`
		} `json:"cve"`
	} `json:"vulnerabilities"`
}

// SNSMessage from CVEReceiver SNS Topic
type SNSMessage struct {
	CVEID  string `json:"CVEID"`
	Sender string `json:"Sender"`
}

// Define a struct to store the bucket name and KMS key ARN for each region
type RegionInfo struct {
	BucketName string
	KmsKeyArn  string
}

// Payload Struct for JIRA Start-----
type Payload struct {
	Fields Fields `json:"fields"`
}

// Fields Struct for JIRA Start-----
type Fields struct {
	Project     Project   `json:"project"`
	Summary     string    `json:"summary"`
	Description string    `json:"description"`
	Issuetype   Issuetype `json:"issuetype"`
	Priority    Priority  `json:"priority"`
}

// Project Struct for JIRA Start-----
type Project struct {
	Key string `json:"key"`
}

// Issuetype Struct for JIRA Start-----
type Issuetype struct {
	Name string `json:"name"`
}

// Priority Struct for JIRA Start-----
type Priority struct {
	Name string `json:"name"`
}

// JiraSecret for JIRA credentials stored in secret manager
type JiraSecret struct {
	Jirausername string `json:"jirausername"`
	Jirapassword string `json:"jirapassword"`
}

// NVDAPIKey struct for secret
type APIKey struct {
	NVDApiKey string `json:"nvdapikey"`
}

// JiraTicket Struct for JIRA Start-----
type JiraTicket struct {
	ID   string `json:"id"`
	Key  string `json:"key"`
	Self string `json:"self"`
}

func Handler(ctx context.Context, event events.SNSEvent) {

	ddbTable := "svmk-secops-cve-receiver-vuln-reporting"
	sname := "JiraAutomationCredentials"

	orgRegionBuckets := make(map[string]map[string]RegionInfo)

	//Initialize the US and EU sub-maps
	orgRegionBuckets["US"] = make(map[string]RegionInfo)
	orgRegionBuckets["EU"] = make(map[string]RegionInfo)

	//us org buckets that will be used to store the inspector reports for the specific vulnerabilities
	orgRegionBuckets["US"]["us-west-2"] = RegionInfo{
		BucketName: "svmk-secops-inspector2-exports",
		KmsKeyArn:  "arn:aws:kms:us-west-2:597570362051:key/5b4411c5-56cd-45ca-8950-6e3f6ab035b8",
	}
	orgRegionBuckets["US"]["ca-central-1"] = RegionInfo{
		BucketName: "svmk-secops-inspector2-exports-ca-central-1",
		KmsKeyArn:  "arn:aws:kms:ca-central-1:597570362051:key/mrk-5d3ba6f00e8c4b27bc26c13b6f5ce2bc",
	}

	orgRegionBuckets["US"]["eu-west-1"] = RegionInfo{
		BucketName: "svmk-secops-inspector2-exports-eu-west-1",
		KmsKeyArn:  "arn:aws:kms:eu-west-1:597570362051:key/mrk-5d3ba6f00e8c4b27bc26c13b6f5ce2bc",
	}

	//eu org bucket that will be used to store the inspector reports for the specific vulnerabilities
	orgRegionBuckets["EU"]["eu-west-1"] = RegionInfo{
		BucketName: "svmk-secops-eu-inspector2-exports-eu-west-1",
		KmsKeyArn:  "arn:aws:kms:eu-west-1:770287052800:key/8f252a67-a8e5-4e12-8e8f-cb1347aa8a85",
	}

	currDate := time.Now().Format("01022006")
	var cveData CVE
	for _, record := range event.Records {
		snsRecord := record.SNS
		var message SNSMessage

		err := json.Unmarshal([]byte(snsRecord.Message), &message)
		if err != nil {
			log.Printf("ERROR: error unmarshalling sns message from CVEReceiver sns topic. Cannot proceed with further processing.")
			return
		}

		log.Printf("Received CVE ID: %s Sender: %s", message.CVEID, message.Sender)

		//Check if CVE ID received is not in the specified format log an error and send an sns message that the CVE ID is not in the specified format and cannot be used for further processing.

		cveData, err = validateCVEID(ctx, message.CVEID)
		if err != nil {
			log.Printf("ERROR: %v", err)

			if errors.Is(err, ErrCVEIdInvalid) {
				//publish sns message for sender notification of invalid CVE
				receiptTopicArn := "arn:aws:sns:us-west-2:597570362051:mntv-secops-audit-cve-confirm-receipt-sns"
				m := fmt.Sprintf("ERROR: CVE ID %s is not in the specified format and cannot be used for further processing", message.CVEID)
				err = publishMessageToSns(ctx, receiptTopicArn, m)
				if err != nil {
					log.Printf("ERROR: %v", err)
					return
				}

				log.Println("Receipt message for invalid CVE ID published to sns successfully.")
				return
			}

		}

		//	Check dynamodb table if we have a record of receiving this CVE before
		//	If we have received this CVE before, we do not need to generate a ticket, google sheet and reports etc since this should have been taken care of

		cveExists, err := checkIfCveExists(ddbTable, message.CVEID)
		if err != nil {
			log.Printf("ERROR: %v", err)
			return
		}

		if cveExists.Item == nil {
			//New CVE tracking and reporting request
			//create a google spreadsheet where the data for this cve will be consolidated
			//the spreadsheet should have 4 sheets * US Org us-west-2 * US Org ca-central-1 * US Org eu-west-1 * EU Org eu-west-1 * Crowdstrike Spotlight

			ss, err := createGoogleSpreadsheet(ctx, message.CVEID)
			if err != nil {
				log.Printf("ERROR: %v", err)
				return
			}

			log.Printf("Google Spreadsheet ID: %s", ss.SpreadsheetId)
			log.Printf("Google Spreadsheet URL: %s", ss.SpreadsheetUrl)

			//add writer permissions to abanerjee@surveymonkey.com and soc team otherwise spreadsheet created by service account is not accessible

			err = addUserPermissions(ctx, ss.SpreadsheetId)
			if err != nil {
				log.Printf("ERROR: %v", err)
				log.Printf("ERROR: User permissions need to be updated for google sheet url: %v. Proceeding with next operations.", ss.SpreadsheetUrl)
			}

			//create master SEC jira task for cve remediation tracking
			t := message.CVEID + " Remediation Tracker"
			cfg, err := config.LoadDefaultConfig(ctx)
			if err != nil {
				log.Printf("Unable to load sdk config: %v", err)
				return
			}
			d := ss.SpreadsheetUrl
			q := "SEC"
			p := "2-Major"
			jira, err := createJiraforVuln(cfg, ctx, sname, t, d, q, p, cveData)
			var jiraurl string
			if err != nil {
				log.Printf("ERROR: %v", err) //continue processing since jira can be created and added later.
			}

			if jira != "" {
				jiraurl = "https://surveymonkey.atlassian.net/browse/" + jira
			}

			//if there is no dynamodb item found for this CVE ID add an item to the table
			//CVEID CREATEDDATE (MMDDYYYY) UPDATEDDATE == CREATEDDATE for PUTITEM use JIRAURL == blank GOOGLESPREADSHEETURL ==blank if not created. this can be added later.
			status := "OPEN"
			err = insertCveId(ctx, ddbTable, message.CVEID, status, currDate, ss.SpreadsheetUrl, ss.SpreadsheetId, jiraurl, cveData)
			if err != nil {
				log.Printf("ERROR: %v", err)
				return
			}
		} else {
			log.Printf("Existing CVE, adhoc reporting request for CVE ID: %v. ", message.CVEID)
			//still generate reports and update ddb item with updated date
			//Update ddb item for CVEID with updateddate value set to curr date.
			err = updateCveUpdatedDate(ctx, ddbTable, message.CVEID, currDate)
			if err != nil {
				log.Printf("ERROR: %v", err)
			}
		}

		for org, regions := range orgRegionBuckets {

			if org == "US" {

				log.Println("Processing Organization: ", org)

				cfg, err := config.LoadDefaultConfig(context.TODO())
				if err != nil {
					log.Fatalf("Unable to load sdk config: %v", err)
				}

				for region, info := range regions {
					//call inspector2 api to createfindingsreport
					err := createFindingsReport(cfg, region, info.BucketName, info.KmsKeyArn, message.CVEID, currDate, org)
					if err != nil {
						log.Printf("ERROR: %v", err)
						return
					}
				}
			} else {
				//assume role into EU Audit account and submit report
				roleToAssume := "arn:aws:iam::770287052800:role/SVMKAdhocInspectorReporting"
				log.Println("Processing Organization: ", org)
				cfg, err := config.LoadDefaultConfig(context.TODO())
				if err != nil {
					log.Fatalf("Unable to load sdk config: %v", err)
				}
				stsSvc := sts.NewFromConfig(cfg)
				creds := stscreds.NewAssumeRoleProvider(stsSvc, roleToAssume)
				cfg.Credentials = aws.NewCredentialsCache(creds)

				for region, info := range regions {

					//call inspector2 api to createfindingsreport
					err := createFindingsReport(cfg, region, info.BucketName, info.KmsKeyArn, message.CVEID, currDate, org)
					if err != nil {
						log.Printf("ERROR: %v", err)
						return
					}
				}
			}
		}

		//query crowdstrike spotlight for vulnerabilities since there spotlight does not have an ootb feature that generates and puts the report in S3
		//s3 bucket to use to store the data arn:aws:s3:::svmk-secops-crwd-spotlight-vuln-data-us-west-2 in us audit acc us-west-2
		vulnData, crwderr := getCrwdSpotlightVulnDataCVE(message.CVEID)
		if crwderr != nil {
			log.Printf("ERROR: %v", crwderr)
			return
		}

		log.Println("Len of Vuln data received: ", len(vulnData))

		if len(vulnData) > 0 {
			//write the data in a csv file
			timestamp := time.Now().Format("20060102-150405")
			csvFileName := fmt.Sprintf("%s-spotlight-data-%s.csv", message.CVEID, timestamp)
			csvData, err := createCSV(vulnData)
			if err != nil {
				log.Printf("ERROR: %v", err)
				return
			}
			log.Println("Write csvData to S3 bucket...")
			//Write the data to S3 bucket arn:aws:s3:::svmk-secops-crwd-spotlight-vuln-data-us-west-2
			crwdbucket := "svmk-secops-crwd-spotlight-vuln-data-us-west-2"
			keyPrefix := fmt.Sprintf("%s/%s/%s", message.CVEID, time.Now().Format("01022006"), csvFileName)
			if err := uploadToS3(ctx, crwdbucket, keyPrefix, csvData); err != nil {
				log.Printf("ERROR: %v", err)
				return
			}
			log.Println("csvData written to S3 bucket successfully...")
		} else {
			log.Println("Crowdstrike spotlight did not return any data for CVE ID: ", message.CVEID)
		}

		//send an sns message to confirm receipt and processing of the CVE.
		if message.Sender == "xsoar" || message.Sender == "" {
			receiptTopicArn := "arn:aws:sns:us-west-2:597570362051:mntv-secops-audit-cve-confirm-receipt-sns"
			m := fmt.Sprintf("Confirming receipt of CVE ID: %s, from %s, tracking and initial report generation is being processed.", message.CVEID, message.Sender)
			err = publishMessageToSns(ctx, receiptTopicArn, m)
			if err != nil {
				log.Printf("ERROR: %v", err)
				return
			}

			log.Println("Receipt message published to sns successfully.")
		} else if message.Sender == "vulnreportrefresher" {
			receiptTopicArn := "arn:aws:sns:us-west-2:597570362051:mntv-secops-audit-cve-refresher-confirm-processing-sns"
			m := fmt.Sprintf("Confirming receipt of CVE ID: %s, from %s, tracking and initial report generation is being processed.", message.CVEID, message.Sender)
			err = publishMessageToSns(ctx, receiptTopicArn, m)
			if err != nil {
				log.Printf("ERROR: %v", err)
				return
			}

			log.Println("Receipt message published to sns successfully.")
		}

	}

}

func validateCVEID(ctx context.Context, cveid string) (CVE, error) {

	var cveData CVE

	//	CVE ID Specification source: https://www.cve.org/about/Process
	//	CVE IDs should adhere to the following format:
	//	CVE prefix + Year + Arbitrary Digits
	//	The “Year” portion is the year that the CVE ID was reserved or the year the vulnerability was made public.
	//	The year portion is not used to indicate when the vulnerability was discovered.

	//	The “Arbitrary Digits,” or sequence number portion, can include four or more digits in the sequence number portion of the ID.
	//	For example, CVE-YYYY-NNNN with four digits in the sequence number, CVE-YYYY-NNNNNNN with seven digits in the sequence number, etc.
	//	There is no limit on the number of arbitrary digits.

	re := regexp.MustCompile(`^CVE-\d{4}-\d+$`)

	if !re.MatchString(cveid) {
		return CVE{}, ErrCVEIdInvalid
	}

	//Call NVD API to get more details about the CVE ID
	//API Endpoint: https://services.nvd.nist.gov/rest/json/cves/2.0
	//API Docs: https://nvd.nist.gov/developers/vulnerabilities
	//API Key: Stored in Secrets Manager US Audit Account.
	sname := "NVDApiKey"
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return CVE{}, err
	}

	nvdApiKeySecret, err := getSecret(cfg, ctx, sname)
	if err != nil {
		log.Printf("ERROR: Getting NVD API Key from Secrets Manager %v", err)
		return CVE{}, err
	}

	var k APIKey
	err = json.Unmarshal([]byte(nvdApiKeySecret), &k)
	if err != nil {
		return CVE{}, err
	}

	apikey := k.NVDApiKey
	//format : https://services.nvd.nist.gov/rest/json/cves/2.0?cveId=CVE-2024-38063
	url := fmt.Sprintf("https://services.nvd.nist.gov/rest/json/cves/2.0?cveId=%s", cveid)

	log.Println("URL: ", url)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return CVE{}, err
	}

	req.Header.Add("apiKey", apikey)

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		return CVE{}, err
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return CVE{}, err
	}

	log.Println("NVD Response Body: ", string(body))

	err = json.Unmarshal(body, &cveData)
	if err != nil {
		return CVE{}, ErrNVDAPI
	}

	return cveData, nil
}

func publishMessageToSns(ctx context.Context, topicArn, message string) error {
	//load config
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return err
	}
	//Create an sns client
	snsClient := sns.NewFromConfig(cfg)

	//Create the input for the Publish operation
	input := &sns.PublishInput{
		Message:  aws.String(message),
		TopicArn: aws.String(topicArn),
	}

	//Publish the message to SNS topic
	_, err = snsClient.Publish(ctx, input)
	if err != nil {
		return err
	}

	return nil

}

func addUserPermissions(ctx context.Context, sid string) error {
	driveService, err := drive.NewService(ctx)
	if err != nil {
		return err
	}

	//add writer permissions to SOC team and abanerjee

	emails := []string{
		"abanerjee@surveymonkey.com",
		"jchen@surveymonkey.com",
		"nathanw@surveymonkey.com",
		"sjangid@surveymonkey.com",
	}

	for _, email := range emails {
		log.Println("Updating permissions for: ", email)
		permission := &drive.Permission{
			Type:         "user",
			EmailAddress: email,
			Role:         "writer",
		}

		_, err = driveService.Permissions.Create(sid, permission).Do()
		if err != nil {
			return err
		}

		log.Println("Google spreadsheet permissions updated.")
	}

	return nil

}

func createGoogleSpreadsheet(ctx context.Context, cveid string) (*sheets.Spreadsheet, error) {
	t := cveid + " Remediation Tracker"

	sheetsService, err := sheets.NewService(ctx)
	if err != nil {
		return nil, err
	}

	spreadsheet := &sheets.Spreadsheet{
		Properties: &sheets.SpreadsheetProperties{
			Title: t,
		},
		Sheets: []*sheets.Sheet{
			{
				Properties: &sheets.SheetProperties{
					Title: "US Org us-west-2",
				},
			},
			{
				Properties: &sheets.SheetProperties{
					Title: "US Org ca-central-1",
				},
			},
			{
				Properties: &sheets.SheetProperties{
					Title: "US Org eu-west-1",
				},
			},
			{
				Properties: &sheets.SheetProperties{
					Title: "EU Org eu-west-1",
				},
			},
			{
				Properties: &sheets.SheetProperties{
					Title: "Crowdstrike Spotlight",
				},
			},
		},
	}

	createSpreadsheetCall := sheetsService.Spreadsheets.Create(spreadsheet)
	createdSpreadsheet, err := createSpreadsheetCall.Do()
	if err != nil {
		return nil, err
	}

	return createdSpreadsheet, nil
}

func updateCveUpdatedDate(ctx context.Context, ddbTable, cveid, currDate string) error {
	//load config
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return err
	}

	ddbsvc := dynamodb.NewFromConfig(cfg)
	//Create updateitem input
	input := &dynamodb.UpdateItemInput{
		TableName: aws.String(ddbTable),
		Key: map[string]ddbtypes.AttributeValue{
			"PK": &ddbtypes.AttributeValueMemberS{Value: cveid},
		},
		UpdateExpression: aws.String("SET UpdatedDate = :updatedDate"),
		ExpressionAttributeValues: map[string]ddbtypes.AttributeValue{
			":updatedDate": &ddbtypes.AttributeValueMemberS{Value: currDate},
		},
	}

	//Call UpdateItem
	_, err = ddbsvc.UpdateItem(ctx, input)
	if err != nil {
		return err
	}

	log.Printf("CVEID: %v adhoc reporting request updated successfully.", cveid)

	return nil
}

func insertCveId(ctx context.Context, ddbTable, cveid, status, currDate, ss, ssid, jurl string, cveData CVE) error {
	//load config
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return err
	}

	ddbsvc := dynamodb.NewFromConfig(cfg)

	var cveDesc, baseScoreStr, baseSeverity, confidentialityImpact, integrityImpact, availabilityImpact, docUrl, source string
	//var baseScore float64

	for _, c := range cveData.Vulnerabilities {
		for _, d := range c.Cve.Descriptions {
			if d.Lang == "en" {
				cveDesc = d.Value
				break
			}
		}

		for _, m := range c.Cve.Metrics.CvssMetricV31 {
			//baseScore = m.CvssData.BaseScore
			baseScoreStr = fmt.Sprintf("%f", m.CvssData.BaseScore)
			baseSeverity = m.CvssData.BaseSeverity
			confidentialityImpact = m.CvssData.ConfidentialityImpact
			integrityImpact = m.CvssData.IntegrityImpact
			availabilityImpact = m.CvssData.AvailabilityImpact
		}

		for _, r := range c.Cve.References {
			docUrl = r.URL
			source = r.Source
		}
	}

	putItemInput := &dynamodb.PutItemInput{
		TableName: aws.String(ddbTable),
		Item: map[string]ddbtypes.AttributeValue{
			"PK":                    &ddbtypes.AttributeValueMemberS{Value: cveid},
			"Description":           &ddbtypes.AttributeValueMemberS{Value: cveDesc},
			"Status":                &ddbtypes.AttributeValueMemberS{Value: status},
			"CreatedDate":           &ddbtypes.AttributeValueMemberS{Value: currDate},
			"UpdatedDate":           &ddbtypes.AttributeValueMemberS{Value: currDate},
			"JiraIssueURL":          &ddbtypes.AttributeValueMemberS{Value: jurl},
			"GoogleSpreadsheetURL":  &ddbtypes.AttributeValueMemberS{Value: ss},
			"GoogleSpreadsheetID":   &ddbtypes.AttributeValueMemberS{Value: ssid},
			"BaseScore":             &ddbtypes.AttributeValueMemberS{Value: baseScoreStr},
			"BaseSeverity":          &ddbtypes.AttributeValueMemberS{Value: baseSeverity},
			"ConfidentialityImpact": &ddbtypes.AttributeValueMemberS{Value: confidentialityImpact},
			"IntegrityImpact":       &ddbtypes.AttributeValueMemberS{Value: integrityImpact},
			"AvailabilityImpact":    &ddbtypes.AttributeValueMemberS{Value: availabilityImpact},
			"DocUrl":                &ddbtypes.AttributeValueMemberS{Value: docUrl},
			"Source":                &ddbtypes.AttributeValueMemberS{Value: source},
		},
	}

	_, err = ddbsvc.PutItem(ctx, putItemInput)
	if err != nil {
		return err
	}

	log.Printf("CVEID: %v adhoc reporting request inserted successfully.", cveid)

	return nil

}

func checkIfCveExists(ddbTable, cveid string) (*dynamodb.GetItemOutput, error) {
	//load config
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		return nil, err
	}

	ddbsvc := dynamodb.NewFromConfig(cfg)
	//Check if item exists
	getItemInput := &dynamodb.GetItemInput{
		TableName: aws.String(ddbTable),
		Key: map[string]ddbtypes.AttributeValue{
			"PK": &ddbtypes.AttributeValueMemberS{Value: cveid},
		},
	}

	getItemOutput, err := ddbsvc.GetItem(context.TODO(), getItemInput)
	if err != nil {
		return nil, err
	}

	return getItemOutput, nil
}

func uploadToS3(ctx context.Context, crwdbucket, keyPrefix string, csvData []byte) error {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatalf("Unable to load sdk config: %v", err)
	}

	s3Client := s3.NewFromConfig(cfg)
	_, err = s3Client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(crwdbucket),
		Key:    aws.String(keyPrefix),
		Body:   bytes.NewReader(csvData),
	})
	return err
}

func createCSV(vulnData []*models.DomainBaseAPIVulnerabilityV2) ([]byte, error) {
	log.Println("In createCSV...")
	buf := new(bytes.Buffer)
	w := csv.NewWriter(buf)
	log.Println("csv new writer is ready...")
	//Write CSV Header
	header := []string{
		"Aid",
		"Host Name",
		"Cid",
		"CreatedTimestamp",
		"ID",
		"Status",
		"UpdatedTimestamp",
	}

	if err := w.Write(header); err != nil {
		return nil, err
	}

	log.Println("Header is written...Records to write: ", len(vulnData))
	//Write the CSV records
	for _, vuln := range vulnData {

		ct := ""
		if vuln.CreatedTimestamp != nil {
			ct = *vuln.CreatedTimestamp
		}

		record := []string{
			*vuln.Aid,
			*vuln.HostInfo.Hostname,
			*vuln.Cid,
			ct,
			*vuln.ID,
			*vuln.Status,
			*vuln.UpdatedTimestamp,
		}

		if err := w.Write(record); err != nil {
			return nil, err
		}

	}

	w.Flush()
	return buf.Bytes(), nil
}

func getCrwdSpotlightVulnDataCVE(cveid string) (vulnData []*models.DomainBaseAPIVulnerabilityV2, e error) {
	ctx := context.Background()
	var allVulns []*models.DomainBaseAPIVulnerabilityV2
	//Initialize a falcon client
	falconClient, err := falcon.NewClient(
		&falcon.ApiConfig{
			ClientSecret: "1ScgVL9Q47Cp0JoPXOkiMWt2s86xYFjBm3nZ5bTd",
			ClientId:     "e9cef567e5d046e4853c9998fe8c1f55",
			Cloud:        falcon.Cloud("us-1"),
			Context:      ctx,
		},
	)

	if err != nil {
		return nil, err
	}

	gvp := &spotlight_vulnerabilities.CombinedQueryVulnerabilitiesParams{
		// filter to only generate report on the cve id and status not closed
		Filter:  fmt.Sprintf("cve.id:'%s'+status:'open'", cveid),
		Context: ctx,
		After:   nil,
		//Adding Host Info and CVE info in Facet for API to return
		Facet: []string{"cve", "host_info"},
	}

	//for loop accounting for paginated results

	for {

		res, err := falconClient.SpotlightVulnerabilities.CombinedQueryVulnerabilities(gvp)
		if err != nil {
			log.Printf("ERROR: %v", err)
			return nil, err
		}

		log.Println("Resources returned: ", len(res.Payload.Resources))
		log.Println("Value of After: ", *res.Payload.Meta.Pagination.After)

		if len(res.Payload.Resources) > 0 {
			allVulns = append(allVulns, res.Payload.Resources...)
		}

		if *res.Payload.Meta.Pagination.After == "" || len(res.Payload.Resources) == 0 {
			break
		}

		if *res.Payload.Meta.Pagination.Limit > int32(len(res.Payload.Resources)) {
			//Less items than limit == last batch
			break
		} else {
			gvp.After = res.Payload.Meta.Pagination.After //test next
			log.Println("Value of gvp After: ", *gvp.After)
		}

	}

	return allVulns, nil
}

func createFindingsReport(cfg aws.Config, region, b, k, m, d, org string) error {
	//Update the config region with the processing region
	cfg.Region = region

	//Create inspector2 client
	svc := inspector2.NewFromConfig(cfg)

	//Create the report request
	input := &inspector2.CreateFindingsReportInput{
		ReportFormat: types.ReportFormatCsv,
		S3Destination: &types.Destination{
			BucketName: aws.String(b),                          //info.BucketName
			KmsKeyArn:  aws.String(k),                          //info.KmsKeyArn
			KeyPrefix:  aws.String(fmt.Sprintf("%s/%s", m, d)), //key prefix should be CVEID/MMDDYYYY and pass message.CVEID, currDate from caller
		},
		FilterCriteria: &types.FilterCriteria{
			VulnerabilityId: []types.StringFilter{
				types.StringFilter{
					Comparison: types.StringComparisonEquals,
					Value:      aws.String(m),
				},
			},
		},
	}

	//Call the CreateFindingsReport API
	resp, err := svc.CreateFindingsReport(context.TODO(), input)
	if err != nil {
		return err
	}

	log.Printf("Report generation initiated for org %s region %s: Report ID: %s\n", org, region, *resp.ReportId)
	return nil
}

func getSecret(cfg aws.Config, ctx context.Context, sname string) (string, error) {

	var secretString string
	secretName := sname

	//Create a Secrets Manager client
	svc := secretsmanager.NewFromConfig(cfg)
	input := &secretsmanager.GetSecretValueInput{
		SecretId:     aws.String(secretName),
		VersionStage: aws.String("AWSCURRENT"), // VersionStage defaults to AWSCURRENT if unspecified
	}

	result, err := svc.GetSecretValue(ctx, input)
	if err != nil {
		log.Printf("ERROR: getSecret: Error retrieving Jira secret from Secrets Manager %v", err)
		return "", err
	}

	if result.SecretString != nil {
		secretString = *result.SecretString
	}
	return secretString, nil
}

func createJiraforVuln(cfg aws.Config, ctx context.Context, sname, t, d, q, p string, cveData CVE) (string, error) {
	log.Println("In createJiraforVuln")
	var data interface{}

	var cveDesc, baseScoreStr, baseSeverity, confidentialityImpact, integrityImpact, availabilityImpact, docUrl, source string
	//var baseScore float64

	for _, c := range cveData.Vulnerabilities {
		for _, d := range c.Cve.Descriptions {
			if d.Lang == "en" {
				cveDesc = d.Value
				break
			}
		}

		for _, m := range c.Cve.Metrics.CvssMetricV31 {
			//baseScore = m.CvssData.BaseScore
			baseScoreStr = fmt.Sprintf("%f", m.CvssData.BaseScore)
			baseSeverity = m.CvssData.BaseSeverity
			confidentialityImpact = m.CvssData.ConfidentialityImpact
			integrityImpact = m.CvssData.IntegrityImpact
			availabilityImpact = m.CvssData.AvailabilityImpact
		}

		for _, r := range c.Cve.References {
			docUrl = r.URL
			source = r.Source
		}
	}

	addlCveDesc := fmt.Sprintf("Description: %s\n Source: %s\n Documentation URL: %s\n CVSS3 Base Score: %s\n  Base Severity: %s\n SVMK Impacted Resources Data: %s\n Confidentiality Impact: %s\n Integrity Impact: %s\n Availability Impact: %s\n", cveDesc, source, docUrl, baseScoreStr, baseSeverity, d, confidentialityImpact, integrityImpact, availabilityImpact)

	switch q {
	default:
		data = Payload{
			Fields{
				Project:     Project{Key: q}, //should be SEC in this case
				Summary:     t,               //should be CVE ID + "Remediation Tracker"
				Description: addlCveDesc,     //should link the google spreadsheet for the CVE ID and other CVE Data from NVD API
				Issuetype:   Issuetype{Name: "Task"},
				Priority:    Priority{Name: p}, //Set Major for now
			},
		}
	}

	payloadBytes, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	body := bytes.NewReader(payloadBytes)
	req, err := http.NewRequest("POST", "https://surveymonkey.atlassian.net/rest/api/2/issue/", body)
	if err != nil {
		return "", err
	}

	//Calling Secrets Manager
	s, gsecerr := getSecret(cfg, ctx, sname)
	if gsecerr != nil {
		return "", gsecerr
	}

	var j JiraSecret
	err = json.Unmarshal([]byte(s), &j)
	if err != nil {
		return "", err
	}

	ju := j.Jirausername
	jp := j.Jirapassword
	req.SetBasicAuth(ju, jp)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}

	log.Print("-----JIRA response-----")
	defer resp.Body.Close()
	respbody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	log.Print(string(respbody))
	var ticket JiraTicket
	err = json.Unmarshal(respbody, &ticket)
	if err != nil {
		return "", err
	}

	jiraIssueKey := ticket.Key
	return jiraIssueKey, nil
}

func main() {
	lambda.Start(Handler)
}
