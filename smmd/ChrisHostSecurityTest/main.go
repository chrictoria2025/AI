package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials/stscreds"
	"github.com/aws/aws-sdk-go-v2/service/configservice"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/crowdstrike/gofalcon/falcon"
	"github.com/crowdstrike/gofalcon/falcon/client/hosts"
	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

// Oomnitza credentials stored in secret manager
type OomnitzaSecret struct {
	Name  string `json:"name"`
	Token string `json:"token"`
}

// Crowdstrike Secret
type CrowdstrikeSecret struct {
	ClientId     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
	Cid          string `json:"cid"`
}

// Zscaler Secret
type ZscalerSecret struct {
	ApiKey    string `json:"apiKey"`
	SecretKey string `json:"secretKey"`
}

// Device represents the structure of the device data returned by the Zscaler API
type Device struct {
	PolicyName   string `json:"policyName"`
	AgentVersion string `json:"agentVersion"`
	User         string `json:"user"`
	MachineHost  string `json:"machineHostname"`
	ZiaHealth    string `json:"ziaHealth"`
}

// Deployed Hosts Oomnitza
type DeployedHostsOomnitza struct {
	EquipmentID                      string `json:"equipment_id"`
	Version                          string `json:"version"`
	CreationDate                     int    `json:"creation_date"`
	ChangeDate                       int    `json:"change_date"`
	Location                         string `json:"location"`
	Stockroom                        string `json:"stockroom"`
	AssignedTo                       string `json:"assigned_to"`
	Barcode                          string `json:"barcode"`
	Deleted                          string `json:"deleted"`
	OperatingSystem                  string `json:"operating_system"`
	AssetType                        string `json:"asset_type"`
	SerialNumber                     string `json:"serial_number"`
	Department                       string `json:"department"`
	Status                           string `json:"status"`
	Manufacturer                     string `json:"manufacturer"`
	Model                            string `json:"model"`
	DeviceName                       string `json:"device_name"`
	CurrentlyLoggedInUser            string `json:"currently_logged_in_user"`
	IPAddress                        string `json:"ip_address"`
	MacAddress                       string `json:"mac_address"`
	ImeiMeid                         string `json:"imei__meid"`
	CPU                              string `json:"cpu"`
	LastCheckInDate                  int    `json:"last_check_in_date"`
	IsEncrypted                      string `json:"is_encrypted"`
	IsAntivirusEnabled               string `json:"is_antivirus_enabled"`
	AssignedUserLocation             string `json:"assigned_user_location"`
	OsVersion                        string `json:"os_version"`
	DeployedLocation                 string `json:"deployed_location"`
	AssignedUserStatus               string `json:"assigned_user_status"`
	ToBeCollected1                   string `json:"to_be_collected_1"`
	ModelIdentifier                  string `json:"model_identifier"`
	Username1                        string `json:"username_1"`
	ProcessorType                    string `json:"processor_type"`
	MultipleAssets                   string `json:"multiple_assets"`
	AssignedUserManager              string `json:"assigned_user_manager"`
	IntuneIsRegisteredInAzureAd      string `json:"intune_is_registered_in_azure_ad"`
	DeploymentDate                   int    `json:"deployment_date"`
	CurrentlyAssignedTo              string `json:"currently_assigned_to"`
	PoliceReportFiled                string `json:"police_report_filed"`
	JamfIsSupervised                 string `json:"jamf_is_supervised"`
	IntuneEnrolledDatetime           string `json:"intune_enrolled_datetime"`
	StorageRoom                      string `json:"storage_room"`
	JamfID                           string `json:"jamf_id"`
	JamfFirewallStatus               string `json:"jamf_firewall_status"`
	IntuneID                         string `json:"intune_id"`
	JamfEnrollmentDeviceAssignedDate int    `json:"jamf_enrollment_device_assigned_date"`
	LaptopType                       string `json:"laptop_type"`
	AssetRegion                      string `json:"asset_region"`
	AssignedUserLaptopCount          int    `json:"assigned_user_laptop_count"`
	UID                              int    `json:"uid"`
}

type EC2ResourceIdTags struct {
	ResourceID string `json:"resourceId"`
	AccountID  string `json:"accountId"`
	Region     string `json:"awsRegion"`
	Tags       []struct {
		Tag   string `json:"tag"`
		Value string `json:"value"`
		Key   string `json:"key"`
	} `json:"tags"`
}

type ChApiKey struct {
	RefreshToken string `json:"refresh_token"`
}

type ChAccessToken struct {
	AccessToken string `json:"access_token"`
}

type ChEndpoint struct {
	Id                  string `json:"id"`
	Hostname            string `json:"hostname"`
	MachineSerialNumber string `json:"machine_serial_number"`
	DeploymentGroup     string `json:"deployment_group"`
	Os                  string `json:"os"`
	OsVersion           string `json:"os_version"`
	SensorVersion       string `json:"sensor_version"`
	LastActiveUserName  string `json:"last_active_username"`
	LastActiveUserId    string `json:"last_active_user_id"`
	LastActive          string `json:"last_active"`
	Status              string `json:"status"`
}

type ChResponseBody struct {
	Type      string       `json:"type"`
	Size      int          `json:"size"`
	Resources []ChEndpoint `json:"resources"`
}

