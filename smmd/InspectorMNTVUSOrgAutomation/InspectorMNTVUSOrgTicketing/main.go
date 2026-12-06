package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io/ioutil"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/securityhub"
	shtypes "github.com/aws/aws-sdk-go-v2/service/securityhub/types"
)

var jiraIssueKey string
var ju, jp string

type SecHubInspectorFindingFromStepFunc struct {
	Findings []struct {
		ProductArn      string    `json:"ProductArn"`
		Types           []string  `json:"Types"`
		Description     string    `json:"Description"`
		ProductName     string    `json:"ProductName"`
		FirstObservedAt time.Time `json:"FirstObservedAt"`
		CreatedAt       time.Time `json:"CreatedAt"`
		LastObservedAt  time.Time `json:"LastObservedAt"`
		Vulnerabilities []struct {
			CodeVulnerabilities []struct {
				FilePath struct {
					FilePath  string `json:"FilePath"`
					StartLine int    `json:"StartLine"`
					EndLine   int    `json:"EndLine"`
					FileName  string `json:"FileName"`
				} `json:"FilePath"`
				Cwes []string `json:"Cwes"`
			} `json:"CodeVulnerabilities"`
			ID string `json:"Id"`
		} `json:"Vulnerabilities"`
		CompanyName           string `json:"CompanyName"`
		FindingProviderFields struct {
			Types    []string `json:"Types"`
			Severity struct {
				Normalized int    `json:"Normalized"`
				Label      string `json:"Label"`
			} `json:"Severity"`
		} `json:"FindingProviderFields"`
		ProductFields struct {
			AwsInspectorProductVersion string `json:"aws/inspector/ProductVersion"`
			AwsInspectorFindingStatus  string `json:"aws/inspector/FindingStatus"`
			AwsSecurityhubFindingID    string `json:"aws/securityhub/FindingId"`
			AwsSecurityhubProductName  string `json:"aws/securityhub/ProductName"`
			AwsSecurityhubCompanyName  string `json:"aws/securityhub/CompanyName"`
		} `json:"ProductFields"`
		Remediation struct {
			Recommendation struct {
				Text string `json:"Text"`
			} `json:"Recommendation"`
		} `json:"Remediation"`
		GeneratorDetails struct {
			Description string   `json:"Description"`
			Labels      []string `json:"Labels"`
			Name        string   `json:"Name"`
		} `json:"GeneratorDetails"`
		SchemaVersion string `json:"SchemaVersion"`
		GeneratorID   string `json:"GeneratorId"`
		RecordState   string `json:"RecordState"`
		Title         string `json:"Title"`
		Workflow      struct {
			Status string `json:"Status"`
		} `json:"Workflow"`
		Severity struct {
			Normalized int    `json:"Normalized"`
			Label      string `json:"Label"`
		} `json:"Severity"`
		UpdatedAt     time.Time `json:"UpdatedAt"`
		WorkflowState string    `json:"WorkflowState"`
		AwsAccountID  string    `json:"AwsAccountId"`
		Region        string    `json:"Region"`
		ID            string    `json:"Id"`
		Resources     []struct {
			Partition string `json:"Partition"`
			Type      string `json:"Type"`
			Details   struct {
				AwsLambdaFunction struct {
					LastModified  time.Time `json:"LastModified"`
					Role          string    `json:"Role"`
					FunctionName  string    `json:"FunctionName"`
					Runtime       string    `json:"Runtime"`
					Version       string    `json:"Version"`
					PackageType   string    `json:"PackageType"`
					CodeSha256    string    `json:"CodeSha256"`
					Architectures []string  `json:"Architectures"`
				} `json:"AwsLambdaFunction"`
			} `json:"Details"`
			Region string `json:"Region"`
			ID     string `json:"Id"`
		} `json:"Resources"`
		ProcessedAt time.Time `json:"ProcessedAt"`
	} `json:"findings"`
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

// SecHubIssueDetails struct is used to store sechub ticketed issues
type SecHubIssueDetails struct {
	PK        string `dynamodbav:"PK"`
	SK        string `dynamodbav:"SK"`
	Fid       string `dynamodbav:"fid"`
	Title     string `dynamodbav:"title"`
	Jira      string `dynamodbav:"jira"`
	Severity  string `dynamodbav:"severity"`
	CreatedAt string `dynamodbav:"createdat"`
}

// Handler handles the CloudWatch Event
func Handler(ctx context.Context, event events.CloudWatchEvent) {
	var p string

	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		log.Fatalf("ERROR: Unable to load SDK config, %v", err)
	}

	log.Print(string(event.Detail))
	eventJSON, _ := json.MarshalIndent(event.Detail, "", "  ")
	var shfinding SecHubInspectorFindingFromStepFunc
	err = json.Unmarshal(eventJSON, &shfinding)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	for _, f := range shfinding.Findings {

		fid := f.ID
		awsacctnum := f.AwsAccountID
		awsregion := f.Region
		descr := f.Description
		productname := f.ProductName
		title := f.Title

		switch severitylabel := f.Severity.Label; severitylabel {
		case "CRITICAL":
			p = "1-Critical"
		case "HIGH":
			p = "2-Major"
		default:
			p = "3-Normal"
		}

		switch {
		//ticket all CWE's sent to this lambda
		case strings.Contains(title, "CWE"):
			jk, jiraerr := logJiraforThreat(awsacctnum+" "+awsregion+" "+title,
				"Finding ID: "+fid+"\n"+
					descr+"\n"+
					"\nExported Finding\n"+
					"{code:javascript}"+string(eventJSON)+"{code}", "SECHUB", p, productname)
			if jiraerr != nil {
				log.Fatalf("ERROR: %v", jiraerr)
			}
			jiraurl := "https://surveymonkey.atlassian.net/browse/" + jk
			log.Println(jiraurl)
			//update security hub finding status to "NOTIFIED"
			sherr := updateSecHubFindingWFState(ctx, cfg, fid, f.ProductArn)
			if sherr != nil {
				log.Printf("ERROR: %v", sherr)
			}
		default:
			log.Println("Not one of the CWE types ready for ticketing.")
		}
	}
}

