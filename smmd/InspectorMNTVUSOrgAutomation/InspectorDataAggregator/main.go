package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials/stscreds"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	ddbtypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/inspector2"
	"github.com/aws/aws-sdk-go-v2/service/inspector2/types"
	"github.com/aws/aws-sdk-go-v2/service/organizations"
	"github.com/aws/aws-sdk-go-v2/service/sts"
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

type InspAggDDBItem struct {
	PK                    string `dynamodbav:"PK"`
	SK                    string `dynamodbav:"SK"`
	Accname               string `dynamodbav:"accname"`
	TotalVuln             int64  `dynamodbav:"totalvuln"`
	TotalVulnMonthlyTrend int64  `dynamodbav:"totalvulnmonthlytrend"`
	Critical              int64  `dynamodbav:"critical"`
	High                  int64  `dynamodbav:"high"`
	Med                   int64  `dynamodbav:"medium"`
	Coverage              int64  `dynamodbav:"coverage"`
	CoverageMonthlyTrend  int64  `dynamodbav:"coveragemonthlytrend"`
	TotalCounts           int64  `dynamodbav:"totalcounts"`
	Successful            int64  `dynamodbav:"successful"`
	UnmanagedEC2          int64  `dynamodbav:"unmanagedec2"`
	StoppedEC2            int64  `dynamodbav:"stoppedec2"`
	ScanEligExpired       int64  `dynamodbav:"scaneligexpired"`
	UnsupportedOS         int64  `dynamodbav:"unsupportedos"`
	UnsupportedRuntime    int64  `dynamodbav:"unsupportedruntime"`
	Noinventory           int64  `dynamodbav:"noinventory"`
	Ttl                   int64  `dynamodbav:"TTL"`
}

