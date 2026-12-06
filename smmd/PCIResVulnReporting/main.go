package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"strings"
	"time"

	"text/template"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials/stscreds"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/securityhub"
	"github.com/aws/aws-sdk-go-v2/service/securityhub/types"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"google.golang.org/api/sheets/v4"
)

var rows int64
var reqs []*sheets.Request

// InspectorFinding simplified data struct to store one finding from Inspector
type InspectorFinding struct {
	FindingID       string
	AWSAccount      string
	CreatedAt       string
	UpdatedAt       string
	FirstObservedAt string
	LastObservedAt  string
	Title           string
	Description     string
	RemediationRec  string
	Resources       []types.Resource
	Vulnerabilities []types.Vulnerability
	Severity        types.SeverityLabel
	Age             int
}

// Payload Struct for JIRA Start-----
type Payload struct {
	Fields Fields `json:"fields"`
}

// AWSPayload Struct for AWS Jira
type AWSPayload struct {
	AWSFields AWSFields `json:"fields"`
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

// Fields Struct for JIRA Start-----
type Fields struct {
	Project     Project   `json:"project"`
	Summary     string    `json:"summary"`
	Description string    `json:"description"`
	Issuetype   Issuetype `json:"issuetype"`
	Priority    Priority  `json:"priority"`
}

// AWSFields Struct for AWS project
type AWSFields struct {
	Project            Project            `json:"project"`
	Summary            string             `json:"summary"`
	Description        string             `json:"description"`
	Issuetype          Issuetype          `json:"issuetype"`
	Priority           Priority           `json:"priority"`
	RequestingOrg      RequestingOrg      `json:"customfield_25002"`
	PlannedvsUnplanned PlannedvsUnplanned `json:"customfield_25003"`
}

// RequestingOrg new field
type RequestingOrg struct {
	ID    string `json:"id"`
	Value string `json:"value"`
}

// PlannedvsUnplanned new field
type PlannedvsUnplanned struct {
	ID    string `json:"id"`
	Value string `json:"value"`
}

// JiraTicket Struct for JIRA Start-----
type JiraTicket struct {
	ID   string `json:"id"`
	Key  string `json:"key"`
	Self string `json:"self"`
}

//Structs for JIRA End------

// JiraSecret for JIRA credentials stored in secret manager
type JiraSecret struct {
	Jirausername string `json:"jirausername"`
	Jirapassword string `json:"jirapassword"`
}

// LogScaleSecret for JIRA credentials stored in secret manager
type LogScaleSecret struct {
	Token string `json:"token"`
}

// Logscale request body
type RequestBody struct {
	QueryString string `json:"queryString"`
	// Start and End can be added default is 24 hours - https://library.humio.com/logscale-api/api-search-timespec.html#api-search-timespec-relative-time
	// Start       string `json:"start"`	// 30days
	// End         string `json:"end"`		// now
}

func Handler(ctx context.Context, event events.CloudWatchEvent) {

	inspecFindings := []InspectorFinding{}
	logscaleqryusurl := "https://momentive.logscale.us-1.crowdstrike.com/api/v1/repositories/iaas-awsUS/query"
	logscaleqryeuurl := "https://momentive.logscale.us-1.crowdstrike.com/api/v1/repositories/iaas-awsEU/query"
	criticalsev := "CRITICAL"
	highsev := "HIGH"
	mediumsev := "MEDIUM"
	ageThreshold := 30                                       //30 days can be adjusted to 90 days as required
	fileID := "1SEYsqn2thuL-aYLXscnzeNw77yLv3lstGVwjO5dmqpU" //PCI Vulnerability Management and Reporting 2025 google sheet
	createJira := false
	logscaleSecret := "LogScaleApiToken"
	euauditroletoassume := "arn:aws:iam::770287052800:role/g-secops-api"
	var cdeusecrimagefindings, cdeeuecrimagefindings int
	batchSize := 20

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatalf("ERROR: Unable to load SDK config, %v", err)
	}

	//Get Logscale secret
	s, gsecerr := getSecret(logscaleSecret, "us-west-2")
	if gsecerr != nil {
		log.Fatalf("ERROR: Logscale Secret Issue %v", gsecerr)
	}

	var l LogScaleSecret
	err = json.Unmarshal([]byte(s), &l)
	if err != nil {
		log.Fatalf("ERROR: %v\n", err)
	}

	lsApiToken := l.Token

	//US
	//ECR Image Resource ID format: arn:aws:ecr:us-east-2:461454529543:repository/authoring-experience/createweb/sha256:1d4856507ed7685e1da86f9bab3cab87da7a164f61a0b5d8c0a55e0b4d4723b4
	//Call Security hub get findings for the ecr image resources returned by LogScale.
	//Query to send to logscale
	//cloud.account.id = <replace with cdeaccus or cdeacceu>  event.action=BatchGetImage | format("%s/%s",field=[Vendor.resources[0].ARN,Vendor.requestParameters.imageIds[0].imageDigest],as=resourceId) | groupBy([resourceId])

	//Create the request body - defaults to 24 hours
	requestBody := RequestBody{
		QueryString: `cloud.account.id = 273354643469 event.action=BatchGetImage | format("%s/%s",field=[Vendor.resources[0].ARN,Vendor.requestParameters.imageIds[0].imageDigest],as=resourceId) | groupBy([resourceId])`,
		// Start:       "30days",
		// End:         "now",
	}

	//Marshal the request body to json
	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		log.Fatalf("ERROR: error marshaling JSON: %v", err)
	}

	//Call httpPost
	httpRes, err := httpPost(logscaleqryusurl, lsApiToken, jsonData)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}
	//Read the response and extract the ecr image arns, exclude null. function call should return a slice of image arns.
	ecrimagesus, err := extractECRImagesLogScaleResp(httpRes)
	if err != nil {
		log.Fatalf("ERROR: error extracting the ECR Images: %v", err)
	}

	//Create a slice of type StringFilter that will store the ecr image ids to get vulnerability findings from security hub.
	var rid []types.StringFilter
	for _, imagearn := range ecrimagesus {
		log.Println(imagearn)
		if strings.Contains(imagearn, "pci") {
			i := types.StringFilter{
				Comparison: "EQUALS",
				Value:      aws.String(imagearn),
			}

			rid = append(rid, i)
		}
	}

	if len(rid) > 0 {

		svc := securityhub.NewFromConfig(cfg)

		for i := 0; i < len(rid); i += batchSize {
			end := i + batchSize
			if end > len(rid) {
				end = len(rid)
			}

			batch := rid[i:end]

			//cde us ecr image findings to report
			getfindingsinputcdeusecrimages := &securityhub.GetFindingsInput{
				Filters: &types.AwsSecurityFindingFilters{
					ProductName: []types.StringFilter{
						types.StringFilter{
							Comparison: "EQUALS",
							Value:      aws.String("Inspector"),
						},
					},
					SeverityLabel: []types.StringFilter{
						types.StringFilter{
							Comparison: "EQUALS",
							Value:      aws.String(criticalsev),
						},
						types.StringFilter{
							Comparison: "EQUALS",
							Value:      aws.String(highsev),
						},
						types.StringFilter{
							Comparison: "EQUALS",
							Value:      aws.String(mediumsev),
						},
					},
					WorkflowStatus: []types.StringFilter{
						types.StringFilter{
							Comparison: "EQUALS",
							Value:      aws.String("NEW"),
						},
					},
					RecordState: []types.StringFilter{
						types.StringFilter{
							Comparison: "NOT_EQUALS",
							Value:      aws.String("ARCHIVED"),
						},
					},
					ResourceId: batch,
				},
			}

			getsechubinspectorfindings(ctx, svc, &inspecFindings, getfindingsinputcdeusecrimages, ageThreshold)
			cdeusecrimagefindings = len(inspecFindings)
			log.Printf("Number of total findings for cde us ecr images: %v \n", cdeusecrimagefindings)
		}
	}

	//EU
	//Create the request body - defaults to 24 hours
	requestBodyEu := RequestBody{
		QueryString: `cloud.account.id = 396913698580 event.action=BatchGetImage | format("%s/%s",field=[Vendor.resources[0].ARN,Vendor.requestParameters.imageIds[0].imageDigest],as=resourceId) | groupBy([resourceId])`,
	}

	//Marshal the request body to json
	jsonDataEu, err := json.Marshal(requestBodyEu)
	if err != nil {
		log.Fatalf("ERROR: error marshaling JSON: %v", err)
	}

	//Call httpPost
	httpResEu, err := httpPost(logscaleqryeuurl, lsApiToken, jsonDataEu)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}
	//Read the response and extract the ecr image arns, exclude null. function call should return a slice of image arns.
	ecrimageseu, err := extractECRImagesLogScaleResp(httpResEu)
	if err != nil {
		log.Fatalf("ERROR: error extracting the ECR Images: %v", err)
	}

	//Create a slice of type StringFilter that will store the ecr image ids to get vulnerability findings from security hub.
	var rideu []types.StringFilter
	for _, imagearn := range ecrimageseu {
		log.Println(imagearn)
		if strings.Contains(imagearn, "pci") {
			i := types.StringFilter{
				Comparison: "EQUALS",
				Value:      aws.String(imagearn),
			}

			rideu = append(rideu, i)
		}
	}

	if len(rideu) > 0 {
		//Assume a role into EU Audit and create a svc for security hub
		stsSvc := sts.NewFromConfig(cfg)
		creds := stscreds.NewAssumeRoleProvider(stsSvc, euauditroletoassume)
		cfg.Credentials = aws.NewCredentialsCache(creds)
		svceu := securityhub.NewFromConfig(cfg, func(o *securityhub.Options) {
			o.Region = "eu-west-1"
		})

		for i := 0; i < len(rideu); i += batchSize {
			end := i + batchSize
			if end > len(rideu) {
				end = len(rideu)
			}

			batch := rideu[i:end]
			//cde eu ecr image findings to report
			getfindingsinputcdeeuecrimages := &securityhub.GetFindingsInput{
				Filters: &types.AwsSecurityFindingFilters{
					ProductName: []types.StringFilter{
						types.StringFilter{
							Comparison: "EQUALS",
							Value:      aws.String("Inspector"),
						},
					},
					SeverityLabel: []types.StringFilter{
						types.StringFilter{
							Comparison: "EQUALS",
							Value:      aws.String(criticalsev),
						},
						types.StringFilter{
							Comparison: "EQUALS",
							Value:      aws.String(highsev),
						},
						types.StringFilter{
							Comparison: "EQUALS",
							Value:      aws.String(mediumsev),
						},
					},
					WorkflowStatus: []types.StringFilter{
						types.StringFilter{
							Comparison: "EQUALS",
							Value:      aws.String("NEW"),
						},
					},
					RecordState: []types.StringFilter{
						types.StringFilter{
							Comparison: "NOT_EQUALS",
							Value:      aws.String("ARCHIVED"),
						},
					},
					ResourceId: batch,
				},
			}
			getsechubinspectorfindings(ctx, svceu, &inspecFindings, getfindingsinputcdeeuecrimages, ageThreshold)
			cdeeuecrimagefindings = len(inspecFindings) - cdeusecrimagefindings
			log.Printf("Number of total findings for cde eu ecr images: %v \n", cdeeuecrimagefindings)

		}
	}

	m := make(map[string][]InspectorFinding)

	if len(inspecFindings) > 0 {
		//Based on the inspector findings generated by getsechubinspectorfindings, aggVulnByResourceId groups resources and vulnerabilities by resource id.
		m = aggVulnByResourceTag(inspecFindings)
	}

	if len(m) > 0 {
		for k, v := range m {
			log.Printf("There are %v vulnerabilities found for resource id: %v \n", len(v), k)
		}

		//Create a new google sheet service client using the application credentials in env var. Generated from Google Cloud for workload identity federation.
		//GOOGLE_APPLICATION_CREDENTIALS: ./gcloud/awssecopsiam-wif-creds.json
		//GOOGLE_CLOUD_PROJECT: awsorgaccountinfoupload

		sheetsService, err := sheets.NewService(ctx)
		if err != nil {
			log.Fatalf("ERROR: Unable to create new service for Google Sheets, aborting: %v", err)
		}

		//Print the name of the file
		spreadsheet, err := sheetsService.Spreadsheets.Get(fileID).Do()
		if err != nil {
			log.Fatalf("ERROR: Unable to retrieve spreadsheet %v", err)
		}

		title := spreadsheet.Properties.Title
		id := spreadsheet.SpreadsheetId
		url := spreadsheet.SpreadsheetUrl

		log.Printf("Spreadsheet Title: %s\n", title)
		log.Printf("Spreadsheet ID: %s\n", id)
		log.Printf("Spreadsheet URL: %s\n", url)

		//Create a new sheet with sheet name (mm dd yyyy) e.g: Jan 2025 in Google Sheet in fileID
		y, mo, d := time.Now().Date()
		newsheetName := fmt.Sprint(mo) + " " + fmt.Sprint(d) + " " + fmt.Sprint(y)
		sheetExists := false
		//Get Sheets that are part of the spreadsheet and check if we have a sheet for this month, if we do, do nothing.
		for _, s := range spreadsheet.Sheets {
			sheetTitle := s.Properties.Title
			if sheetTitle == newsheetName {
				sheetExists = true
				break
			}
		}

		//If the sheet with the sheetname for this month and year does not exist then create the sheet
		//write the vuln data to it
		//create the jira issue

		if !sheetExists {
			sid, err := createSheetwithName(sheetsService, fileID, newsheetName)
			if err != nil {
				log.Fatalf("ERROR: Unable to create google sheet %v", err) //if the new sheet could not be created we cannot proceed further
			}

			log.Printf("Sheet ID: %v\n", sid)

			delim := "|"
			d, err := resultStringBuilder(m)
			if err != nil {
				log.Fatalf("ERROR: Unable to format data for writing to google sheet %v", err) //if there was error formatting the data to be written to the google sheet we cannot proceed further
			}

			//appends google sheets requests to the reqs slice
			addreq(sid, d, delim)
			//writes the data to google sheets
			gsheetwriteerr := writeData(sheetsService, fileID)
			if gsheetwriteerr != nil {
				log.Fatalf("ERROR: Unable to write data to google sheet %v", gsheetwriteerr) //if there was error writing vuln data to google sheet we should not proceed further
			}

			if createJira {
				sheeturl := url + "#gid=" + fmt.Sprint(sid)
				//https://docs.google.com/spreadsheets/d/1ZMlkfWug6fozIglTtsFX3xaHg54Img7GoIL-VR_o4vk/edit#gid=993037565
				//Create Jira ticket and link the updated spreadsheet for the month year.

				p := "3-Normal" //Issue Priority
				desc := "Please refer to the PCI Vulnerability Management and Reporting 2024 google sheet for detailed data on vulnerabilities found on resources in PCI audit scope and over agreed upon SLA." + "\n" + sheeturl + "\n" + "Please request access to the google sheet if you do not have access and do not hesitate to reach out to abanerjee@surveymonkey.com for follow up questions."
				title := "PCI Resources Vulnerability Report - " + newsheetName
				q := "SECHUB"
				jk, jiraerr := logJiraforThreat(title, desc, q, p)
				if jiraerr != nil {
					log.Fatalf("ERROR: Unable to create jira issue %v", jiraerr) //if Jira issue creation returned an error we should not proceed further and admins should investigate
				}

				jiraurl := "https://surveymonkey.atlassian.net/browse/" + jk
				log.Println(jiraurl)
			}
		}
	}
}