func updateSecHubFindingWFState(ctx context.Context, cfg aws.Config, fid string, productArn string) error {
	svc := securityhub.NewFromConfig(cfg)
	updatesechubinput := &securityhub.BatchUpdateFindingsInput{
		FindingIdentifiers: []shtypes.AwsSecurityFindingIdentifier{
			shtypes.AwsSecurityFindingIdentifier{
				Id:         aws.String(fid),
				ProductArn: aws.String(productArn),
			},
		},
		Workflow: &shtypes.WorkflowUpdate{
			Status: "NOTIFIED",
		},
	}

	_, err := svc.BatchUpdateFindings(ctx, updatesechubinput)
	if err != nil {
		log.Printf("ERROR: Security Hub Finding %v update failed due to error %v.", fid, err)
		return err
	}

	log.Printf("Security Hub Finding %v successfully updated.", fid)
	return nil
}

func logJiraforThreat(t string, d string, q string, p string, pname string) (jiraissuekey string, e error) {
	log.Println("Logging Jira for Security Hub finding")
	var data interface{}

	switch q {
	case "AWS":
		data = AWSPayload{
			AWSFields{
				Project:     Project{Key: q},
				Summary:     "[Security Hub] " + t,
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
				Summary:     "[MNTV US Org " + pname + "] " + t,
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
	//log.Print(data) //Payload
	req, err := http.NewRequest("POST", "https://surveymonkey.atlassian.net/rest/api/2/issue/", body)
	if err != nil {
		log.Printf("ERROR: %v\n", err)
		log.Println("Jira issue could not be created")
		return "", err
	}

	//Calling Secrets Manager
	s, gsecerr := getSecret()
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

	ju = j.Jirausername
	jp = j.Jirapassword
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
	respbody, err := ioutil.ReadAll(resp.Body)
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

	jiraIssueKey = ticket.Key
	return jiraIssueKey, nil
}

func getSecret() (secret string, e error) {

	var secretString string
	secretName := "JiraAutomationCredentials"
	region := "us-west-2"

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

func main() {
	lambda.Start(Handler)
}