func main() {
	t := time.Now()
	ctx := context.TODO()
	log.Println("Inspector Data Aggregator Task")

	var activeusaccounts []string
	var activeeuaccounts []string

	roles := []string{
		"arn:aws:iam::597570362051:role/g-secops-api",
		"arn:aws:iam::770287052800:role/g-secops-api",
	}

	//us regions of interest
	usregions := []string{
		"us-west-2",
		"eu-west-1",
		"ca-central-1",
	}

	//eu regions of interest
	euregions := []string{
		"eu-west-1",
	}

	for _, r := range roles {
		cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("us-west-2"))
		if err != nil {
			log.Fatalf("ERROR: %v", err)
		}

		//Assume org metrics role either mntv us or mntv eu
		stsSvc := sts.NewFromConfig(cfg)
		creds := stscreds.NewAssumeRoleProvider(stsSvc, r)
		cfg.Credentials = aws.NewCredentialsCache(creds)

		if r == "arn:aws:iam::597570362051:role/g-secops-api" {
			listAccounts(ctx, cfg, nil, &activeusaccounts)
		} else {
			listAccounts(ctx, cfg, nil, &activeeuaccounts)
		}
	}

	log.Printf("There are %v AWS accounts to assess and aggregate findings in US.\n", len(activeusaccounts))
	log.Printf("There are %v AWS accounts to assess and aggregate findings in US.\n", len(activeeuaccounts))

	var allaccregfindingaggs []InspFindingAggAccReg

	//for every account in US
	for _, accus := range activeusaccounts {
		//for every region in regions
		for _, reg := range usregions {
			log.Println("Acc: ", accus)
			log.Println("Region: ", reg)
			cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(reg))

			if err != nil {
				log.Fatalf("ERROR: Could not load credentials to proceed. %v\n", err)
			}

			//Assume org metrics role either mntv us or mntv eu
			stsSvc := sts.NewFromConfig(cfg)
			creds := stscreds.NewAssumeRoleProvider(stsSvc, roles[0])
			cfg.Credentials = aws.NewCredentialsCache(creds)

			inspFindAgg(ctx, cfg, accus, reg, nil, &allaccregfindingaggs)

		}
	}

	//for every account in EU
	for _, acceu := range activeeuaccounts {
		//for every region in regions
		for _, reg := range euregions {
			log.Println("Acc: ", acceu)
			log.Println("Region: ", reg)
			cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(reg))

			if err != nil {
				log.Fatalf("ERROR: Could not load credentials to proceed. %v\n", err)
			}

			//Assume org metrics role either mntv us or mntv eu
			stsSvc := sts.NewFromConfig(cfg)
			creds := stscreds.NewAssumeRoleProvider(stsSvc, roles[1])
			cfg.Credentials = aws.NewCredentialsCache(creds)

			inspFindAgg(ctx, cfg, acceu, reg, nil, &allaccregfindingaggs)

		}
	}

	log.Printf("Total number of rows: %v\n", len(allaccregfindingaggs))

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	dynamosvc := dynamodb.NewFromConfig(cfg)

	for _, info := range allaccregfindingaggs {
		log.Printf("%+v\n", info)
		sk := info.Acc + "-" + info.Region
		cmt, tvmt := calcmtrend(dynamosvc, ctx, time.Now().AddDate(0, 0, -30).Format("2006-01-02"), sk, info.Coverage, info.TotalVuln)

		item := InspAggDDBItem{
			PK:                    time.Now().Format("2006-01-02"),
			SK:                    sk,
			Accname:               info.Accname,
			TotalVuln:             info.TotalVuln,
			TotalVulnMonthlyTrend: tvmt, //calculated monthly trend for total vulnerabilities -ve value is good
			Critical:              info.Critical,
			High:                  info.High,
			Med:                   info.Med,
			Coverage:              info.Coverage,
			CoverageMonthlyTrend:  cmt, //calculated monthly trend for total vulnerabilities +ve value is good
			TotalCounts:           info.TotalCounts,
			Successful:            info.Successful,
			UnmanagedEC2:          info.UnmanagedEC2,
			StoppedEC2:            info.StoppedEC2,
			ScanEligExpired:       info.ScanEligExpired,
			UnsupportedOS:         info.UnsupportedOS,
			UnsupportedRuntime:    info.UnsupportedRuntime,
			Noinventory:           info.Noinventory,
			Ttl:                   time.Now().AddDate(1, 0, 0).Unix(),
		}

		i, err := attributevalue.MarshalMap(item)
		if err != nil {
			log.Fatalf("ERROR: %v", err)
		}

		input := &dynamodb.PutItemInput{
			Item:      i,
			TableName: aws.String("inspectordataaggregator"),
		}

		_, err = dynamosvc.PutItem(ctx, input)
		if err != nil {
			log.Fatalf("ERROR: %v", err)
		}

	}

	log.Printf("Execution time: %v\n", time.Since(t))

}

func calcmtrend(dynamosvc *dynamodb.Client, ctx context.Context, dtmonthback string, sk string, currcovvalue, currtotalvulnvalue int64) (int64, int64) {
	var cmtval, tvmtval int64
	log.Printf("Calculate monthly trend for Coverage, current value for %v: %v", sk, currcovvalue)
	log.Printf("Calculate monthly trend for TotalVulns, current value for %v: %v", sk, currtotalvulnvalue)
	log.Printf("Current Date %v and date calculated a month back %v", time.Now().Format("2006-01-02"), dtmonthback)

	//GetItem
	gii := dynamodb.GetItemInput{
		Key: map[string]ddbtypes.AttributeValue{
			"PK": &ddbtypes.AttributeValueMemberS{Value: dtmonthback},
			"SK": &ddbtypes.AttributeValueMemberS{Value: sk},
		},
		TableName: aws.String("inspectordataaggregator"),
	}

	gio, err := dynamosvc.GetItem(ctx, &gii)
	if err != nil {
		log.Printf("ERROR: %v\n", err)
		return 0, 0
	}

	if gio.Item == nil {
		log.Printf("No record of Coverage for %v on %v\n", sk, dtmonthback)
		return 0, 0
	}

	i := struct {
		PK        string `dynamodbav:"PK"`
		SK        string `dynamodbav:"SK"`
		TotalVuln int64  `dynamodbav:"totalvuln"`
		Coverage  int64  `dynamodbav:"coverage"`
	}{}

	err = attributevalue.UnmarshalMap(gio.Item, &i)
	if err != nil {
		return 0, 0
	}

	oldtotalvuln := i.TotalVuln
	oldcoverage := i.Coverage

	log.Printf("Data for Coverage for %v on %v was %v\n", sk, dtmonthback, oldcoverage)
	log.Printf("Data for Total Vulns for %v on %v was %v\n", sk, dtmonthback, oldtotalvuln)

	if oldtotalvuln != 0 {
		tvmtval = (currtotalvulnvalue - oldtotalvuln) * 100 / oldtotalvuln
	} else {
		tvmtval = 0
	}

	if oldcoverage != 0 {
		cmtval = (currcovvalue - oldcoverage) * 100 / oldcoverage
	} else {
		cmtval = 0
	}

	return cmtval, tvmtval

}