func httpPost(logscaleqryusurl, lsApiToken string, jsonData []byte) (string, error) {
	//Create the new HTTP POST request
	req, err := http.NewRequest("POST", logscaleqryusurl, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Fatalf("ERROR: error creating http request: %v", err)
	}

	//Set the necessary headers
	req.Header.Set("Authorization", "Bearer "+lsApiToken)
	req.Header.Set("Content-Type", "application/json")

	//Create an http client and send the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("ERROR: error sending http request: %v", err)
		return "", err
	}

	defer resp.Body.Close()

	//Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("ERROR: reading http response: %v", err)
		return "", err
	}

	log.Println("Response Status: ", resp.Status)
	log.Println("Response Body: ", string(body))

	return string(body), nil

}

func extractECRImagesLogScaleResp(r string) ([]string, error) {
	scanner := bufio.NewScanner(strings.NewReader(r))
	var resourceIds []string
	for scanner.Scan() {

		//Response line format received from logscale:
		//resourceId->arn:aws:ecr:us-west-2:461454529543:repository/pci-billing/autobiller/sha256:f62f5065ed587691fc024522043b47063b528d68353b6ee508fc32c6b6dbbcc0, _count->386

		line := scanner.Text()
		//Split the line by comma
		fields := strings.Split(line, ",")
		for _, field := range fields {
			//Split each field by `->` to get the key value pairs
			kv := strings.Split(field, "->")
			if len(kv) == 2 && kv[0] == "resourceId" && !strings.Contains(kv[1], "null") {
				rid := kv[1]
				resourceIds = append(resourceIds, rid)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return resourceIds, nil
}

func logJiraforThreat(t string, d string, q string, p string) (jiraissuekey string, e error) {
	log.Println("Logging Jira for " + t)
	var data interface{}

	switch q {
	case "AWS":
		data = AWSPayload{
			AWSFields{
				Project:     Project{Key: q},
				Summary:     t,
				Description: d,
				Issuetype:   Issuetype{Name: "Task"},
				Priority:    Priority{Name: p},
				RequestingOrg: RequestingOrg{
					ID:    "25715",
					Value: "Other",
				},
				PlannedvsUnplanned: PlannedvsUnplanned{
					ID:    "25717",
					Value: "Unplanned",
				},
			},
		}
	default:
		data = Payload{
			Fields{
				Project:     Project{Key: q},
				Summary:     t,
				Description: d,
				Issuetype:   Issuetype{Name: "Task"},
				Priority:    Priority{Name: p},
			},
		}
	}

	payloadBytes, err := json.Marshal(data)
	if err != nil {
		log.Printf("ERROR: %v\n", err)
		return "", err
	}
	body := bytes.NewReader(payloadBytes)
	req, err := http.NewRequest("POST", "https://surveymonkey.atlassian.net/rest/api/2/issue/", body)
	if err != nil {
		log.Printf("ERROR: %v\n", err)
		return "", err
	}

	//Calling Secrets Manager
	s, gsecerr := getSecret("JiraAutomationCredentials", "us-west-2")
	if gsecerr != nil {
		log.Printf("ERROR: Jira Secret Issue %v", gsecerr)
		return "", gsecerr
	}

	var j JiraSecret
	err1 := json.Unmarshal([]byte(s), &j)
	if err1 != nil {
		log.Printf("ERROR: %v\n", err1)
		return "", err1
	}

	ju := j.Jirausername
	jp := j.Jirapassword
	req.SetBasicAuth(ju, jp)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("ERROR: %v", err)
		return "", err
	}

	log.Print("-----JIRA response-----")
	//log.Print(resp)
	defer resp.Body.Close()
	respbody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("ERROR: %v", err)
		return "", err
	}

	log.Print(string(respbody))
	var ticket JiraTicket
	err2 := json.Unmarshal(respbody, &ticket)
	if err2 != nil {
		log.Printf("ERROR: %v", err2)
		return "", err2
	}

	jiraIssueKey := ticket.Key
	return jiraIssueKey, nil
}

func getSecret(s, r string) (secret string, e error) {

	var secretString string
	secretName := s
	region := r

	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion(region))
	if err != nil {
		log.Printf("Unable to load SDK config, %v", err)
		return "", err
	}

	//Create a Secrets Manager client
	svc := secretsmanager.NewFromConfig(cfg)
	input := &secretsmanager.GetSecretValueInput{
		SecretId:     aws.String(secretName),
		VersionStage: aws.String("AWSCURRENT"), // VersionStage defaults to AWSCURRENT if unspecified
	}

	result, err := svc.GetSecretValue(context.TODO(), input)
	if err != nil {
		log.Printf("ERROR: getSecret: Error retrieving Jira secret from Secrets Manager %v", err)
		return "", err
	}

	if result.SecretString != nil {
		secretString = *result.SecretString
	}
	return secretString, nil
}

