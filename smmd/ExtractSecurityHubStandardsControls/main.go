package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/360EntSecGroup-Skylar/excelize"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/securityhub"
)

func main() {
	t := time.Now()
	f := setupLogging()
	log.SetOutput(f)
	defer f.Close()
	//region := "us-west-2"
	region := "eu-west-1"
	//profile := "abanerjee-secops"
	//profile := "mntv-us-audit-admin"
	profile := "mntv-eu-audit-admin"

	ctx := context.TODO()

	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(region),
		config.WithSharedConfigProfile(profile),
	)
	if err != nil {
		log.Fatal(err)
	}

	svc := securityhub.NewFromConfig(cfg)

	//GetEnabledStandards
	sechubstandardsinput := securityhub.GetEnabledStandardsInput{}
	sechubstandardsoutput, err := svc.GetEnabledStandards(ctx, &sechubstandardsinput)
	if err != nil {
		log.Fatal(err)
	}

	xl := excelize.NewFile()
	log.Println(sechubstandardsoutput.StandardsSubscriptions)

	if len(sechubstandardsoutput.StandardsSubscriptions) > 0 {
		xl.NewSheet("Security Hub Standards Arn")
		rows := xl.GetRows("Security Hub Standards Arn")
		rowcount := len(rows)
		//Set Headers
		xl.SetCellValue("Security Hub Standards Arn", "A"+strconv.Itoa(rowcount+1), "Security Hub Standards Arn")
		for _, s := range sechubstandardsoutput.StandardsSubscriptions {
			rows := xl.GetRows("Security Hub Standards Arn")
			rowcount := len(rows)
			xl.SetCellValue("Security Hub Standards Arn", "A"+strconv.Itoa(rowcount+1), *s.StandardsSubscriptionArn)
			sechubstandardcontrolsinput := securityhub.DescribeStandardsControlsInput{
				StandardsSubscriptionArn: s.StandardsSubscriptionArn,
			}
			log.Println("Retrieving Controls for : ", *s.StandardsSubscriptionArn)
			log.Println("-----------------------------------------------------------------------------------------")
			if strings.Contains(*s.StandardsSubscriptionArn, "cis-aws-foundations-benchmark") {
				sheetname := "CIS"
				xl.NewSheet(sheetname)
				printHeader(xl, sheetname)
				writecontrolforstandard(ctx, xl, svc, &sechubstandardcontrolsinput, sheetname)
			} else if strings.Contains(*s.StandardsSubscriptionArn, "aws-foundational-security-best-practices") {
				sheetname := "AWS"
				xl.NewSheet(sheetname)
				printHeader(xl, sheetname)
				writecontrolforstandard(ctx, xl, svc, &sechubstandardcontrolsinput, sheetname)
			} else {
				sheetname := "PCI"
				xl.NewSheet(sheetname)
				printHeader(xl, sheetname)
				writecontrolforstandard(ctx, xl, svc, &sechubstandardcontrolsinput, sheetname)
			}

		}
		saveFile(xl)
	}
	log.Printf("Execution time: %v\n", time.Since(t))
}

func writecontrolforstandard(ctx context.Context, f *excelize.File, svc *securityhub.Client, sechubstandardcontrolsinput *securityhub.DescribeStandardsControlsInput, sheetname string) {
	sechubstandardcontrolsoutput, err := svc.DescribeStandardsControls(ctx, sechubstandardcontrolsinput)
	if err != nil {
		log.Println(err)
	}
	if len(sechubstandardcontrolsoutput.Controls) > 0 {
		//log.Println(*sechubstandardcontrolsoutput.Controls)
		for _, c := range sechubstandardcontrolsoutput.Controls {
			rows := f.GetRows(sheetname)
			rowcount := len(rows)
			f.SetCellValue(sheetname, "A"+strconv.Itoa(rowcount+1), *c.ControlId)
			f.SetCellValue(sheetname, "B"+strconv.Itoa(rowcount+1), c.ControlStatus)
			if c.ControlStatusUpdatedAt != nil {
				f.SetCellValue(sheetname, "C"+strconv.Itoa(rowcount+1), *c.ControlStatusUpdatedAt)
			}
			if c.DisabledReason != nil {
				f.SetCellValue(sheetname, "D"+strconv.Itoa(rowcount+1), *c.DisabledReason)
			}
			f.SetCellValue(sheetname, "E"+strconv.Itoa(rowcount+1), *c.Title)
			f.SetCellValue(sheetname, "F"+strconv.Itoa(rowcount+1), *c.Description)
			result := ""
			for _, req := range c.RelatedRequirements {
				result = result + " " + req
			}
			f.SetCellValue(sheetname, "G"+strconv.Itoa(rowcount+1), *c.RemediationUrl)
			f.SetCellValue(sheetname, "H"+strconv.Itoa(rowcount+1), c.SeverityRating)
			f.SetCellValue(sheetname, "I"+strconv.Itoa(rowcount+1), *c.StandardsControlArn)
			f.SetCellValue(sheetname, "J"+strconv.Itoa(rowcount+1), result)
		}
		if sechubstandardcontrolsoutput.NextToken != nil {
			sechubstandardcontrolsinput.NextToken = sechubstandardcontrolsoutput.NextToken
			writecontrolforstandard(ctx, f, svc, sechubstandardcontrolsinput, sheetname)
		}
	}
}

func saveFile(f *excelize.File) {
	f.DeleteSheet("Sheet1")
	if ferr := f.SaveAs("SecHub_Standards_Controls_EU" + time.Now().Format("Mon Jan _2 2006") + ".xlsx"); ferr != nil {
		log.Println(ferr)
	}
}

//Add columns in controls sheet in this function
func printHeader(f *excelize.File, sheetname string) {
	rows := f.GetRows(sheetname)
	rowcount := len(rows)
	f.SetCellValue(sheetname, "A"+strconv.Itoa(rowcount+1), "Control Id")
	f.SetCellValue(sheetname, "B"+strconv.Itoa(rowcount+1), "Control Status")
	f.SetCellValue(sheetname, "C"+strconv.Itoa(rowcount+1), "Control Status Updated At")
	f.SetCellValue(sheetname, "D"+strconv.Itoa(rowcount+1), "Disabled Reason")
	f.SetCellValue(sheetname, "E"+strconv.Itoa(rowcount+1), "Title")
	f.SetCellValue(sheetname, "F"+strconv.Itoa(rowcount+1), "Description")
	f.SetCellValue(sheetname, "G"+strconv.Itoa(rowcount+1), "Remediation URL")
	f.SetCellValue(sheetname, "H"+strconv.Itoa(rowcount+1), "Severity")
	f.SetCellValue(sheetname, "I"+strconv.Itoa(rowcount+1), "Controls Arn")
	f.SetCellValue(sheetname, "J"+strconv.Itoa(rowcount+1), "Related Requirements")
}

func setupLogging() (f *os.File) {
	f, err := os.Create("main.log")
	if err != nil {
		log.Fatal("Could not create the main log file")
	}
	log.SetOutput(f)
	f.WriteString("Logging...\n")
	fmt.Println("Logging setup is complete...")
	return f
}