func main() {
	t := time.Now()
	log.Println("Host Security Tool Coverage task on ECS Fargate")
	ctx := context.TODO()
	reg := "us-west-2"
	usOrgRole := "arn:aws:iam::597570362051:role/g-secops-api"
	euOrgRole := "arn:aws:iam::770287052800:role/g-secops-api"

	oomnitzaApiTokenSecretName := "OomnitzaApiToken"
	oomnitzaUrl := "https://surveymonkey.oomnitza.com/api/v3/assets"
	crwdMntvSecretName := "CrwdAutomationCredsMntvTenant"
	crwdMntvAiSecretName := "CrwdAutomationCredsMntvAiTenant"
	zscalerSecretName := "ZscalerAPIToken"
	spreadsheetId := "10MN6aWSAy2xG7C6ZnI4B45u66aYIZ5EMCsdgBnXRJCE" //2025
	cyberHavenSecretName := "CyberHavenApiKeyV2"
	cyberHavenAuthEndpoint := "https://surveymonkey.cyberhaven.io/public/v2/auth/token/access"
	cyberHavenEndpointsListUrl := "https://surveymonkey.cyberhaven.io/public/v2/endpoints/list"
	securitytoolnc := make(map[string]string)                //stores total device from oomnitza, crowdstrike, zscaler and cyberhaven non compliance numbers
	crwdCorpAgentVersionDistro := make(map[string]int64)     //Populate a map of agentversion and number of devices on that version
	zsCorpAgentVersionDistro := make(map[string]int64)       //Populate a map of agentversion and number of devices on that version
	chCorpAgentVersionDistro := make(map[string]int64)       //Populate a map of agentversion and number of devices on that version
	crwdSMApplyAgentVersionDistro := make(map[string]int64)  //Populate a map of agentversion and number of SM Apply hosts on that version
	crwdUsabillaAgentVersionDistro := make(map[string]int64) //Populate a map of agentversion and number of Usabilla hosts on that version
	crwdEC2USOrgAgentVersionDistro := make(map[string]int64) //Populate a map of agentversion and number of EC2 hosts in US Org on that version
	crwdEC2EUOrgAgentVersionDistro := make(map[string]int64) //Populate a map of agentversion and number of EC2 hosts in EU Org on that version

	// Map to store details of devices returned by crowdstrike with hostname as key
	crwdDeviceDetailsMap := make(map[string][]string)
	// filter groups:'1e75f70cdab2463dbed8f9d84c1a1e2c' to get crowdstrike momentive tenant hosts grouped as Workstations
	filterCrwdCorpHosts := "groups:'1e75f70cdab2463dbed8f9d84c1a1e2c'"
	// filter service_provider_account_id:'952640041478' for smapply hosts in crowdstrike
	filterCrwdSMApplyHosts := "service_provider_account_id:'952640041478'"
	// filter service_provider_account_id:'893142797386' for smapply hosts in crowdstrike
	filterCrwdWufooHosts := "service_provider_account_id:'893142797386'"
	//AWS Config aggregator query for running EC2 in SM Apply account
	smApplyEc2Query := "SELECT resourceId, accountId, awsRegion, tags WHERE resourceType = 'AWS::EC2::Instance' AND accountId = '952640041478' AND configuration.state.name = 'running'"
	usabillaEc2Query := "SELECT resourceId, accountId, awsRegion, tags WHERE resourceType = 'AWS::EC2::Instance' AND accountId IN ('546972026364','483369926617','576964557838','644152709166','344894627543') AND configuration.state.name = 'running'"
	ec2USandEUQuery := "SELECT resourceId, accountId, awsRegion, tags WHERE resourceType = 'AWS::EC2::Instance' AND configuration.state.name = 'running'"
	configaggname := "smsecops-svmk-config-aggregator"
	useuconfigaggname := "aws-controltower-GuardrailsComplianceAggregator"
	filterCrwdUsabillaHosts := "(service_provider_account_id:'546972026364',service_provider_account_id:'483369926617',service_provider_account_id:'576964557838',service_provider_account_id:'644152709166',service_provider_account_id:'344894627543')+(last_seen:>='now-24h'+last_seen:<'now')"
	filterCrwdAllHostsLastSeenLastDayMinusUsabilla := "(service_provider_account_id:!'546972026364'+service_provider_account_id:!'483369926617'+service_provider_account_id:!'576964557838'+service_provider_account_id:!'644152709166'+service_provider_account_id:!'344894627543')+(last_seen:>='now-24h'+last_seen:<'now')" //last seen last day

	//Load default config
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(reg))
	if err != nil {
		log.Fatalf("In main ERROR: %v", err)
	}

	//Calling Secrets Manager for oomnitzasecret
	s, gsecerr := getSecret(oomnitzaApiTokenSecretName, "us-west-2")
	if gsecerr != nil {
		log.Fatalf("In main ERROR: %v", gsecerr)
	}

	var o OomnitzaSecret
	err = json.Unmarshal([]byte(s), &o)
	if err != nil {
		log.Fatalf("In main ERROR: %v\n", err)
	}

	oomnitzaApiToken := o.Token

	allHosts, err := getAllOomnitzaHosts(oomnitzaApiToken, oomnitzaUrl)
	if err != nil {
		log.Fatalf("In main ERROR: %v", err)
	}

	log.Println("Number of hosts that matches filter: (assigned_to isnt NULL) and (status eq 'Deployed') and (assigned_user_status eq 'True') and (to_be_collected_1 eq '0') and (last_check_in_date in THISMONTH()): ", len(allHosts))

	securitytoolnc["Total"] = fmt.Sprintf("%d", len(allHosts))

	//Get Crowdstrike Momentive Tenant (Corp/Azure) secret - CrwdAutomationCredsMntvTenant
	//arn:aws:secretsmanager:us-west-2:226349544664:secret:CrwdAutomationCredsMntvTenant-D7VQpz

	crwdmntvsec, err := getSecret(crwdMntvSecretName, "us-west-2")
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	var cs CrowdstrikeSecret
	err = json.Unmarshal([]byte(crwdmntvsec), &cs)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	//Call CrwdGetHostData function for Corp Hosts
	err = crwdGetHostData(ctx, crwdDeviceDetailsMap, filterCrwdCorpHosts, cs.ClientId, cs.ClientSecret, false)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	// Lookup oomnitza device name in crwdstrike data and print oomnitza device name == crwd hostname. in oomnitza devicename in some cases is not equal to device serial number
	var deployedHostsNoCrwd []string

	for _, ohost := range allHosts {
		deviceName := ohost.DeviceName
		if details, found := crwdDeviceDetailsMap[deviceName]; found {
			crwdCorpAgentVersionDistro[details[0]]++
		} else {
			deployedHostsNoCrwd = append(deployedHostsNoCrwd, deviceName)
		}
	}

	crwdNc := float64(len(deployedHostsNoCrwd)) / float64(len(allHosts)) * 100
	securitytoolnc["CRWD"] = fmt.Sprintf("%.2f", crwdNc)

	log.Println("Number of deployed hosts that do not have Crowdstrike on them: ", len(deployedHostsNoCrwd))
	log.Println("Percentage of deployed hosts that do not have Crowdstrike on them: ", securitytoolnc["CRWD"])
	log.Println("CRWD agent version distribution for corp devices: ", crwdCorpAgentVersionDistro)

	//Call CrwdGetHostData function for SMApply Hosts
	err = crwdGetHostData(ctx, crwdDeviceDetailsMap, filterCrwdSMApplyHosts, cs.ClientId, cs.ClientSecret, false)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	//Get SMApply EC2 data from AWS Config based on account number and configuration state running
	smApplyEc2, err := getLegacyEC2DataFromConfigAgg(ctx, cfg, smApplyEc2Query, configaggname)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	log.Println("Total SM Apply EC2 hosts running - data from AWS Config aggregator: ", len(smApplyEc2))

	//Check SM Apply EC2 hosts returned from AWS Config exists in Crowdstrike
	var smApplyHostsNoCrwd []string

	for _, smahost := range smApplyEc2 {
		for _, smahosttag := range smahost.Tags {
			if smahosttag.Key == "Name" {
				smahostName := smahosttag.Value + ".smapply.tech"
				log.Printf("Checking if %s is in crowdstrike data\n", smahostName)
				if smadetails, smafound := crwdDeviceDetailsMap[smahostName]; smafound {
					log.Println("Found: ", smahostName, smadetails)
					crwdSMApplyAgentVersionDistro[smadetails[0]]++
				} else {
					log.Println("Not Found: ", smahostName, smadetails)
					smApplyHostsNoCrwd = append(smApplyHostsNoCrwd, smahostName)
				}
			}
		}
	}

	crwdSMANc := float64(len(smApplyHostsNoCrwd)) / float64(len(smApplyEc2)) * 100
	securitytoolnc["TotalSMAEC2"] = fmt.Sprintf("%d", len(smApplyEc2))
	securitytoolnc["CRWDSMA"] = fmt.Sprintf("%.2f", crwdSMANc)

	log.Println("Number of running SM Apply hosts that do not have Crowdstrike on them: ", len(smApplyHostsNoCrwd))
	log.Println("Percentage of running SM Apply hosts that do not have Crowdstrike on them: ", securitytoolnc["CRWDSMA"])
	log.Println("CRWD agent version distribution for SM Apply running hosts: ", crwdSMApplyAgentVersionDistro)

	//Get Crowdstrike Momentive Ai Tenant secret - CrwdAutomationCredsMntvAiTenant
	//arn:aws:secretsmanager:us-west-2:226349544664:secret:CrwdAutomationCredsMntvAiTenant-47IGwn

	crwdmntvaisec, err := getSecret(crwdMntvAiSecretName, "us-west-2")
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	var csMai CrowdstrikeSecret
	err = json.Unmarshal([]byte(crwdmntvaisec), &csMai)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	//Call CrwdGetHostData function for Usabilla Hosts
	err = crwdGetHostData(ctx, crwdDeviceDetailsMap, filterCrwdUsabillaHosts, csMai.ClientId, csMai.ClientSecret, true)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	//Get Usabilla EC2 data from AWS Config based on account number and configuration state running
	usabillaEc2, err := getLegacyEC2DataFromConfigAgg(ctx, cfg, usabillaEc2Query, configaggname)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	log.Println("Total Usabilla EC2 hosts running - data from AWS Config aggregator: ", len(usabillaEc2))

	//Check Usabilla EC2 hosts returned from AWS Config exists in Crowdstrike
	var usabillaHostsNoCrwd []EC2ResourceIdTags
	usabillaRfmData := make(map[string]string)
	for _, ubhost := range usabillaEc2 {
		ubhostName := ubhost.ResourceID
		log.Printf("Checking if %s is in crowdstrike data\n", ubhostName)
		if ubdetails, ubfound := crwdDeviceDetailsMap[ubhostName]; ubfound {
			log.Println("Found: ", ubhostName, ubdetails)
			crwdUsabillaAgentVersionDistro[ubdetails[0]]++
			if ubdetails[2] == "yes" {
				usabillaRfmData[ubhostName] = "RFM"
			}
		} else {
			log.Println("Not Found: ", ubhostName, ubdetails)
			var u EC2ResourceIdTags
			u.AccountID = ubhost.AccountID
			u.Region = ubhost.Region
			u.ResourceID = ubhost.ResourceID
			usabillaHostsNoCrwd = append(usabillaHostsNoCrwd, u)
		}
	}

	crwdUbNc := float64(len(usabillaHostsNoCrwd)) / float64(len(usabillaEc2)) * 100
	securitytoolnc["TotalUBEC2"] = fmt.Sprintf("%d", len(usabillaEc2))
	securitytoolnc["CRWDUB"] = fmt.Sprintf("%.2f", crwdUbNc)

	log.Println("Number of running Usabilla hosts that do not have Crowdstrike on them: ", len(usabillaHostsNoCrwd))
	log.Println("Percentage of running Usabilla hosts that do not have Crowdstrike on them: ", securitytoolnc["CRWDUB"])
	log.Println("CRWD agent version distribution for Usabilla running hosts: ", crwdUsabillaAgentVersionDistro)
	log.Println("Number of Usabilla hosts in Reduced Functionality Mode (RFM): ", len(usabillaRfmData))

	//Call CrwdGetHostData function for Wufoo hosts Momentive tenant
	err = crwdGetHostData(ctx, crwdDeviceDetailsMap, filterCrwdWufooHosts, cs.ClientId, cs.ClientSecret, true)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	//Call CrwdGetHostData function for all Crowdstrike Hosts last seen last day in Momentive Ai tenant
	err = crwdGetHostData(ctx, crwdDeviceDetailsMap, filterCrwdAllHostsLastSeenLastDayMinusUsabilla, csMai.ClientId, csMai.ClientSecret, true)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	//Get EC2 data from AWS Config aggregator in US Org with EC2 configuration state running
	usEc2, err := getOrgEC2DataFromConfigAgg(ctx, cfg, ec2USandEUQuery, useuconfigaggname, "us-west-2", usOrgRole)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	//this list of ec2 will also contain ec2 from 893142797386 (mntv-us-wufoo-01). Note: Wufoo instances report into Momentive tenant.
	log.Println("Total EC2 hosts running - data from US AWS Config aggregator: ", len(usEc2))

	//Get EC2 data from AWS Config aggregator in US Org with EC2 configuration state running
	euEc2, err := getOrgEC2DataFromConfigAgg(ctx, cfg, ec2USandEUQuery, useuconfigaggname, "eu-west-1", euOrgRole)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	log.Println("Total EC2 hosts running - data from EU AWS Config aggregator: ", len(euEc2))

	//Check US Org EC2 hosts returned from AWS Config exists in Crowdstrike
	var usOrgEC2HostsNoCrwd []EC2ResourceIdTags
	for _, ushost := range usEc2 {
		usHostName := ushost.ResourceID
		log.Printf("Checking if %s is in crowdstrike data\n", usHostName)
		if usHostdetails, usHostfound := crwdDeviceDetailsMap[usHostName]; usHostfound {
			log.Println("Found: ", usHostName, usHostdetails)
			crwdEC2USOrgAgentVersionDistro[usHostdetails[0]]++
		} else {
			log.Println("Not Found: ", usHostName)
			var h EC2ResourceIdTags
			h.AccountID = ushost.AccountID
			h.Region = ushost.Region
			h.ResourceID = ushost.ResourceID
			usOrgEC2HostsNoCrwd = append(usOrgEC2HostsNoCrwd, h)
		}
	}

	crwdUSEC2Nc := float64(len(usOrgEC2HostsNoCrwd)) / float64(len(usEc2)) * 100
	securitytoolnc["TotalUSEC2"] = fmt.Sprintf("%d", len(usEc2))
	securitytoolnc["CRWDUSEC2"] = fmt.Sprintf("%.2f", crwdUSEC2Nc)

	log.Println("Number of running US Org EC2 hosts that do not have Crowdstrike on them: ", len(usOrgEC2HostsNoCrwd))
	log.Println("Percentage of running US Org EC2 hosts that do not have Crowdstrike on them: ", securitytoolnc["CRWDUSEC2"])
	log.Println("CRWD agent version distribution for US Org EC2 running hosts: ", crwdEC2USOrgAgentVersionDistro)

	//Check EU Org EC2 hosts returned from AWS Config exists in Crowdstrike
	var euOrgEC2HostsNoCrwd []EC2ResourceIdTags
	for _, euhost := range euEc2 {
		euHostName := euhost.ResourceID
		log.Printf("Checking if %s is in crowdstrike data\n", euHostName)
		if euHostdetails, euHostfound := crwdDeviceDetailsMap[euHostName]; euHostfound {
			log.Println("Found: ", euHostName, euHostdetails)
			crwdEC2EUOrgAgentVersionDistro[euHostdetails[0]]++
		} else {
			log.Println("Not Found: ", euHostName)
			var h EC2ResourceIdTags
			h.AccountID = euhost.AccountID
			h.Region = euhost.Region
			h.ResourceID = euhost.ResourceID
			euOrgEC2HostsNoCrwd = append(euOrgEC2HostsNoCrwd, h)
		}
	}

	crwdEUEC2Nc := float64(len(euOrgEC2HostsNoCrwd)) / float64(len(euEc2)) * 100
	securitytoolnc["TotalEUEC2"] = fmt.Sprintf("%d", len(euEc2))
	securitytoolnc["CRWDEUEC2"] = fmt.Sprintf("%.2f", crwdEUEC2Nc)

	log.Println("Number of running EU Org EC2 hosts that do not have Crowdstrike on them: ", len(euOrgEC2HostsNoCrwd))
	log.Println("Percentage of running EU Org EC2 hosts that do not have Crowdstrike on them: ", securitytoolnc["CRWDEUEC2"])
	log.Println("CRWD agent version distribution for EU Org EC2 running hosts: ", crwdEC2EUOrgAgentVersionDistro)

	//Get Zscaler secret - ZscalerAPIToken
	//arn:aws:secretsmanager:us-west-2:226349544664:secret:ZscalerAPIToken-J4vezO

	zscalersec, err := getSecret(zscalerSecretName, "us-west-2")
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	var zs ZscalerSecret
	err = json.Unmarshal([]byte(zscalersec), &zs)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	zsJWTToken, err := GetJWTToken(zs.ApiKey, zs.SecretKey)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	zsDevices, err := QueryDevices(zsJWTToken)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	log.Println("Number of devices received from Zscaler: ", len(zsDevices))

	// Map to store details of devices returned by zscaler with hostname as key
	zsDeviceDetailsMap := make(map[string][]string)
	// Map to store devices with inactive ZIA health
	zsInactiveZiaDevices := make(map[string]string)

	// Process the list of zscaler devices and populate the zsDeviceDetailsMap with MachineHost as key and a slice of string as value that contains the agent version, policy name, user, and zia health
	for _, zsdevice := range zsDevices {
		if zsdevice.MachineHost != "" && zsdevice.AgentVersion != "" {
			//fix to account for zsdevice machinehostname stored in lowercase
			zsDeviceDetailsMap[strings.ToUpper(zsdevice.MachineHost)] = []string{
				zsdevice.AgentVersion,
				zsdevice.PolicyName,
				zsdevice.User,
				zsdevice.ZiaHealth,
			}
			// Track devices with inactive ZIA health
			if zsdevice.ZiaHealth == "Inactive" {
				zsInactiveZiaDevices[strings.ToUpper(zsdevice.MachineHost)] = zsdevice.ZiaHealth
			}
		} else {
			log.Println("Zscaler device was not added to map: ", zsdevice)
		}
	}

	log.Println("Number of devices added to Zscaler device map: ", len(zsDeviceDetailsMap))
	log.Println("Number of devices with inactive ZIA health: ", len(zsInactiveZiaDevices))

	// Lookup oomnitza device serial number in zscaler data and print
	var deployedHostsNoZS []string

	for _, ohost := range allHosts {
		deviceName := ohost.DeviceName

		if details, found := zsDeviceDetailsMap[deviceName]; found {
			// fmt.Printf("Oomnitza Serial: %s, Zscaler Agent Version: %s\n", deviceName, details[0])
			zsCorpAgentVersionDistro[details[0]]++
		} else {
			// fmt.Printf("Oomnitza Serial: %s, not found in Zscaler data.\n", deviceName)
			deployedHostsNoZS = append(deployedHostsNoZS, deviceName)
		}
	}

	zsNc := (float64(len(deployedHostsNoZS)) / float64(len(allHosts))) * 100
	securitytoolnc["ZS"] = fmt.Sprintf("%.2f", zsNc)
	log.Println("Number of deployed hosts that do not have Zscaler on them: ", len(deployedHostsNoZS))
	log.Println("Percentage of deployed hosts that do not have Zscaler on them: ", zsNc)
	log.Println("ZS agent version distribution for corp devices: ", zsCorpAgentVersionDistro)
	// log.Println(deployedHostsNoZS)

	//Get CyberHaven Secret
	chsecret, err := getSecret(cyberHavenSecretName, "us-west-2")
	if err != nil {
		log.Fatalf("In main fetching cyberhaven secret ERROR: %v", err)
	}

	chres, err := http.Post(cyberHavenAuthEndpoint, "application/json", bytes.NewBufferString(chsecret))
	if err != nil {
		log.Fatalf("In main http post cyberhaven auth ERROR: %v", err)
	}
	defer chres.Body.Close()

	body, err := io.ReadAll(chres.Body)
	if err != nil {
		log.Fatalf("In main http post cyberhaven api ERROR: %v", err)
	}

	var chAccessToken ChAccessToken
	err = json.Unmarshal(body, &chAccessToken)
	if err != nil {
		log.Fatalf("In main cyberhaven resp unmarshaling ERROR: %v", err)
	}

	accToken := chAccessToken.AccessToken

	//Make a request to the cyberhaven endpoints list

	chendpointslistreq, err := http.NewRequest("POST", cyberHavenEndpointsListUrl, bytes.NewBufferString(`{"page_request":{"size":5000}}`))
	if err != nil {
		log.Fatalf("In main cyberhaven new request endpoints list ERROR: %v", err)
	}

	//Set headers
	chendpointslistreq.Header.Set("Content-Type", "application/json")
	chendpointslistreq.Header.Set("Accept", "application/json")
	chendpointslistreq.Header.Set("Authorization", "Bearer "+accToken)

	//Create http client
	client := &http.Client{}
	chEndpointsListRes, err := client.Do(chendpointslistreq)
	if err != nil {
		log.Fatalf("In main cyberhaven error making post request to endpoints list ERROR: %v", err)
	}

	defer chEndpointsListRes.Body.Close()

	//Read the response body
	chresbody, err := io.ReadAll(chEndpointsListRes.Body)
	if err != nil {
		log.Fatalf("In main cyberhaven error reading response from endpoints list ERROR: %v", err)
	}

	var chRes ChResponseBody
	err = json.Unmarshal(chresbody, &chRes)
	if err != nil {
		log.Fatalf("In main cyberhaven error unmarshaling response from endpoints list ERROR: %v", err)
	}

	log.Println("Devices received from Cyberhaven: ", len(chRes.Resources))

	// Map to store details of devices returned by cyberhaven with hostname as key
	chDeviceDetailsMap := make(map[string][]string)

	// Process the list of ch devices and populate the chDeviceDetailsMap with Hostname as key and a slice of string as value that contains the associated details
	for _, chdevice := range chRes.Resources {
		if chdevice.Hostname != "" && chdevice.SensorVersion != "" {
			chDeviceDetailsMap[chdevice.Hostname] = []string{
				chdevice.SensorVersion,
				chdevice.DeploymentGroup,
				chdevice.Status,
				chdevice.LastActive,
				chdevice.Os,
				chdevice.OsVersion,
			}
		} else {
			log.Println("Cyberhaven device was not added to map: ", chdevice)
		}
	}

	log.Println("Number of devices added to Cyberhaven device map: ", len(chDeviceDetailsMap))

	// Lookup oomnitza device serial number in zscaler data and print
	var deployedHostsNoCH []string

	for _, ohost := range allHosts {
		deviceName := ohost.DeviceName

		if details, found := chDeviceDetailsMap[deviceName]; found {
			// fmt.Printf("Oomnitza Serial: %s, Cyberhaven Sensor Version: %s\n", deviceName, details[0])
			chCorpAgentVersionDistro[details[0]]++
		} else {
			// fmt.Printf("Oomnitza Serial: %s, not found in Cyberhaven data.\n", deviceName)
			deployedHostsNoCH = append(deployedHostsNoCH, deviceName)
		}
	}

	chNc := (float64(len(deployedHostsNoCH)) / float64(len(allHosts))) * 100
	securitytoolnc["CH"] = fmt.Sprintf("%.2f", chNc)
	log.Println("Number of deployed hosts that do not have Cyberhaven on them: ", len(deployedHostsNoCH))
	log.Println("Percentage of deployed hosts that do not have Cyberhaven on them: ", chNc)
	log.Println("CH sensor version distribution for corp devices: ", chCorpAgentVersionDistro)

	googleSheetSecretName := os.Getenv("GOOGLE_CREDENTIALS_SECRET_NAME")
	gsecret, err := getSecret(googleSheetSecretName, "us-west-2")
	if err != nil {
		log.Fatalf("In main fetching google secret ERROR: %v", err)
	}

	//Write the creds to a temporary file - NOTE: Workload Identity Federation is not considered secret or sensitive by Google Cloud
	credsFile := "/tmp/awsorgaccountinfoupload-a6abb6c7ca81.json"
	err = os.WriteFile(credsFile, []byte(gsecret), 0600)
	if err != nil {
		log.Fatalf("In main error writing google creds from secrets manager to file, ERROR: %v", err)
	}

	//Set the GOOGLE_APPLICATION_CREDENTIALS env var
	os.Setenv("GOOGLE_APPLICATION_CREDENTIALS", credsFile)

	gappcreds := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")
	log.Println(gappcreds)

	//Initialize Google sheets service
	sheetsService, err := sheets.NewService(ctx, option.WithCredentialsFile(credsFile))
	if err != nil {
		log.Fatalf("In main error initializing google sheet service ERROR: %v", err)
	}

	log.Println("Successfully initialized google sheet service.")

	//Get the current month and year
	now := time.Now()
	monthYear := fmt.Sprintf("%s-%d", now.Format("Jan"), now.Year())
	//Define sheet names
	sheetNameCrwd := fmt.Sprintf("%s-CRWD", monthYear)
	sheetNameZs := fmt.Sprintf("%s-ZS", monthYear)
	sheetNameCh := fmt.Sprintf("%s-CH", monthYear)

	//Ensure sheet exists
	ensureSheetExists(sheetsService, spreadsheetId, sheetNameCrwd)
	ensureSheetExists(sheetsService, spreadsheetId, sheetNameZs)
	ensureSheetExists(sheetsService, spreadsheetId, sheetNameCh)

	//Prepare the data to be written to the sheets
	dataCrwd := make([][]interface{}, len(deployedHostsNoCrwd)+len(crwdCorpAgentVersionDistro)+len(smApplyHostsNoCrwd)+len(crwdSMApplyAgentVersionDistro)+len(usabillaHostsNoCrwd)+len(crwdUsabillaAgentVersionDistro)+len(usOrgEC2HostsNoCrwd)+len(euOrgEC2HostsNoCrwd)+50)
	dataCrwd = [][]interface{}{
		{"Total deployed corp devices", securitytoolnc["Total"]},
		{"No Crowdstrike coverage (%)", securitytoolnc["CRWD"]},
		{},
		{"Oomnitza Devices not under Crowdstrike coverage"},
	}

	for _, host := range deployedHostsNoCrwd {
		dataCrwd = append(dataCrwd, []interface{}{host})
	}

	dataCrwd = append(dataCrwd, []interface{}{})

	dataCrwd = append(dataCrwd, []interface{}{"Agent Version", "Count of corp devices"})
	for k, v := range crwdCorpAgentVersionDistro {
		dataCrwd = append(dataCrwd, []interface{}{k, v})
	}

	dataCrwd = append(dataCrwd, []interface{}{})
	dataCrwd = append(dataCrwd, []interface{}{"Total SM Apply EC2 Running", securitytoolnc["TotalSMAEC2"]})
	dataCrwd = append(dataCrwd, []interface{}{"No Crowdstrike coverage (%)", securitytoolnc["CRWDSMA"]})
	dataCrwd = append(dataCrwd, []interface{}{})
	dataCrwd = append(dataCrwd, []interface{}{"SM Apply EC2 running and not under Crowdstrike coverage"})

	//add sm apply data
	for _, host := range smApplyHostsNoCrwd {
		dataCrwd = append(dataCrwd, []interface{}{host})
	}
	dataCrwd = append(dataCrwd, []interface{}{})

	dataCrwd = append(dataCrwd, []interface{}{"Agent Version", "Count of SM Apply devices"})
	for k, v := range crwdSMApplyAgentVersionDistro {
		dataCrwd = append(dataCrwd, []interface{}{k, v})
	}
	dataCrwd = append(dataCrwd, []interface{}{})

	//add usabilla data
	dataCrwd = append(dataCrwd, []interface{}{"Total Usabilla EC2 Running", securitytoolnc["TotalUBEC2"]})
	dataCrwd = append(dataCrwd, []interface{}{"No Crowdstrike coverage (%)", securitytoolnc["CRWDUB"]})
	dataCrwd = append(dataCrwd, []interface{}{"Total Usabilla hosts in RFM", len(usabillaRfmData)})

	dataCrwd = append(dataCrwd, []interface{}{})

	dataCrwd = append(dataCrwd, []interface{}{"Usabilla EC2 running and not under Crowdstrike coverage"})
	dataCrwd = append(dataCrwd, []interface{}{"Account", "Region", "Resource ID"})
	for _, host := range usabillaHostsNoCrwd {
		dataCrwd = append(dataCrwd, []interface{}{host.AccountID, host.Region, host.ResourceID})
	}
	dataCrwd = append(dataCrwd, []interface{}{})
	dataCrwd = append(dataCrwd, []interface{}{"Agent Version", "Count of Usabilla EC2 Instances"})
	for k, v := range crwdUsabillaAgentVersionDistro {
		dataCrwd = append(dataCrwd, []interface{}{k, v})
	}
	dataCrwd = append(dataCrwd, []interface{}{})

	//Add US Org
	dataCrwd = append(dataCrwd, []interface{}{"Total US Org EC2 Running", securitytoolnc["TotalUSEC2"]})
	dataCrwd = append(dataCrwd, []interface{}{"No Crowdstrike coverage in US Org(%)", securitytoolnc["CRWDUSEC2"]})
	dataCrwd = append(dataCrwd, []interface{}{})

	dataCrwd = append(dataCrwd, []interface{}{"US Org EC2 running and not under Crowdstrike coverage"})
	dataCrwd = append(dataCrwd, []interface{}{"Account", "Region", "Resource ID"})
	for _, host := range usOrgEC2HostsNoCrwd {
		dataCrwd = append(dataCrwd, []interface{}{host.AccountID, host.Region, host.ResourceID})
	}
	dataCrwd = append(dataCrwd, []interface{}{})
	dataCrwd = append(dataCrwd, []interface{}{"Agent Version", "Count of US Org EC2 Instances"})
	for k, v := range crwdEC2USOrgAgentVersionDistro {
		dataCrwd = append(dataCrwd, []interface{}{k, v})
	}
	dataCrwd = append(dataCrwd, []interface{}{})

	//Add EU Org
	dataCrwd = append(dataCrwd, []interface{}{"Total EU Org EC2 Running", securitytoolnc["TotalEUEC2"]})
	dataCrwd = append(dataCrwd, []interface{}{"No Crowdstrike coverage in EU Org(%)", securitytoolnc["CRWDEUEC2"]})
	dataCrwd = append(dataCrwd, []interface{}{})

	dataCrwd = append(dataCrwd, []interface{}{"EU Org EC2 running and not under Crowdstrike coverage"})
	dataCrwd = append(dataCrwd, []interface{}{"Account", "Region", "Resource ID"})
	for _, host := range euOrgEC2HostsNoCrwd {
		dataCrwd = append(dataCrwd, []interface{}{host.AccountID, host.Region, host.ResourceID})
	}
	dataCrwd = append(dataCrwd, []interface{}{})
	dataCrwd = append(dataCrwd, []interface{}{"Agent Version", "Count of EU Org EC2 Instances"})
	for k, v := range crwdEC2EUOrgAgentVersionDistro {
		dataCrwd = append(dataCrwd, []interface{}{k, v})
	}
	dataCrwd = append(dataCrwd, []interface{}{})

	//Prepare the data to be written to the sheets
	dataZs := make([][]interface{}, len(deployedHostsNoZS)+len(zsCorpAgentVersionDistro)+len(zsInactiveZiaDevices)+15)

	dataZs = [][]interface{}{
		{"Total deployed devices", securitytoolnc["Total"]},
		{"No Zscaler coverage (%)", securitytoolnc["ZS"]},
		{"Devices with Inactive ZIA Health", len(zsInactiveZiaDevices)},
		{},
		{"Oomnitza Devices not under Zscaler coverage"},
	}

	for _, host := range deployedHostsNoZS {
		dataZs = append(dataZs, []interface{}{host})
	}

	dataZs = append(dataZs, []interface{}{})

	dataZs = append(dataZs, []interface{}{"Agent Version", "Count of Devices"})
	for k, v := range zsCorpAgentVersionDistro {
		dataZs = append(dataZs, []interface{}{k, v})
	}

	dataZs = append(dataZs, []interface{}{})
	dataZs = append(dataZs, []interface{}{})
	dataZs = append(dataZs, []interface{}{"Devices with Inactive ZIA Health"})
	for hostname := range zsInactiveZiaDevices {
		dataZs = append(dataZs, []interface{}{hostname})
	}

	//Prepare the data to be written to the sheets
	dataCh := make([][]interface{}, len(deployedHostsNoCH)+len(chCorpAgentVersionDistro)+10)
	dataCh = [][]interface{}{
		{"Total deployed devices", securitytoolnc["Total"]},
		{"No Cyberhaven coverage (%)", securitytoolnc["CH"]},
		{},
		{"Oomnitza Devices not under Cyberhaven coverage"},
	}
	for _, host := range deployedHostsNoCH {
		dataCh = append(dataCh, []interface{}{host})
	}

	dataCh = append(dataCh, []interface{}{})

	dataCh = append(dataCh, []interface{}{"Sensor Version", "Count of Devices"})
	for k, v := range chCorpAgentVersionDistro {
		dataCh = append(dataCh, []interface{}{k, v})
	}

	writeDataToSheet(sheetsService, spreadsheetId, sheetNameCrwd, dataCrwd)
	writeDataToSheet(sheetsService, spreadsheetId, sheetNameZs, dataZs)
	writeDataToSheet(sheetsService, spreadsheetId, sheetNameCh, dataCh)

	log.Printf("Execution time: %v\n", time.Since(t))

}