func addreq(sid int64, rowdata string, delim string) {
	newreq := &sheets.Request{
		PasteData: &sheets.PasteDataRequest{
			Coordinate: &sheets.GridCoordinate{
				ColumnIndex: 0,
				RowIndex:    rows,
				SheetId:     sid,
			},
			Data:      rowdata,
			Delimiter: delim,
			Html:      false,
			Type:      "PASTE_NORMAL",
		},
	}
	reqs = append(reqs, newreq)
	rows = rows + 1
}

func createSheetwithName(sheetsService *sheets.Service, fileID string, name string) (int64, error) {
	var sheetID int64
	busreq := &sheets.BatchUpdateSpreadsheetRequest{
		IncludeSpreadsheetInResponse: true,
		Requests: []*sheets.Request{
			&sheets.Request{
				AddSheet: &sheets.AddSheetRequest{
					Properties: &sheets.SheetProperties{
						Title: name,
					},
				},
			},
		},
	}

	res, err := BatchUpdateSpreadsheet(sheetsService, fileID, busreq)
	if err != nil {
		return 0, err
	}

	for _, s := range res.UpdatedSpreadsheet.Sheets {
		if s.Properties.Title == name {
			sheetID = s.Properties.SheetId
			break
		}
	}
	return sheetID, nil
}

