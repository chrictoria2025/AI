package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials/stscreds"
	"github.com/aws/aws-sdk-go-v2/service/guardduty"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

var f *os.File

func main() {
	var p, r string
	var i string
	roleToAssume := "arn:aws:iam::226349544664:role/ArchiveGuardDutyFindings"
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
	fmt.Println("Setting up log files")
	f = setupLogging()
	defer f.Close()
	log.SetOutput(f)
	log.Println("Archiving GuardDuty Findings...")
	fmt.Println("Enter AWS CLI Profile Name: ")
	fmt.Scanln(&p)
	fmt.Println("Enter AWS region for GuardDuty finding: ")
	fmt.Scanln(&r)
	fmt.Println("Enter GuardDuty finding ID: ")
	fmt.Scanln(&i)
	log.Printf("AWS CLI Profile: %s\n", p)
	log.Printf("AWS Region: %s\n", r)
	log.Printf("GuardDuty Finding ID(s): %s\n", i)
	log.Printf("Role to Assume: %s", roleToAssume)
	ctx := context.TODO()
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(r), config.WithSharedConfigProfile(p))

	if err != nil {
		log.Fatal(err)
	}

	creds := stscreds.NewAssumeRoleProvider(sts.NewFromConfig(cfg), roleToAssume, func(o *stscreds.AssumeRoleOptions) {
		o.TokenProvider = stscreds.StdinTokenProvider
	})

	cfg.Credentials = aws.NewCredentialsCache(creds)
	gdclient := guardduty.NewFromConfig(cfg)
	gdafi := guardduty.ArchiveFindingsInput{
		DetectorId: aws.String(gddetectorIds[r]),
		FindingIds: []string{i},
	}

	_, err = gdclient.ArchiveFindings(ctx, &gdafi)
	if err != nil {
		log.Println(err)
	} else {
		log.Printf("GD Finding ID %s was archived successfully", i)
	}
}

func setupLogging() (f *os.File) {
	log.SetOutput(f)
	f, err := os.Create("archivegdf_" + time.Now().Format("Mon Jan _2 2006 15|04|05") + ".log")
	if err != nil {
		log.Fatal("Could not create the main log file")
	}
	fmt.Println("Logging setup is complete...")
	return f
}