func getOrgEC2DataFromConfigAgg(ctx context.Context, cfg aws.Config, query, configaggname, region, roleToAssume string) ([]EC2ResourceIdTags, error) {
	ec2 := []EC2ResourceIdTags{}

	//Assume role into US or EU Audit account
	stsSvc := sts.NewFromConfig(cfg)
	creds := stscreds.NewAssumeRoleProvider(stsSvc, roleToAssume)
	cfg.Credentials = aws.NewCredentialsCache(creds)

	//create config client
	configclient := configservice.NewFromConfig(cfg, func(o *configservice.Options) {
		o.Region = region
	})

	qi := &configservice.SelectAggregateResourceConfigInput{
		ConfigurationAggregatorName: aws.String(configaggname),
		Expression:                  aws.String(query),
	}

	err := fetchQueryResults(ctx, configclient, qi, &ec2)
	if err != nil {
		return nil, err
	}
	return ec2, nil
}

func getLegacyEC2DataFromConfigAgg(ctx context.Context, cfg aws.Config, query, configaggname string) ([]EC2ResourceIdTags, error) {
	ec2 := []EC2ResourceIdTags{}
	configclient := configservice.NewFromConfig(cfg)

	qi := &configservice.SelectAggregateResourceConfigInput{
		ConfigurationAggregatorName: aws.String(configaggname),
		Expression:                  aws.String(query),
	}

	err := fetchQueryResults(ctx, configclient, qi, &ec2)
	if err != nil {
		return nil, err
	}
	return ec2, nil
}

