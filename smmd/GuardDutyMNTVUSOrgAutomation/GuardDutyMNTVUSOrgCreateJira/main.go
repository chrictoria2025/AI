package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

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

// JiraSecret for JIRA credentials stored in secret manager
type JiraSecret struct {
	Jirausername string `json:"jirausername"`
	Jirapassword string `json:"jirapassword"`
}

// SNSMessage structure of the incoming SNS Message that invokes the Lambda
type SNSMessage struct {
	SchemaVersion string `json:"schemaVersion"`
	AccountID     string `json:"accountId"`
	Region        string `json:"region"`
	Partition     string `json:"partition"`
	ID            string `json:"id"`
	Arn           string `json:"arn"`
	Type          string `json:"type"`
	Resource      struct {
		ResourceType     string `json:"resourceType"`
		AccessKeyDetails struct {
			AccessKeyID string `json:"accessKeyId"`
			PrincipalID string `json:"principalId"`
			UserType    string `json:"userType"`
			UserName    string `json:"userName"`
		} `json:"accessKeyDetails,omitempty"`
		EksClusterDetails struct {
			Name      string        `json:"name"`
			Arn       string        `json:"arn"`
			CreatedAt float64       `json:"createdAt"`
			VpcID     string        `json:"vpcId"`
			Status    string        `json:"status"`
			Tags      []interface{} `json:"tags"`
		} `json:"eksClusterDetails,omitempty"`
		KubernetesDetails struct {
			KubernetesWorkloadDetails struct {
				Type               string      `json:"type"`
				Name               string      `json:"name"`
				UID                string      `json:"uid"`
				CreationTimestamp  interface{} `json:"creationTimestamp"`
				Labels             interface{} `json:"labels"`
				Selector           interface{} `json:"selector"`
				Namespace          string      `json:"namespace"`
				Containers         interface{} `json:"containers"`
				Volumes            interface{} `json:"volumes"`
				HostIPC            interface{} `json:"hostIPC"`
				HostNetwork        bool        `json:"hostNetwork"`
				HostPID            interface{} `json:"hostPID"`
				PodSecurityContext interface{} `json:"podSecurityContext"`
			} `json:"kubernetesWorkloadDetails,omitempty"`
			KubernetesUserDetails struct {
				Username string   `json:"username"`
				UID      string   `json:"uid"`
				Groups   []string `json:"groups"`
			} `json:"kubernetesUserDetails,omitempty"`
		} `json:"kubernetesDetails,omitempty"`
		S3BucketDetails []struct {
			Arn       string  `json:"arn"`
			Name      string  `json:"name"`
			Type      string  `json:"type"`
			CreatedAt float64 `json:"createdAt"`
			Owner     struct {
				ID string `json:"id"`
			} `json:"owner"`
			Tags []struct {
				Key   string `json:"key"`
				Value string `json:"value"`
			} `json:"tags"`
			DefaultServerSideEncryption struct {
				EncryptionType  string `json:"encryptionType"`
				KmsMasterKeyArn string `json:"kmsMasterKeyArn"`
			} `json:"defaultServerSideEncryption"`
			PublicAccess struct {
				PermissionConfiguration struct {
					BucketLevelPermissions struct {
						AccessControlList struct {
							AllowsPublicReadAccess  bool `json:"allowsPublicReadAccess"`
							AllowsPublicWriteAccess bool `json:"allowsPublicWriteAccess"`
						} `json:"accessControlList"`
						BucketPolicy struct {
							AllowsPublicReadAccess  bool `json:"allowsPublicReadAccess"`
							AllowsPublicWriteAccess bool `json:"allowsPublicWriteAccess"`
						} `json:"bucketPolicy"`
						BlockPublicAccess struct {
							IgnorePublicAcls      bool `json:"ignorePublicAcls"`
							RestrictPublicBuckets bool `json:"restrictPublicBuckets"`
							BlockPublicAcls       bool `json:"blockPublicAcls"`
							BlockPublicPolicy     bool `json:"blockPublicPolicy"`
						} `json:"blockPublicAccess"`
					} `json:"bucketLevelPermissions"`
					AccountLevelPermissions struct {
						BlockPublicAccess struct {
							IgnorePublicAcls      bool `json:"ignorePublicAcls"`
							RestrictPublicBuckets bool `json:"restrictPublicBuckets"`
							BlockPublicAcls       bool `json:"blockPublicAcls"`
							BlockPublicPolicy     bool `json:"blockPublicPolicy"`
						} `json:"blockPublicAccess"`
					} `json:"accountLevelPermissions"`
				} `json:"permissionConfiguration"`
				EffectivePermission string `json:"effectivePermission"`
			} `json:"publicAccess"`
		} `json:"s3BucketDetails,omitempty"`
		InstanceDetails struct {
			InstanceID         string        `json:"instanceId"`
			InstanceType       string        `json:"instanceType"`
			LaunchTime         time.Time     `json:"launchTime"`
			Platform           interface{}   `json:"platform"`
			ProductCodes       []interface{} `json:"productCodes"`
			IamInstanceProfile interface{}   `json:"iamInstanceProfile"`
			NetworkInterfaces  []struct {
				Ipv6Addresses      []interface{} `json:"ipv6Addresses"`
				NetworkInterfaceID string        `json:"networkInterfaceId"`
				PrivateDNSName     string        `json:"privateDnsName"`
				PrivateIPAddress   string        `json:"privateIpAddress"`
				PrivateIPAddresses []struct {
					PrivateDNSName   string `json:"privateDnsName"`
					PrivateIPAddress string `json:"privateIpAddress"`
				} `json:"privateIpAddresses"`
				SubnetID       string `json:"subnetId"`
				VpcID          string `json:"vpcId"`
				SecurityGroups []struct {
					GroupName string `json:"groupName"`
					GroupID   string `json:"groupId"`
				} `json:"securityGroups"`
			} `json:"networkInterfaces"`
			OutpostArn interface{} `json:"outpostArn"`
			Tags       []struct {
				Key   string `json:"key"`
				Value string `json:"value"`
			} `json:"tags"`
			InstanceState    string `json:"instanceState"`
			AvailabilityZone string `json:"availabilityZone"`
			ImageID          string `json:"imageId"`
			ImageDescription string `json:"imageDescription"`
		} `json:"instanceDetails,omitempty"`
	} `json:"resource"`
	Service struct {
		ServiceName string `json:"serviceName"`
		DetectorID  string `json:"detectorId"`
		Action      struct {
			ActionType              string `json:"actionType"`
			KubernetesAPICallAction struct {
				RequestURI      string   `json:"requestUri"`
				Verb            string   `json:"verb"`
				SourceIPs       []string `json:"sourceIPs"`
				UserAgent       string   `json:"userAgent"`
				RemoteIPDetails struct {
					IPAddressV4  string `json:"ipAddressV4"`
					Organization struct {
						Asn    string `json:"asn"`
						AsnOrg string `json:"asnOrg"`
						Isp    string `json:"isp"`
						Org    string `json:"org"`
					} `json:"organization"`
					Country struct {
						CountryName string `json:"countryName"`
					} `json:"country"`
					City struct {
						CityName string `json:"cityName"`
					} `json:"city"`
					GeoLocation struct {
						Lat float64 `json:"lat"`
						Lon float64 `json:"lon"`
					} `json:"geoLocation"`
				} `json:"remoteIpDetails"`
				StatusCode int `json:"statusCode"`
			} `json:"kubernetesApiCallAction,omitempty"`
			AwsAPICallAction struct {
				API             string `json:"api"`
				ServiceName     string `json:"serviceName"`
				CallerType      string `json:"callerType"`
				RemoteIPDetails struct {
					IPAddressV4  string `json:"ipAddressV4"`
					Organization struct {
						Asn    string `json:"asn"`
						AsnOrg string `json:"asnOrg"`
						Isp    string `json:"isp"`
						Org    string `json:"org"`
					} `json:"organization"`
					Country struct {
						CountryName string `json:"countryName"`
					} `json:"country"`
					City struct {
						CityName string `json:"cityName"`
					} `json:"city"`
					GeoLocation struct {
						Lat float64 `json:"lat"`
						Lon float64 `json:"lon"`
					} `json:"geoLocation"`
				} `json:"remoteIpDetails"`
				AffectedResources struct {
					AWSS3Bucket string `json:"AWS::S3::Bucket"`
				} `json:"affectedResources,omitempty"`
			} `json:"awsApiCallAction,omitempty"`
			NetworkConnectionAction struct {
				ConnectionDirection string `json:"connectionDirection"`
				RemoteIPDetails     struct {
					IPAddressV4  string `json:"ipAddressV4"`
					Organization struct {
						Asn    string `json:"asn"`
						AsnOrg string `json:"asnOrg"`
						Isp    string `json:"isp"`
						Org    string `json:"org"`
					} `json:"organization"`
					Country struct {
						CountryName string `json:"countryName"`
					} `json:"country"`
					City struct {
						CityName string `json:"cityName"`
					} `json:"city"`
					GeoLocation struct {
						Lat float64 `json:"lat"`
						Lon float64 `json:"lon"`
					} `json:"geoLocation"`
				} `json:"remoteIpDetails"`
				RemotePortDetails struct {
					Port     int    `json:"port"`
					PortName string `json:"portName"`
				} `json:"remotePortDetails"`
				LocalPortDetails struct {
					Port     int    `json:"port"`
					PortName string `json:"portName"`
				} `json:"localPortDetails"`
				Protocol       string `json:"protocol"`
				Blocked        bool   `json:"blocked"`
				LocalIPDetails struct {
					IPAddressV4 string `json:"ipAddressV4"`
				} `json:"localIpDetails"`
			} `json:"networkConnectionAction,omitempty"`
			DNSRequestAction struct {
				Domain   string `json:"domain"`
				Protocol string `json:"protocol"`
				Blocked  bool   `json:"blocked"`
			} `json:"dnsRequestAction,omitempty"`
		} `json:"action"`
		ResourceRole   string `json:"resourceRole"`
		AdditionalInfo struct {
		} `json:"additionalInfo"`
		Evidence       interface{} `json:"evidence"`
		EventFirstSeen time.Time   `json:"eventFirstSeen"`
		EventLastSeen  time.Time   `json:"eventLastSeen"`
		Archived       bool        `json:"archived"`
		Count          int         `json:"count"`
	} `json:"service"`
	Severity    int       `json:"severity"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
}

// Handler handles the CloudWatch Event
func Handler(ctx context.Context, event events.CloudWatchEvent) {
	var jiraCommentIssueProgress string

	//log.Print(string(event.Detail))
	eventJSON, _ := json.MarshalIndent(event.Detail, "", "  ")
	//log.Print(string(eventJSON))
	var snsmessage SNSMessage
	var p string

	err := json.Unmarshal(eventJSON, &snsmessage)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	if snsmessage.Severity >= 7 {
		p = "1-Critical"
	} else if snsmessage.Severity >= 4 && snsmessage.Severity < 7 {
		p = "2-Major"
	} else {
		p = "3-Normal"
	}

	jiraCommentIssueProgress += snsmessage.Service.ServiceName + " " + "Finding ID: " + snsmessage.ID + " Analysis\n"
	log.Printf("Title: %v", snsmessage.Title)
	log.Printf("Description: %v", snsmessage.Description)
	log.Printf("Finding ID: %v", snsmessage.ID)
	log.Printf("Account: %v", snsmessage.AccountID)
	jiraCommentIssueProgress += "AWS Account ID: " + snsmessage.AccountID + "\n"
	log.Printf("Region: %v", snsmessage.Region)
	jiraCommentIssueProgress += "AWS Region: " + snsmessage.Region + "\n"
	log.Printf("GuardDuty Finding ARN: %v", snsmessage.Arn)
	log.Printf("GuardDuty Finding Type: %v", snsmessage.Type)

	//if finding type does not contain Kubernetes proceed creating ticket as usual else create a file with the finding details and attach it to jira - see issue https://surveymonkey.atlassian.net/browse/SEC-8017
	str := snsmessage.Type //snsmessage.Type has the GD finding type
	gdfindingtypecheck := "Kubernetes"
	if !strings.Contains(str, gdfindingtypecheck) {
		_, err := logJiraforThreat(snsmessage.Title, snsmessage.Description+"\n"+jiraCommentIssueProgress+"\nExported Finding\n"+"{code:javascript}"+string(eventJSON)+"{code}", "SECHUB", p)
		if err != nil {
			log.Fatalf("ERROR: %v", err)
		}
	} else {
		//create a ticket without the exported finding data for Kubernetes findings
		t, err := logJiraforThreat(snsmessage.Title, snsmessage.Description+"\n"+jiraCommentIssueProgress+"\nExported findings for Kubernetes finding types exceed Jira character limitations and hence will be attached in this ticket.\n", "SECHUB", p)
		if err != nil {
			log.Fatalf("ERROR: %v", err)
		}
		//create a file with name gd finding id.txt in the tmp folder
		fname := "/tmp/" + snsmessage.ID + ".txt"
		//Create and open the file
		file, err := os.Create(fname)
		if err != nil {
			log.Fatalf("ERROR: %v", err)
		}
		defer file.Close()
		//Write the event detail to the file
		_, err = file.WriteString(string(eventJSON))
		if err != nil {
			log.Fatalf("ERROR: %v", err)
		}

		//Get file info
		fileInfo, err := os.Stat(fname)
		if err != nil {
			log.Fatalf("ERROR: %v", err)
		}

		//Calculate file size
		fileSizeKB := float64(fileInfo.Size()) / 1024

		//Print the file name and size
		log.Printf("Successfully wrote guardduty finding %s detail to file %s. File size: %.2f KB\n", snsmessage.ID, fname, fileSizeKB)

		//Attach File to Jira
		err = attachFileToJira(t.ID, fname)
		if err != nil {
			log.Fatalf("ERROR: %v", err)
		}

	}
}

func attachFileToJira(issueID, fname string) error {
	file, err := os.Open(fname)
	if err != nil {
		return err
	}

	defer file.Close()

	var requestBody bytes.Buffer
	writer := multipart.NewWriter(&requestBody)
	part, err := writer.CreateFormFile("file", filepath.Base(fname))
	if err != nil {
		return err
	}

	if _, err := io.Copy(part, file); err != nil {
		return err
	}

	writer.Close()

	req, err := http.NewRequest("POST", fmt.Sprintf("https://surveymonkey.atlassian.net/rest/api/2/issue/%s/attachments", issueID), &requestBody)
	if err != nil {
		return err
	}

	//Calling Secrets Manager
	s := getSecret()
	var j JiraSecret
	err = json.Unmarshal([]byte(s), &j)
	if err != nil {
		return err
	}

	ju := j.Jirausername
	jp := j.Jirapassword
	req.SetBasicAuth(ju, jp)
	req.Header.Set("X-Atlassian-Token", "no-check")
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Print(string(body))
		return err
	}

	return nil
}

func logJiraforThreat(t string, d string, q string, p string) (JiraTicket, error) {
	log.Print("Logging Jira for Threat detected")
	var ticket JiraTicket
	data := Payload{
		Fields{
			Project:     Project{Key: q},
			Summary:     "[GuardDuty MNTV US Org] " + t,
			Description: d,
			Issuetype:   Issuetype{Name: "Task"},
			Priority:    Priority{Name: p},
		},
	}
	payloadBytes, err := json.Marshal(data)
	if err != nil {
		return ticket, err
	}
	body := bytes.NewReader(payloadBytes)
	req, err := http.NewRequest("POST", "https://surveymonkey.atlassian.net/rest/api/2/issue/", body)
	if err != nil {
		return ticket, err
	}

	//Calling Secrets Manager
	s := getSecret()
	var j JiraSecret
	err1 := json.Unmarshal([]byte(s), &j)
	if err1 != nil {
		return ticket, err1
	}

	ju := j.Jirausername
	jp := j.Jirapassword
	req.SetBasicAuth(ju, jp)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ticket, err
	}
	log.Print("-----JIRA response-----")
	defer resp.Body.Close()
	respbody, err := io.ReadAll(resp.Body)
	if err != nil {
		return ticket, err
	}

	log.Print(string(respbody))

	err2 := json.Unmarshal(respbody, &ticket)
	if err2 != nil {
		return ticket, err2
	}

	log.Printf("JIRA Issue ID: %v", ticket.ID)
	log.Printf("JIRA Key: %v", ticket.Key)
	jiraIssueKey := ticket.Key
	log.Printf("JIRA Issue URL: %v", "https://surveymonkey.atlassian.net/browse/"+jiraIssueKey)

	return ticket, nil

}

func getSecret() (secret string) {
	var secretString string
	secretName := "JiraAutomationCredentials"
	region := "us-west-2"
	ctx := context.TODO()
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		log.Fatalf("ERROR: Unable to load SDK config, %v", err)
	}

	//Create a Secrets Manager client
	svc := secretsmanager.NewFromConfig(cfg)
	input := &secretsmanager.GetSecretValueInput{
		SecretId:     aws.String(secretName),
		VersionStage: aws.String("AWSCURRENT"), // VersionStage defaults to AWSCURRENT if unspecified
	}

	result, err := svc.GetSecretValue(ctx, input)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	if result.SecretString != nil {
		secretString = *result.SecretString
	}
	return secretString
}

func main() {
	lambda.Start(Handler)
}
