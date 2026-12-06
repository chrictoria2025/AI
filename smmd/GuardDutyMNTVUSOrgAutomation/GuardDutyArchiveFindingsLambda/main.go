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
	"github.com/aws/aws-sdk-go-v2/service/guardduty"
)

//SNSMessage structure of the incoming SNS Message that invokes the Lambda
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

//Handler handles the CloudWatch Event
func Handler(ctx context.Context, event events.CloudWatchEvent) {

	//GuardDuty Detector IDs in SecOps AWS account by enabled regions
	gddetectorIds := map[string]string{
		"us-east-1":      "e6b9ed17520ba420cced7c895f1343dd",
		"us-east-2":      "beb9ed1772b2f146100c549f8f59358d",
		"us-west-1":      "c2b9ed17855ab4f3d1d25d106911ffc2",
		"us-west-2":      "e6b82d7b1af48fd88d1d4168f70b80e6",
		"ap-south-1":     "4ab9ed17fe61afd5f8986744567ea194",
		"ap-northeast-3": "aebc9ef9355f8dfae82dbddc63a22e04",
		"ap-northeast-2": "4cb9ed181d1d637eb1b29bd06f3c85b0",
		"ap-southeast-1": "bab9ed18395a05e749cc0e11b7460427",
		"ap-southeast-2": "5ab9ed1851538d2086c716f031a9104f",
		"ap-northeast-1": "b8b9ed186a39b90ff90d699c2560f37a",
		"ca-central-1":   "2eb9eccc2a040c18c57ddbb681c2c1b6",
		"eu-central-1":   "a0b9ed188e95e232f17655f9ce579acd",
		"eu-west-1":      "f4b8a05e768ed01e4f47e9bd474be2dc",
		"eu-west-2":      "46b9ed18c9b9f436fac00a5da119b29c",
		"eu-west-3":      "b6b9ed18f734e01a5c835e8fb0665a74",
		"eu-north-1":     "c2b9ed19193148ec8a9ffe2c7f88efbf",
		"sa-east-1":      "44b9ed195f758864f96c81fa6812b9da",
	}

	log.Print(string(event.Detail))
	eventJSON, _ := json.MarshalIndent(event.Detail, "", "  ")
	var snsmessage SNSMessage
	err := json.Unmarshal(eventJSON, &snsmessage)
	if err != nil {
		log.Print(err)
		log.Fatal("Handler: Error unmarshaling SNS Message to message fields")
	}

	log.Printf("GD Finding Region: %v", event.Region)
	//Event region is different from resource region when it's IAM
	//Event region is always same as the GD finding detector region
	log.Printf("Resource Region: %v", snsmessage.Region)
	log.Printf("GD Finding ID: %v", snsmessage.ID)
	log.Printf("GD Detector ID: %v", gddetectorIds[snsmessage.Region])
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(event.Region))
	if err != nil {
		log.Fatalf("Unable to load SDK config, %v", err)
	}

	gdclient := guardduty.NewFromConfig(cfg)
	gdafi := guardduty.ArchiveFindingsInput{
		DetectorId: aws.String(gddetectorIds[event.Region]),
		FindingIds: []string{snsmessage.ID},
	}

	_, err = gdclient.ArchiveFindings(ctx, &gdafi)
	if err != nil {
		log.Println(err)
	} else {
		log.Printf("GD Finding ID %s was archived successfully", snsmessage.ID)
	}

}

func main() {
	lambda.Start(Handler)
}
