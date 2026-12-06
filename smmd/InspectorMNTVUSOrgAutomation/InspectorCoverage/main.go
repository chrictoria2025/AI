package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/360EntSecGroup-Skylar/excelize"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/inspector2"
	"github.com/aws/aws-sdk-go-v2/service/inspector2/types"
	"github.com/aws/aws-sdk-go-v2/service/organizations"
)

type InspCovDataAcc struct {
	CovDataByAccReg map[string]map[string]InspCovDataReg
}

type InspCovDataReg struct {
	CovPercent         int64
	TotalCounts        int64
	Successful         int64
	UnmanagedEC2       int64
	StoppedEC2         int64
	ScanEligExpired    int64
	UnsupportedOS      int64
	UnsupportedRuntime int64
	Noinventory        int64
	CountsByGroup      []types.Counts
}

type InspFindingAggAccReg struct {
	Acc                string
	Accname            string
	Region             string
	TotalVuln          int64
	Critical           int64
	High               int64
	Med                int64
	Coverage           int64
	TotalCounts        int64
	Successful         int64
	UnmanagedEC2       int64
	StoppedEC2         int64
	ScanEligExpired    int64
	UnsupportedOS      int64
	UnsupportedRuntime int64
	Noinventory        int64
}

func main() {
	t := time.Now()
	var choice int
	ctx := context.TODO()

	fmt.Println("Choose an option below: ")
	fmt.Println("1. Coverage by AWS account number")
	fmt.Println("2. Extract data for all US and EU accounts with coverage and finding aggregations")
	fmt.Println("3. Exit")

	fmt.Scan(&choice)

	switch choice {
	case 1:
		var org, accnum, profile string
		var regions []string
		fmt.Println("Enter the Org (US|EU): ")
		fmt.Scan(&org)
		fmt.Println("Enter an account number: ")
		fmt.Scan(&accnum)
		fmt.Println("Enter regions of interest separated by spaces: ")

		scanner := bufio.NewScanner(os.Stdin)

		for scanner.Scan() {
			regionsinput := scanner.Text()

			if regionsinput == "" {
				break
			}

			regions = strings.Fields(regionsinput)
		}

		if org == "US" {
			profile = "us-audit"
		} else {
			profile = "eu-audit"
		}

		log.Printf("Get Inspector Coverage Statistics for org %s acc %s profile %s and region(s) %v\n", org, accnum, profile, regions)
		icda, err := getCoveragebyAccNum(ctx, regions, profile, accnum)
		if err != nil {
			log.Fatalf("ERROR: %v", err)
		}

		log.Println("Printing Inspector Coverage data for acc: ", accnum)
		for k, v := range icda.CovDataByAccReg[accnum] {
			log.Printf("Coverage data for region: %s\n\n", k)
			fmt.Printf("Coverage Percent: %v\n", v.CovPercent)
			fmt.Printf("Total Counts: %d\n", v.TotalCounts)
			fmt.Printf("Successful: %d\n", v.Successful)
			fmt.Printf("Unmanaged EC2: %d\n", v.UnmanagedEC2)
			fmt.Printf("Stopped EC2: %d\n", v.StoppedEC2)
			fmt.Printf("Unsupported OS: %d\n", v.UnsupportedOS)
			fmt.Printf("Unsupported Runtime: %d\n", v.UnsupportedRuntime)
			fmt.Printf("No Inventory: %d\n", v.Noinventory)
			fmt.Printf("Scan Eligibility Expired: %d\n", v.ScanEligExpired)
		}
	case 2:
		fmt.Println("Analyzing...")
		getUSEUFindingsAggregationWritetoaFile(ctx)
	default:
		os.Exit(0)
	}

	fmt.Printf("Execution time: %v\n", time.Since(t))
}