func fetchQueryResults(ctx context.Context, configclient *configservice.Client, qi *configservice.SelectAggregateResourceConfigInput, ec2 *[]EC2ResourceIdTags) error {
	qo, err := configclient.SelectAggregateResourceConfig(ctx, qi)
	if err != nil {
		return err
	}
	if len(qo.Results) > 0 {
		err := prepareData(ec2, qo.Results)
		if err != nil {
			return err
		}
		if qo.NextToken != nil {
			qi.NextToken = qo.NextToken
			err = fetchQueryResults(ctx, configclient, qi, ec2)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func prepareData(ec2 *[]EC2ResourceIdTags, results []string) error {
	for _, r := range results {
		var e EC2ResourceIdTags
		if err := json.Unmarshal([]byte(r), &e); err != nil {
			return err
		}
		*ec2 = append(*ec2, e)
	}
	return nil
}

// instanceid is a boolean value, if passed false then crowdstrike data will be saved by key: hostname esle when instanceid is true crowdstrike data will be saved by key: instanceid which is ec2 instance id for aws
// instance id is helpful to lookup when hostname convention for ec2 hosts are not homogenous
// instance id should not be used for corp hosts
func crwdGetHostData(ctx context.Context, crwdDeviceDetailsMap map[string][]string, filter, clientId, clientSecret string, instanceid bool) error {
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
		return err
	}

	//Query Hosts by Host Groups Workstations using the QueryDevicesByFilter

	filterhosts := filter
	limit := int64(5000)
	ghp := &hosts.QueryDevicesByFilterParams{
		Filter:  &filterhosts,
		Context: ctx,
		Limit:   &limit,
	}

	hostsClientService := falconClient.Hosts
	hostsRes, err := hostsClientService.QueryDevicesByFilter(ghp)
	if err != nil {
		return err
	}

	aids := hostsRes.Payload.Resources

	log.Printf("Crowdstrike device count for filter %s: %d", filter, len(hostsRes.Payload.Resources))

	// Crowdstrike allows getting device details for 100 aids at a time.
	const batchSize = 100

	// Batch processing
	for i := 0; i < len(aids); i += batchSize {
		end := i + batchSize
		if end > len(aids) {
			end = len(aids)
		}
		batch := aids[i:end]

		// Get details for the current batch
		// detailsParams := hosts.NewGetDeviceDetailsV2Params()
		// detailsParams.Ids = batch

		detailsResp, err := hostsClientService.GetDeviceDetailsV2(&hosts.GetDeviceDetailsV2Params{
			Ids: batch,
		})
		if err != nil {
			log.Printf("Error fetching details for batch %d-%d: %v\n", i, end, err)
			continue
		}

		// Process the response and populate the map
		for _, devicedetail := range detailsResp.Payload.Resources {
			if instanceid {
				if devicedetail.InstanceID != "" && devicedetail.AgentVersion != "" {
					crwdDeviceDetailsMap[devicedetail.InstanceID] = []string{
						devicedetail.AgentVersion,
						devicedetail.LastSeen,
						devicedetail.ReducedFunctionalityMode,
					}
				}
			} else {
				if devicedetail.Hostname != "" && devicedetail.AgentVersion != "" {
					crwdDeviceDetailsMap[devicedetail.Hostname] = []string{
						devicedetail.AgentVersion,
						devicedetail.LastSeen,
						devicedetail.ReducedFunctionalityMode,
					}
				}
			}
		}
	}

	return nil
}

func ensureSheetExists(sheetsService *sheets.Service, spreadsheetId, sheetName string) {
	//Get the spreadsheet
	spreadsheet, err := sheetsService.Spreadsheets.Get(spreadsheetId).Do()
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	//check if sheet already exists
	for _, sheet := range spreadsheet.Sheets {
		if sheet.Properties.Title == sheetName {
			return
		}
	}

	//Add the sheet if it does not exist
	addsheetRequest := &sheets.Request{
		AddSheet: &sheets.AddSheetRequest{
			Properties: &sheets.SheetProperties{
				Title: sheetName,
			},
		},
	}

	batchUpdateRequest := &sheets.BatchUpdateSpreadsheetRequest{
		Requests: []*sheets.Request{addsheetRequest},
	}

	_, err = sheetsService.Spreadsheets.BatchUpdate(spreadsheetId, batchUpdateRequest).Do()
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	log.Printf("Sheet %s added successfully", sheetName)
}

func writeDataToSheet(sheetsService *sheets.Service, spreadsheetId, sheetName string, data [][]interface{}) {
	//Prepare the values range
	valueRange := &sheets.ValueRange{
		Values: data,
	}

	_, err := sheetsService.Spreadsheets.Values.Update(spreadsheetId, sheetName+"!A1", valueRange).ValueInputOption("RAW").Do()
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}
}

// QueryDevices retrieves the list of devices using the JWT token with pagination
func QueryDevices(jwtToken string) ([]Device, error) {
	url := "https://api-mobile.zscalerthree.net/papi/public/v1/getDevices"
	client := &http.Client{}
	allDevices := []Device{}
	page := 1
	pageSize := 5000

	for {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, fmt.Errorf("error creating request: %v", err)
		}

		req.Header.Add("auth-token", jwtToken)

		// Add query parameters for pagination
		query := req.URL.Query()
		query.Add("pageSize", fmt.Sprintf("%d", pageSize))
		query.Add("page", fmt.Sprintf("%d", page))
		req.URL.RawQuery = query.Encode()

		// Make the GET request
		resp, err := client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("error making GET request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("failed to retrieve devices. Status Code: %d, Response: %s", resp.StatusCode, string(body))
		}

		// Parse the response
		var pageDevices []Device
		err = json.NewDecoder(resp.Body).Decode(&pageDevices)
		if err != nil {
			return nil, fmt.Errorf("error parsing JSON response: %v", err)
		}

		// Accumulate devices
		allDevices = append(allDevices, pageDevices...)

		// Break the loop if the number of devices is less than pageSize
		if len(pageDevices) < pageSize {
			break
		}

		// Move to the next page
		page++
	}

	return allDevices, nil
}

