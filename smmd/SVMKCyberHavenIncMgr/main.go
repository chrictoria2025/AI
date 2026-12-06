package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/sns"
)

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

// JiraTicket Struct for JIRA Start-----
type JiraTicket struct {
	ID   string `json:"id"`
	Key  string `json:"key"`
	Self string `json:"self"`
}

// Incidents Struct Cyberhaven response that matches the filter
type CyberhavenIncidents struct {
	Incidents []struct {
		ID               string `json:"id"`
		ResolutionStatus string `json:"resolution_status"`
		User             string `json:"user"`
		AlertID          string `json:"alert_id"`
		Assignee         string `json:"assignee"`
		Dataset          struct {
			Name        string `json:"name"`
			Sensitivity int    `json:"sensitivity"`
		} `json:"dataset"`
		Category struct {
			Name     string `json:"name"`
			Severity int    `json:"severity"`
		} `json:"category"`
		Data struct {
			Category         []string  `json:"category"`
			Domain           string    `json:"domain"`
			Hostname         string    `json:"hostname"`
			LocalMachineName string    `json:"local_machine_name"`
			LocalTime        time.Time `json:"local_time"`
			LocalUserName    string    `json:"local_user_name"`
			Location         string    `json:"location"`
			LocationOutline  string    `json:"location_outline"`
			Path             string    `json:"path"`
			Extension        string    `json:"extension"`
			PathBasename     string    `json:"path_basename"`
			URL              string    `json:"url"`
			Zone             string    `json:"zone"`
		} `json:"data"`
		EventTime   time.Time `json:"event_time"`
		File        string    `json:"file"`
		RuleID      string    `json:"rule_id"`
		Severity    string    `json:"severity"`
		TriggerTime time.Time `json:"trigger_time"`
	} `json:"incidents"`
	NextPageID string `json:"next_page_id"`
	Total      int    `json:"total"`
}

// Filters struct for incident listing request
type IncidentFilters struct {
	Filters struct {
		//Severities  []string `json:"severities"`
		TimesFilter struct {
			EndTime   string `json:"end_time"`
			StartTime string `json:"start_time"`
		} `json:"times_filter"`
	} `json:"filters"`
}

// CH Secret for CH API Token stored in secrets manager
type CHSecret struct {
	Token string `json:"token"`
}

func Handler(ctx context.Context, event events.CloudWatchEvent) {
	var chapitoken CHSecret
	var incidents CyberhavenIncidents
	snsTopicArn := "arn:aws:sns:us-west-2:226349544664:AWS-SecOps-Alerts"
	region := "us-west-2"

	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		log.Fatalf("Unable to load SDK config, %v", err)
	}

	s, err := getSecret(ctx, cfg, "CyberHavenAPIToken")
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}
	//log.Println(s)

	err = json.Unmarshal([]byte(s), &chapitoken)
	if err != nil {
		log.Fatalf("ERROR: Could not unmarshal CH API Token. Unable to proceed. %v", err)
	}
	token := chapitoken.Token

	//base64 decode
	decodedToken, err := base64.StdEncoding.DecodeString(token)
	if err != nil {
		log.Fatalf("ERROR: %v token decode error", err)
	}
	log.Println("Token decoded successfully")
	//exchange for short lived ch auth token to make api calls to incident endpoint
	authToken, err := getChAuthToken(decodedToken)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}
	log.Println("Auth Token successfully received.")

	incs, err := getIncidents(authToken)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}
	log.Println(incs)

	err = json.Unmarshal([]byte(incs), &incidents)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	log.Printf("There were %v incidents during the last 15 mins (len of incidents slice)", len(incidents.Incidents))
	//log.Printf("There were %v incidents during the last hour (value of field total)", incidents.Total)

	if len(incidents.Incidents) > 0 {
		snsclient := sns.NewFromConfig(cfg)
		for _, inc := range incidents.Incidents {
			m, err := json.MarshalIndent(inc, "", "  ")
			if err != nil {
				log.Fatalf("ERROR: %v", err)
			}
			spi := &sns.PublishInput{
				Message:  aws.String(string(m)),
				TopicArn: aws.String(snsTopicArn),
			}

			spo, err := snsclient.Publish(ctx, spi)
			if err != nil {
				log.Fatalf("ERROR: %v", err)
			}
			log.Println("Published Message ID: ", *spo.MessageId)

			t := "User: " + inc.User + " " + "violated " + inc.Category.Name + " " + "policy for " + inc.Dataset.Name
			d := "Exported Finding\n" + "{code:javascript}" + string(m) + "{code}"
			q := "CH"
			p := "3-Normal"

			err = logJiraforIncident(ctx, cfg, t, d, q, p)
			if err != nil {
				log.Fatalf("ERROR: error logging jira %v", err)
			}

		}
	}
}

