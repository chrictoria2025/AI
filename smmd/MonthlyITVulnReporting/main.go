package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"text/template"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/crowdstrike/gofalcon/falcon"
	"github.com/crowdstrike/gofalcon/falcon/client/hosts"
	"github.com/crowdstrike/gofalcon/falcon/client/spotlight_vulnerabilities"
	"github.com/crowdstrike/gofalcon/falcon/models"
	"google.golang.org/api/sheets/v4"
)

// JiraSecret for JIRA credentials stored in secrets manager
type JiraSecret struct {
	Jirausername string `json:"jirausername"`
	Jirapassword string `json:"jirapassword"`
}

// CrowdstrikeSecret for CRWD credentials stored in secrets manager
type CrowdStrikeSecret struct {
	ClientId     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
	Cid          string `json:"cid"`
}

// CVEData to store vuln data for each cve id
type CVEData struct {
	Hostname         string
	Username         string
	CVEDesc          string
	Severity         string
	Remediation      string
	CreatedTimeStamp string
}

// Payload Struct for JIRA Start-----
type Payload struct {
	Fields Fields `json:"fields"`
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

// JiraTicket Struct for JIRA Start-----
type JiraTicket struct {
	ID   string `json:"id"`
	Key  string `json:"key"`
	Self string `json:"self"`
}

//Structs for JIRA End------

var rows int64
var reqs []*sheets.Request

// Handler function to load config and print event detail
func Handler(ctx context.Context, event events.CloudWatchEvent) {

	jsecname := "JiraAutomationCredentials"
	crwdsecname := "CrwdAutomationCreds"
	fileID := "1ZLglWJG090buT4vu-X-R7uQqLKgAm06t8JXCfDPUzZM" //IT Vulnerability Management and Reporting 2025 google sheet
	createJira := true
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatalf("ERROR: Unable to load SDK config, %v", err)
	}

	jsec, err := getSecret(cfg, ctx, jsecname)
	if err != nil {
		log.Fatalf("ERROR: Unable to get jira secret, %v", err)
	}

	var j JiraSecret
	err = json.Unmarshal([]byte(jsec), &j)
	if err != nil {
		log.Fatalf("ERROR: Unable to unmarshal jira secret, %v", err)
	}

	ju := j.Jirausername
	jp := j.Jirapassword

	crwdsec, err := getSecret(cfg, ctx, crwdsecname)
	if err != nil {
		log.Fatalf("ERROR: Unable to get crwd secret, %v", err)
	}

	var c CrowdStrikeSecret
	err = json.Unmarshal([]byte(crwdsec), &c)
	if err != nil {
		log.Fatalf("ERROR: Unable to unmarshal crwd secret, %v", err)
	}

	clientId := c.ClientId
	clientSecret := c.ClientSecret

	//query crowdstrike spotlight for vulnerabilities and write the data in google sheet
	//docs -  https://pkg.go.dev/github.com/crowdstrike/gofalcon@v0.9.0/falcon/client/spotlight_vulnerabilities#CombinedQueryVulnerabilitiesParams
	//write the filter criteria
	hostgroup := "1e75f70cdab2463dbed8f9d84c1a1e2c" //Workstations group id
	cvesev := "CRITICAL"
	exprtrating := "CRITICAL"

	dt := getDate90DaysPrior()
	filter := fmt.Sprintf("host_info.groups:['%s']+cve.severity:'%s'+cve.exprt_rating:'%s'+status:'open'+created_timestamp:<'%s'", hostgroup, cvesev, exprtrating, dt)
	log.Println("Filter: ", filter)
	facet := []string{"cve", "host_info", "remediation"}

	vulnData, err := getCrwdSpotlightVulnData(ctx, clientId, clientSecret, filter, facet)
	if err != nil {
		log.Printf("ERROR: Unable to get vuln data from spotlight %v", err)
	}

	log.Println("Count of rows returned for Vuln data: ", len(vulnData))

	//look up last logged in user for each affected host (Spotlight host_info has no username). Requires the API client to have Hosts: Read scope.
	aidSet := make(map[string]struct{})
	for _, v := range vulnData {
		if v.Aid != nil {
			aidSet[*v.Aid] = struct{}{}
		}
	}
	aids := make([]string, 0, len(aidSet))
	for a := range aidSet {
		aids = append(aids, a)
	}
	userByAid, err := getCrwdLastLoginUsers(ctx, clientId, clientSecret, aids)
	if err != nil {
		log.Printf("ERROR: Unable to get host usernames, continuing without them: %v", err)
	}

	//make a map to store data keyed by CVE ID and value a slice
	cveMap := make(map[string][]CVEData)
	for _, v := range vulnData {
		cveMap[*v.Cve.ID] = append(cveMap[*v.Cve.ID], CVEData{
			Hostname:         *v.HostInfo.Hostname,
			Username:         userByAid[aidOrEmpty(v.Aid)],
			CVEDesc:          v.Cve.Description,
			Severity:         v.Cve.Severity,
			Remediation:      *v.Remediation.Entities[0].Action,
			CreatedTimeStamp: *v.CreatedTimestamp,
		})
	}

	//print data received below for testing

	/*for k, v := range cveMap {
		log.Println("CVEID: ", k)
		for _, vuln := range v {
			log.Printf("%s\t%s\t%s\t%s\t%s\n", vuln.Hostname, vuln.CVEDesc, vuln.Severity, vuln.Remediation, vuln.CreatedTimeStamp)
		}
	}*/

	if len(cveMap) > 0 {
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

		//Create a new sheet with sheet name (month yyyy) e.g: Jan 2024 in Google Sheet in fileID
		y, mo, _ := time.Now().Date()
		newsheetName := fmt.Sprint(mo) + " " + fmt.Sprint(y)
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
		var sid int64
		if !sheetExists {
			sid, err = createSheetwithName(sheetsService, fileID, newsheetName)
			if err != nil {
				log.Fatalf("ERROR: Unable to create google sheet %v", err) //if the new sheet could not be created we cannot proceed further
			}

			log.Printf("Sheet ID: %v\n", sid)

			delim := "|"
			d, err := resultStringBuilder(cveMap)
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
		}

		//create the jira ticket and link the google sheet
		if createJira {
			sheeturl := url + "#gid=" + fmt.Sprint(sid)
			//https://docs.google.com/spreadsheets/d/1ZLglWJG090buT4vu-X-R7uQqLKgAm06t8JXCfDPUzZM/edit?gid=1426684286#gid=1426684286
			//Create Jira ticket and link the updated spreadsheet for the month year.

			p := "3-Normal" //Issue Priority
			desc := "Please refer to the IT Vulnerability Management and Reporting 2025 google sheet for detailed data on vulnerabilities found on resources in Crowdstrike host group:  Workstations with Critical vulnerabilities that are greater than 90 days age." + "\n" + sheeturl + "\n" + "Please request access to the google sheet if you do not have access and do not hesitate to reach out to abanerjee@surveymonkey.com or xchen@surveymonkey.com for follow up questions."
			title := "IT Resources Vulnerability Report - " + newsheetName
			q := "SECHUB"
			jk, jiraerr := logJira(title, desc, q, p, ju, jp)
			if jiraerr != nil {
				log.Fatalf("ERROR: Unable to create jira issue %v", jiraerr) //if Jira issue creation returned an error we should not proceed further and admins should investigate
			}

			jiraurl := "https://surveymonkey.atlassian.net/browse/" + jk
			log.Println(jiraurl)
		}
	}

}