// GetJWTToken retrieves the JWT token using API key and secret key
func GetJWTToken(apiKey, secretKey string) (string, error) {
	url := "https://api-mobile.zscalerthree.net/papi/auth/v1/login"
	payload := map[string]string{
		"apiKey":    apiKey,
		"secretKey": secretKey,
	}
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("failed to create payload: %v", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewReader(payloadBytes))
	if err != nil {
		return "", fmt.Errorf("error creating request: %v", err)
	}
	req.Header.Add("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("error making POST request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to retrieve JWT Token. Status Code: %d, Response: %s", resp.StatusCode, string(body))
	}

	var tokenData map[string]string
	err = json.NewDecoder(resp.Body).Decode(&tokenData)
	if err != nil {
		return "", fmt.Errorf("error parsing JSON response: %v", err)
	}

	jwtToken, ok := tokenData["jwtToken"]
	if !ok {
		return "", fmt.Errorf("JWT token not found in response")
	}

	return jwtToken, nil
}

func getOomnitzaHosts(url string) ([]DeployedHostsOomnitza, error) {
	// log.Println("In getOomnitzaHosts: ", url)

	//Make the HTTP GET request
	resp, err := http.Get(url)
	if err != nil {
		log.Fatalf("In getOomnitzaHosts ERROR: %v", err)
	}

	defer resp.Body.Close()

	//Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("In getOomnitzaHosts ERROR: %v", err)
		return nil, err
	}

	//log.Println(string(body))

	var deployedHostsOomnitza []DeployedHostsOomnitza
	err = json.Unmarshal(body, &deployedHostsOomnitza)
	if err != nil {
		log.Printf("In getOomnitzaHosts Unmarshaling body in getOomnitzaHosts ERROR: %v", err)
		return nil, err
	}

	return deployedHostsOomnitza, nil
}