// unused for now - wrote in case if required
func DeleteSheet(sheetsService *sheets.Service, fileID string, busreq *sheets.BatchUpdateSpreadsheetRequest, sid int64) {
	log.Printf("Deleting Sheet ID: %v\n", sid)
	busdeletereq := &sheets.BatchUpdateSpreadsheetRequest{
		IncludeSpreadsheetInResponse: true,
		Requests: []*sheets.Request{
			&sheets.Request{
				DeleteSheet: &sheets.DeleteSheetRequest{
					SheetId: sid,
				},
			},
		},
	}
	_, err := BatchUpdateSpreadsheet(sheetsService, fileID, busdeletereq)
	if err != nil {
		log.Fatalf("ERROR: Unable to update spreasheet %v", err)
	}
}

func BatchUpdateSpreadsheet(sheetsService *sheets.Service, fileID string, busreq *sheets.BatchUpdateSpreadsheetRequest) (*sheets.BatchUpdateSpreadsheetResponse, error) {
	busres, err := sheetsService.Spreadsheets.BatchUpdate(fileID, busreq).Do()
	if err != nil {
		return busres, err
	}
	return busres, nil
}

func writeData(sheetsService *sheets.Service, fileID string) error {
	writedatareq := &sheets.BatchUpdateSpreadsheetRequest{
		IncludeSpreadsheetInResponse: true,
		ResponseIncludeGridData:      true,
		Requests:                     reqs,
	}

	writerowres, err := BatchUpdateSpreadsheet(sheetsService, fileID, writedatareq)
	if err != nil {
		return err
	}

	for _, sh := range writerowres.UpdatedSpreadsheet.Sheets {
		if sh.Properties.SheetType == "GRID" {
			for _, gd := range sh.Data {
				log.Printf("Number of Rows %v in the sheet %v.", len(gd.RowData), sh.Properties.Title)
				rows = int64(len(gd.RowData))
			}
		}
	}

	return nil
}