func getUSEUFindingsAggregationWritetoaFile(ctx context.Context) {
	profiles := []string{
		"us-audit",
		"eu-audit",
	}

	regions := []string{
		"us-west-2",
		"eu-west-1",
		"ca-central-1",
	}

	//get MNTV US Org accounts first
	//get MNTV EU Org accounts next
	var activeusaccounts []string
	var activeeuaccounts []string

	for _, profile := range profiles {
		cfg, err := config.LoadDefaultConfig(ctx,
			config.WithSharedConfigProfile(profile),
		)

		if err != nil {
			log.Fatal("Could not load credentials to proceed.")
		}
		if profile == "us-audit" {
			listAccounts(ctx, cfg, nil, &activeusaccounts) //passing NextToken as nil
		} else {
			listAccounts(ctx, cfg, nil, &activeeuaccounts) //passing NextToken as nil
		}

	}

	fmt.Printf("There are %v AWS accounts to assess and aggregate findings in US.\n", len(activeusaccounts))
	fmt.Printf("There are %v AWS accounts to assess and aggregate findings in US.\n", len(activeeuaccounts))
	var allaccregfindingaggs []InspFindingAggAccReg

	//for every account in US
	for _, accus := range activeusaccounts {
		//for every region in regions
		for _, reg := range regions {
			fmt.Println("Acc: ", accus)
			fmt.Println("Region: ", reg)
			cfg, err := config.LoadDefaultConfig(ctx,
				config.WithRegion(reg),
				//for the specific account decide which profile to use
				config.WithSharedConfigProfile(profiles[0]),
			)

			if err != nil {
				log.Fatal("Could not load credentials to proceed.")
			}

			inspFindAgg(ctx, cfg, accus, reg, profiles[0], nil, &allaccregfindingaggs)

		}
	}

	//for every account in EU only region of interest is eu-west-1
	eureg := regions[1]
	euprofile := profiles[1]
	for _, acceu := range activeeuaccounts {
		fmt.Println("Acc: ", acceu)
		fmt.Println("Region: ", eureg)
		//for every region in regions
		cfg, err := config.LoadDefaultConfig(ctx,
			config.WithRegion(eureg),
			//for the specific account decide which profile to use
			config.WithSharedConfigProfile(euprofile),
		)

		if err != nil {
			log.Fatal("Could not load credentials to proceed.")
		}

		inspFindAgg(ctx, cfg, acceu, regions[1], profiles[1], nil, &allaccregfindingaggs)

	}

	fmt.Println("Findings for all account regions: ", len(allaccregfindingaggs))

	f := excelize.NewFile()
	writeInspectorFindingAggregatesToExcel(f, allaccregfindingaggs)
	saveFile(f)
}

func writeInspectorFindingAggregatesToExcel(f *excelize.File, allaccregfindingaggs []InspFindingAggAccReg) {
	r := "Inspector-Data-Aggregates"
	f.SetSheetName("Sheet1", r)
	rows := f.GetRows(r)
	rowcount := len(rows)

	f.SetCellValue(r, "A"+strconv.Itoa(rowcount+1), "Account")
	f.SetCellValue(r, "B"+strconv.Itoa(rowcount+1), "Account Name")
	f.SetCellValue(r, "C"+strconv.Itoa(rowcount+1), "Region")
	f.SetCellValue(r, "D"+strconv.Itoa(rowcount+1), "Coverage")
	f.SetCellValue(r, "E"+strconv.Itoa(rowcount+1), "Total Vulnerabilities")
	f.SetCellValue(r, "F"+strconv.Itoa(rowcount+1), "Critical")
	f.SetCellValue(r, "G"+strconv.Itoa(rowcount+1), "High")
	f.SetCellValue(r, "H"+strconv.Itoa(rowcount+1), "Medium")
	f.SetCellValue(r, "I"+strconv.Itoa(rowcount+1), "Total Resource Counts")
	f.SetCellValue(r, "J"+strconv.Itoa(rowcount+1), "Successful")
	f.SetCellValue(r, "K"+strconv.Itoa(rowcount+1), "Unmanaged EC2")
	f.SetCellValue(r, "L"+strconv.Itoa(rowcount+1), "Stopped EC2")
	f.SetCellValue(r, "M"+strconv.Itoa(rowcount+1), "Scan Eligibility Expired")
	f.SetCellValue(r, "N"+strconv.Itoa(rowcount+1), "Unsupported OS")
	f.SetCellValue(r, "O"+strconv.Itoa(rowcount+1), "Unsupported Runtime")
	f.SetCellValue(r, "P"+strconv.Itoa(rowcount+1), "Noinventory")

	for _, finding := range allaccregfindingaggs {
		rows := f.GetRows(r)
		rowcount := len(rows)
		f.SetCellValue(r, "A"+strconv.Itoa(rowcount+1), finding.Acc)
		f.SetCellValue(r, "B"+strconv.Itoa(rowcount+1), finding.Accname)
		f.SetCellValue(r, "C"+strconv.Itoa(rowcount+1), finding.Region)
		f.SetCellValue(r, "D"+strconv.Itoa(rowcount+1), finding.Coverage)
		f.SetCellValue(r, "E"+strconv.Itoa(rowcount+1), finding.TotalVuln)
		f.SetCellValue(r, "F"+strconv.Itoa(rowcount+1), finding.Critical)
		f.SetCellValue(r, "G"+strconv.Itoa(rowcount+1), finding.High)
		f.SetCellValue(r, "H"+strconv.Itoa(rowcount+1), finding.Med)
		f.SetCellValue(r, "I"+strconv.Itoa(rowcount+1), finding.TotalCounts)
		f.SetCellValue(r, "J"+strconv.Itoa(rowcount+1), finding.Successful)
		f.SetCellValue(r, "K"+strconv.Itoa(rowcount+1), finding.UnmanagedEC2)
		f.SetCellValue(r, "L"+strconv.Itoa(rowcount+1), finding.StoppedEC2)
		f.SetCellValue(r, "M"+strconv.Itoa(rowcount+1), finding.ScanEligExpired)
		f.SetCellValue(r, "N"+strconv.Itoa(rowcount+1), finding.UnsupportedOS)
		f.SetCellValue(r, "O"+strconv.Itoa(rowcount+1), finding.UnsupportedRuntime)
		f.SetCellValue(r, "P"+strconv.Itoa(rowcount+1), finding.Noinventory)
	}
}