func main() {
	lambda.Start(Handler)
}

func getIncidents(authToken string) (string, error) {
	var i IncidentFilters
	client := &http.Client{}

	//Prepare filters to retrieve incidents of any severity reported during the last hour
	end := time.Now()
	start := end.Add(time.Duration(-15) * time.Minute)

	i.Filters.TimesFilter.EndTime = end.Format(time.RFC3339)
	i.Filters.TimesFilter.StartTime = start.Format(time.RFC3339)
	//i.Filters.Severities = append(i.Filters.Severities, "any")

	filters, err := json.Marshal(i)
	if err != nil {
		return "", err
	}

	log.Println(string(filters))
	body := bytes.NewReader(filters)
	//req, err := http.NewRequest("POST", "https://surveymonkey.cyberhaven.io/api/rest/v1/incidents/list", body)
	req, err := http.NewRequest("POST", "https://surveymonkey.cyberhaven.io/v1/risky-dashboard/incident/list-siem", body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json;charset=UTF-8")
	req.Header.Set("authorization", "Bearer "+authToken)
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func getChAuthToken(decodedToken []byte) (string, error) {
	client := &http.Client{}

	body := bytes.NewReader(decodedToken)

	req, err := http.NewRequest("POST", "https://surveymonkey.cyberhaven.io/user-management/auth/token", body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func getSecret(ctx context.Context, cfg aws.Config, secret string) (string, error) {

	var secretString string
	secretName := secret

	//Create a Secrets Manager client
	svc := secretsmanager.NewFromConfig(cfg)
	input := &secretsmanager.GetSecretValueInput{
		SecretId:     aws.String(secretName),
		VersionStage: aws.String("AWSCURRENT"), // VersionStage defaults to AWSCURRENT if unspecified
	}

	result, err := svc.GetSecretValue(context.TODO(), input)
	if err != nil {
		log.Printf("getSecret: Error retrieving Jira secret from Secrets Manager %v", err)
		return "", err
	}

	if result.SecretString != nil {
		secretString = *result.SecretString
	}
	return secretString, nil
}

func logJiraforIncident(ctx context.Context, cfg aws.Config, t string, d string, q string, p string) error {
	log.Print("Logging Jira for Cyberhaven Incident")
	data := Payload{
		Fields{
			Project:     Project{Key: q},
			Summary:     "[Cyberhaven Incident] " + t,
			Description: d,
			Issuetype:   Issuetype{Name: "Task"},
			Priority:    Priority{Name: p},
		},
	}
	payloadBytes, err := json.Marshal(data)
	if err != nil {
		return err
	}
	body := bytes.NewReader(payloadBytes)
	req, err := http.NewRequest("POST", "https://surveymonkey.atlassian.net/rest/api/2/issue/", body)
	if err != nil {
		return err
	}

	//Calling Secrets Manager
	s, err := getSecret(ctx, cfg, "JiraAutomationCredentials")
	if err != nil {
		return err
	}
	var j JiraSecret
	err = json.Unmarshal([]byte(s), &j)
	if err != nil {
		return err
	}

	ju := j.Jirausername
	jp := j.Jirapassword
	req.SetBasicAuth(ju, jp)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	log.Print("-----JIRA response-----")
	defer resp.Body.Close()
	respbody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	log.Print(string(respbody))
	var ticket JiraTicket
	err = json.Unmarshal(respbody, &ticket)
	if err != nil {
		return err
	}
	log.Printf("JIRA Issue ID: %v", ticket.ID)
	log.Printf("JIRA Key: %v", ticket.Key)
	jiraIssueKey := ticket.Key
	log.Printf("JIRA Issue URL: %v", "https://surveymonkey.atlassian.net/browse/"+jiraIssueKey)
	return nil
}
