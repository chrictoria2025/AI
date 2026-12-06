package main

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sfn"
)

// SNSMessage structure of the incoming SNS Message that invokes the Lambda
type SNSMessage struct {
	Version    string        `json:"version"`
	ID         string        `json:"id"`
	DetailType string        `json:"detail-type"`
	Source     string        `json:"source"`
	Account    string        `json:"account"`
	Time       time.Time     `json:"time"`
	Region     string        `json:"region"`
	Resources  []interface{} `json:"resources"`
	Detail     struct {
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
	} `json:"detail"`
}

// Handler is executed by AWS Lambda in the main function.
func Handler(ctx context.Context, event events.SNSEvent) {

	//statemachine arn below is for standard state machine arn
	statemachinearn := "arn:aws:states:us-west-2:597570362051:stateMachine:GuardDutyFindingsManagerStateMachine-aDO7Wm5x6r53"

	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		log.Fatalf("ERROR: Unable to load SDK config, %v", err)
	}

	log.Printf("Count of Event Records from SNS: %v", len(event.Records))
	var snsmessage SNSMessage
	var message string

	for _, e := range event.Records {
		message = e.SNS.Message
		log.Print(message)

		err := json.Unmarshal([]byte(message), &snsmessage)
		if err != nil {
			log.Fatalf("ERROR: Handler Error unmarshaling SNS Message to message fields %v", err)
		}

		//Prepare state machine input
		i := &sfn.StartExecutionInput{
			StateMachineArn: aws.String(statemachinearn),
			Input:           aws.String(message),
		}
		// Using the Config value, create the State Machine client
		svc := sfn.NewFromConfig(cfg)
		seo, err := svc.StartExecution(ctx, i)
		if err != nil {
			log.Fatalf("ERROR: Unable to Start Execution of Step Function, %v", err)
		}
		log.Printf("State Machine Execution Arn: %v", *seo.ExecutionArn)
		log.Printf("State Machine Execution Time: %v", seo.StartDate)
	}
}

func main() {
	lambda.Start(Handler)
}