func saveFile(f *excelize.File) {
	if ferr := f.SaveAs("InspectorFindingsAggregation" + "_" + time.Now().Format("Mon Jan _2 2006 15|04|05") + ".xlsx"); ferr != nil {
		fmt.Println(ferr)
	}
}

func inspFindAgg(ctx context.Context, cfg aws.Config, acc string, reg string, profile string, nt *string, inspaggdata *[]InspFindingAggAccReg) {
	inspclient := inspector2.NewFromConfig(cfg)

	//call the list-findings-aggregations api and store the data in a slice of struct
	lfai := inspector2.ListFindingAggregationsInput{
		AggregationType: "ACCOUNT",
		AccountIds: []types.StringFilter{
			types.StringFilter{
				Comparison: "EQUALS",
				Value:      aws.String(acc),
			},
		},
		NextToken: nt,
	}

	lfao, err := inspclient.ListFindingAggregations(ctx, &lfai)
	if err != nil {
		log.Printf("Error: %v", err)
	}

	if len(lfao.Responses) > 0 {
		for _, a := range lfao.Responses {
			switch v := a.(type) {
			case *types.AggregationResponseMemberAccountAggregation:
				aggresdata := v.Value // Value is types.AccountAggregationResponse
				var insp InspFindingAggAccReg
				insp.Acc = *aggresdata.AccountId
				insp.Accname, err = getAccountName(ctx, *aggresdata.AccountId, profile)
				if err != nil {
					log.Println("Error getting account name")
				}
				insp.Region = reg
				insp.TotalVuln = *aggresdata.SeverityCounts.All
				insp.Critical = *aggresdata.SeverityCounts.Critical
				insp.High = *aggresdata.SeverityCounts.High
				insp.Med = *aggresdata.SeverityCounts.Medium
				i, err := getCoveragebyAccNum(ctx, []string{reg}, profile, acc)
				if err != nil {
					log.Printf("ERROR: %v could not get coverage and scan status reason data for account %v in region %v", err, acc, reg)
				}

				for _, val := range i.CovDataByAccReg[acc] {
					insp.Coverage = val.CovPercent
					insp.TotalCounts = val.TotalCounts
					insp.Successful = val.Successful
					insp.UnmanagedEC2 = val.UnmanagedEC2
					insp.StoppedEC2 = val.StoppedEC2
					insp.ScanEligExpired = val.ScanEligExpired
					insp.UnsupportedOS = val.UnsupportedOS
					insp.UnsupportedRuntime = val.UnsupportedRuntime
					insp.Noinventory = val.Noinventory
				}

				*inspaggdata = append(*inspaggdata, insp)
			default:
				fmt.Println("Unknown response type for finding aggregation")

			}
		}
	}

	if lfao.NextToken != nil {
		lfai.NextToken = lfao.NextToken
		inspFindAgg(ctx, cfg, acc, reg, profile, lfai.NextToken, inspaggdata)
	}
}