func logJira(t string, d, q, p, ju, jp string) (jiraissuekey string, e error) {
	log.Println("Logging Jira for " + t)
	var data interface{}

	switch q {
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

	req.SetBasicAuth(ju, jp)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("ERROR: %v", err)
		return "", err
	}

	log.Print("-----JIRA response-----")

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

func resultStringBuilder(m map[string][]CVEData) (string, error) {
	var result string

	const tableTmpl = `CVE ID : {{ .Key }}
	Hostname|Username|Severity|Remediation|CreatedTimeStamp
	{{ range .Findings }} {{.Hostname}}|{{.Username}}|{{.Severity}}|{{.Remediation}}|{{.CreatedTimeStamp}}
	{{ end }}
	`

	tmpl, err := template.New("tableTmpl").Parse(tableTmpl)

	if err != nil {
		return "", err
	}

	for key, findings := range m {
		var strBuilder strings.Builder

		data := struct {
			Key      string
			Findings []CVEData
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

func BatchUpdateSpreadsheet(sheetsService *sheets.Service, fileID string, busreq *sheets.BatchUpdateSpreadsheetRequest) (*sheets.BatchUpdateSpreadsheetResponse, error) {
	busres, err := sheetsService.Spreadsheets.BatchUpdate(fileID, busreq).Do()
	if err != nil {
		return busres, err
	}
	return busres, nil
}

func getDate90DaysPrior() string {
	curdt := time.Now()
	dt90daysprior := curdt.AddDate(0, 0, -90)
	ftdt := dt90daysprior.Format("2006-01-02")
	return ftdt
}

// Function to get vulnerability data from spotlight
func getCrwdSpotlightVulnData(ctx context.Context, clientId, clientSecret, filter string, facet []string) (vulnData []*models.DomainBaseAPIVulnerabilityV2, e error) {

	var allVulns []*models.DomainBaseAPIVulnerabilityV2
	//Initialize a falcon client
	falconClient, err := falcon.NewClient(
		&falcon.ApiConfig{
			ClientSecret: clientSecret,
			ClientId:     clientId,
			Cloud:        falcon.Cloud("us-1"),
			Context:      ctx,
		},
	)

	if err != nil {
		return nil, err
	}

	gvp := &spotlight_vulnerabilities.CombinedQueryVulnerabilitiesParams{
		Filter:  filter,
		Context: ctx,
		After:   nil,
		Facet:   facet,
	}

	//for loop accounting for paginated results

	for {

		res, err := falconClient.SpotlightVulnerabilities.CombinedQueryVulnerabilities(gvp)
		if err != nil {
			log.Printf("ERROR: %v", err)
			return nil, err
		}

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
			gvp.After = res.Payload.Meta.Pagination.After
		}

	}

	return allVulns, nil
}

func aidOrEmpty(a *string) string {
	if a == nil {
		return ""
	}
	return *a
}

// Function to get last login user per host (keyed by aid) from the CrowdStrike Hosts API
func getCrwdLastLoginUsers(ctx context.Context, clientId, clientSecret string, aids []string) (map[string]string, error) {
	users := make(map[string]string)
	if len(aids) == 0 {
		return users, nil
	}

	falconClient, err := falcon.NewClient(
		&falcon.ApiConfig{
			ClientSecret: clientSecret,
			ClientId:     clientId,
			Cloud:        falcon.Cloud("us-1"),
			Context:      ctx,
		},
	)
	if err != nil {
		return users, err
	}

	const batchSize = 500
	for i := 0; i < len(aids); i += batchSize {
		end := i + batchSize
		if end > len(aids) {
			end = len(aids)
		}
		params := hosts.NewPostDeviceDetailsV2ParamsWithContext(ctx)
		params.Body = &models.MsaIdsRequest{Ids: aids[i:end]}
		res, err := falconClient.Hosts.PostDeviceDetailsV2(params)
		if err != nil {
			return users, err
		}
		for _, d := range res.Payload.Resources {
			if d != nil && d.DeviceID != nil {
				users[*d.DeviceID] = d.LastLoginUser
			}
		}
	}
	return users, nil
}

// Function to get secret from secrets manager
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

func main() {
	lambda.Start(Handler)
}