func getAllOomnitzaHosts(token, oomnitzaUrl string) ([]DeployedHostsOomnitza, error) {

	//Use the oomnitzaApiToken to query assets that satisy the criteria below
	//Status=Deployed,Assigned To Is Not Empty, Assigned User Status=True,To Be Collected=False
	//That criteria is the set of active SVMK employee endpoints mostly laptops that we will assess for security tool coverage

	//https://surveymonkey.oomnitza.com/api/v3/assets?api_key=18dcefed1a5d4248812d28c0ccbe7e87&filter=(assigned_to isnt NULL) and (status eq 'Deployed') and (assigned_user_status eq 'True') and (to_be_collected_1 eq '0')&skip=0&limit=5

	filters := "(assigned_to isnt NULL) and (status eq 'Deployed') and (assigned_user_status eq 'True') and (to_be_collected_1 eq '0') and (last_check_in_date in THISMONTH())"

	//Construct the query parameters
	params := url.Values{}
	params.Add("api_key", token)
	params.Add("filter", filters)

	//Paginate to get all oomnitza resources, default 200 hosts at a time.
	var allHosts []DeployedHostsOomnitza
	skip := 0
	for {
		//Construct the full url
		params.Set("skip", strconv.Itoa(skip))
		fullURL := fmt.Sprintf("%s?%s", oomnitzaUrl, params.Encode())
		//log.Println("In getAllOomnitzaHosts: ", fullURL)
		ohosts, err := getOomnitzaHosts(fullURL)
		if err != nil {
			log.Printf("In getAllOomnitzaHosts ERROR: %v", err)
			return nil, err
		}
		allHosts = append(allHosts, ohosts...)
		if len(ohosts) < 200 {
			break
		}
		skip += 200
	}
	return allHosts, nil
}

func getSecret(s, r string) (secret string, e error) {

	var secretString string
	secretName := s
	region := r

	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion(region))
	if err != nil {
		log.Printf("In getSecret Unable to load SDK config ERROR: %v", err)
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
		log.Printf("In getSecret ERROR: getSecret: Error retrieving Jira secret from Secrets Manager %v", err)
		return "", err
	}

	if result.SecretString != nil {
		secretString = *result.SecretString
	}
	return secretString, nil
}