func listAccounts(ctx context.Context, cfg aws.Config, nt *string, aa *[]string) {
	orgclient := organizations.NewFromConfig(cfg)
	lai := &organizations.ListAccountsInput{NextToken: nt}
	lao, err := orgclient.ListAccounts(ctx, lai)
	if err != nil {
		log.Fatal(err)
	}
	if len(lao.Accounts) > 0 {
		for _, a := range lao.Accounts {
			if a.Status == "ACTIVE" {
				*aa = append(*aa, *a.Id)
			}
		}
	}

	if lao.NextToken != nil {
		lai.NextToken = lao.NextToken
		listAccounts(ctx, cfg, lai.NextToken, aa)
	}
}

func getCoveragebyAccNum(ctx context.Context, regions []string, profile, accnum string) (*InspCovDataAcc, error) {

	var icda InspCovDataAcc
	icda.CovDataByAccReg = make(map[string]map[string]InspCovDataReg)

	for _, r := range regions {
		var icdr InspCovDataReg
		regdata := make(map[string]InspCovDataReg)
		//TODO: validate the account number
		//load default config
		cfg, err := config.LoadDefaultConfig(ctx,
			config.WithRegion(r),
			config.WithSharedConfigProfile(profile),
		)

		if err != nil {
			return nil, err
		}

		inspclient := inspector2.NewFromConfig(cfg)

		//Create the initial list coverage statistics input
		lcsi := inspector2.ListCoverageStatisticsInput{
			FilterCriteria: &types.CoverageFilterCriteria{
				AccountId: []types.CoverageStringFilter{
					types.CoverageStringFilter{
						Comparison: "EQUALS",
						Value:      aws.String(accnum),
					},
				},
			},
			GroupBy:   "SCAN_STATUS_REASON",
			NextToken: nil,
		}

		err = getCoverageDataByAccScanStatusReasonByRegion(ctx, inspclient, &lcsi, &icdr)
		if err != nil {
			return nil, err
		}

		icdr.CovPercent = icdr.Successful * 100 / icdr.TotalCounts
		regdata[r] = icdr
		icda.CovDataByAccReg[accnum] = regdata
		log.Println(icda.CovDataByAccReg[accnum][r])

	}

	return &icda, nil

}

func getCoverageDataByAccScanStatusReasonByRegion(ctx context.Context, inspclient *inspector2.Client, lcsi *inspector2.ListCoverageStatisticsInput, icdr *InspCovDataReg) error {
	lcso, err := inspclient.ListCoverageStatistics(ctx, lcsi)
	if err != nil {
		return err
	}

	if lcso != nil {
		icdr.TotalCounts += *lcso.TotalCounts
		icdr.CountsByGroup = append(icdr.CountsByGroup, lcso.CountsByGroup...)

		for _, cbg := range lcso.CountsByGroup {

			switch cbg.GroupKey {
			case "SUCCESSFUL":
				icdr.Successful += cbg.Count
			case "UNMANAGED_EC2_INSTANCE":
				icdr.UnmanagedEC2 += cbg.Count
			case "EC2_INSTANCE_STOPPED":
				icdr.StoppedEC2 += cbg.Count
			case "SCAN_ELIGIBILITY_EXPIRED":
				icdr.ScanEligExpired += cbg.Count
			case "UNSUPPORTED_OS":
				icdr.UnsupportedOS += cbg.Count
			case "UNSUPPORTED_RUNTIME":
				icdr.UnsupportedRuntime += cbg.Count
			case "NO_INVENTORY":
				icdr.Noinventory += cbg.Count
			}
		}

		if lcso.NextToken != nil {
			lcsi.NextToken = lcso.NextToken
			getCoverageDataByAccScanStatusReasonByRegion(ctx, inspclient, lcsi, icdr)
		}
	}

	return nil
}

func getAccountName(ctx context.Context, accnum, profile string) (string, error) {
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithSharedConfigProfile(profile),
	)

	if err != nil {
		return "", err
	}

	orgclient := organizations.NewFromConfig(cfg)

	dai := organizations.DescribeAccountInput{
		AccountId: aws.String(accnum),
	}

	dao, err := orgclient.DescribeAccount(ctx, &dai)
	if err != nil {
		return "", nil
	}

	return *dao.Account.Name, nil

}