func getsechubinspectorfindings(ctx context.Context, svc *securityhub.Client, inspecFindings *[]InspectorFinding, gfi *securityhub.GetFindingsInput, ageThreshold int) {
	// Build the request with its input parameters
	resp, err := svc.GetFindings(ctx, gfi)

	if err != nil {
		log.Fatalf("ERROR: Failed to list findings, %v", err) //if we cannot get findings data we cannot proceed further
	}

	if len(resp.Findings) > 0 {
		fmt.Println("Findings in response to evaluate: ", len(resp.Findings))
		for _, f := range resp.Findings {
			//if calcVulnAge errors in rare cases might return -1 in which case the age will not be deemed greater than threshold and vuln will not be included in reporting data
			calAge := calcVulnAge(*f.FirstObservedAt)

			if calAge > ageThreshold {
				newf := InspectorFinding{}
				newf.FirstObservedAt = *f.FirstObservedAt
				newf.Age = calAge
				newf.FindingID = *f.Id
				newf.AWSAccount = *f.AwsAccountId
				newf.CreatedAt = *f.CreatedAt
				newf.UpdatedAt = *f.UpdatedAt
				newf.LastObservedAt = *f.LastObservedAt
				newf.Title = *f.Title
				newf.Description = *f.Description
				newf.RemediationRec = *f.Remediation.Recommendation.Text
				newf.Severity = f.Severity.Label
				newf.Resources = append(newf.Resources, f.Resources...)
				newf.Vulnerabilities = append(newf.Vulnerabilities, f.Vulnerabilities...)
				log.Printf("Vulnerability %v in account %v with age %v is greater than threshold %v, adding to report.\n", *f.Id, *f.AwsAccountId, calAge, ageThreshold)
				*inspecFindings = append(*inspecFindings, newf)
			} else {
				log.Printf("Vulnerability %v in account %v with age %v is less than threshold %v, will not report.\n", *f.Id, *f.AwsAccountId, calAge, ageThreshold)
				continue
			}

		}

		if resp.NextToken != nil {
			fmt.Println("NextToken is not nil, recursion...")
			gfi.NextToken = resp.NextToken
			getsechubinspectorfindings(ctx, svc, inspecFindings, gfi, ageThreshold)
		}
	} else {
		fmt.Println("No more findings were returned to evaluate")
	}

}