func inspFindAgg(ctx context.Context, cfg aws.Config, acc string, reg string, nt *string, inspaggdata *[]InspFindingAggAccReg) {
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
		log.Printf("ERROR: %v", err)
	}

	if len(lfao.Responses) > 0 {
		for _, a := range lfao.Responses {
			switch v := a.(type) {
			case *types.AggregationResponseMemberAccountAggregation:
				aggresdata := v.Value // Value is types.AccountAggregationResponse
				var insp InspFindingAggAccReg
				insp.Acc = *aggresdata.AccountId
				insp.Accname, err = getAccountName(ctx, cfg, *aggresdata.AccountId)
				if err != nil {
					log.Println("ERROR: Getting account name")
				}
				insp.Region = reg
				insp.TotalVuln = *aggresdata.SeverityCounts.All
				insp.Critical = *aggresdata.SeverityCounts.Critical
				insp.High = *aggresdata.SeverityCounts.High
				insp.Med = *aggresdata.SeverityCounts.Medium
				i, err := getCoveragebyAccNum(ctx, cfg, acc, reg)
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
	} else {
		log.Printf("There were no findings for AWS account %v in region %v", acc, reg)
	}

	if lfao.NextToken != nil {
		lfai.NextToken = lfao.NextToken
		inspFindAgg(ctx, cfg, acc, reg, lfai.NextToken, inspaggdata)
	}
}

func getCoveragebyAccNum(ctx context.Context, cfg aws.Config, acc, reg string) (*InspCovDataAcc, error) {

	var icda InspCovDataAcc
	icda.CovDataByAccReg = make(map[string]map[string]InspCovDataReg)

	var icdr InspCovDataReg
	regdata := make(map[string]InspCovDataReg)

	inspclient := inspector2.NewFromConfig(cfg)

	//Create the initial list coverage statistics input
	lcsi := inspector2.ListCoverageStatisticsInput{
		FilterCriteria: &types.CoverageFilterCriteria{
			AccountId: []types.CoverageStringFilter{
				types.CoverageStringFilter{
					Comparison: "EQUALS",
					Value:      aws.String(acc),
				},
			},
		},
		GroupBy:   "SCAN_STATUS_REASON",
		NextToken: nil,
	}

	err := getCoverageDataByAccScanStatusReasonByRegion(ctx, inspclient, &lcsi, &icdr)
	if err != nil {
		return nil, err
	}

	icdr.CovPercent = icdr.Successful * 100 / icdr.TotalCounts
	regdata[reg] = icdr
	icda.CovDataByAccReg[acc] = regdata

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

func listAccounts(ctx context.Context, cfg aws.Config, nt *string, aa *[]string) {

	orgclient := organizations.NewFromConfig(cfg)
	lai := &organizations.ListAccountsInput{NextToken: nt}
	lao, err := orgclient.ListAccounts(ctx, lai)
	if err != nil {
		log.Fatalf("ERROR: %v\n", err)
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

func getAccountName(ctx context.Context, cfg aws.Config, accnum string) (string, error) {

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