func calcVulnAge(foa string) int {
	foadt, err1 := time.Parse(time.RFC3339, foa)
	curdttm := time.Now().Format(time.RFC3339)
	curdt, err2 := time.Parse(time.RFC3339, curdttm)

	if err1 != nil || err2 != nil {
		log.Printf("Cannot calculate age due to error %v or %v", err1, err2) // we can proceed by returning a negative value
		return -1
	}

	ageindays := int(math.Round((curdt.Sub(foadt).Hours() / 24)))

	return ageindays

}

// This function receives groupByTagKey of type string from the caller and the original findings of type slice of InspectorFinding.
// The groupByTagKey is expected to be a string like "Name" or "roles" that are present as tag key in the resources with vulnerabilities.
// There are situations when the resource is a lambda and does not have roles or other tags, in those cases the the group by tag key will be cloudeng for now.
func aggVulnByResourceTag(findings []InspectorFinding) map[string][]InspectorFinding {
	vulnsGroupedByResId := make(map[string][]InspectorFinding)
	for _, f := range findings {
		for _, r := range f.Resources {
			{
				resourceID := *r.Id
				vulnsGroupedByResId[resourceID] = append(vulnsGroupedByResId[resourceID], f)
			}
		}
	}
	return vulnsGroupedByResId
}

func ReplaceNewLines(input string) string {
	return strings.ReplaceAll(input, "\n", "")
}

func resultStringBuilder(m map[string][]InspectorFinding) (string, error) {
	var result string

	const tableTmpl = `Inspector Findings by Resource ID: {{ .Key }}
	AWS Account|Title|Description|Vulnerability Details|Severity|Age|Resources|{{ range .Findings }}
	{{ .AWSAccount }}|{{ .Title }}|{{ReplaceNewLines .Description}} |{{ range .Vulnerabilities }} Vuln ID: {{ .Id }} Exploit Available: {{ .ExploitAvailable}} Fix Available: {{ .FixAvailable }} Vendor Name : {{ .Vendor.Name }} Url : {{ .Vendor.Url }} {{ range .VulnerablePackages }} Package Name: {{ .Name }} Package Manager: {{ .PackageManager }} Fixed In Version: {{ .FixedInVersion }} Remediation: {{ .Remediation }}{{ end }}{{ end }}|{{ .Severity }}|{{ .Age }}|{{ range .Resources }} Resource ID: {{ .Id }} Resource Type: {{ .Type }} Resource Region: {{ .Region }} Tags: {{ range $k, $v := .Tags}}{{ $k }}:{{ $v }} {{ end }}|{{ end }}
	{{ end }}

	`

	tmpl, err := template.New("tableTmpl").Funcs(template.FuncMap{
		"ReplaceNewLines": ReplaceNewLines,
	}).Parse(tableTmpl)

	if err != nil {
		return "", err
	}

	for key, findings := range m {
		var strBuilder strings.Builder

		data := struct {
			Key      string
			Findings []InspectorFinding
		}{
			Key:      key,
			Findings: findings,
		}

		err := tmpl.Execute(&strBuilder, data)
		if err != nil {
			return "", err
		}

		result += strBuilder.String()
	}

	return result, nil
}

func main() {
	lambda.Start(Handler)
}
