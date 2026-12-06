package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	sestypes "github.com/aws/aws-sdk-go-v2/service/ses/types"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	hermes "github.com/matcornic/hermes/v2"
)

type InspAggData struct {
	PK                    string `json:"PK"`
	SK                    string `json:"SK"`
	Accname               string `json:"accname"`
	TotalVuln             int64  `json:"totalvuln"`
	TotalVulnMonthlyTrend int64  `json:"totalvulnmonthlytrend"`
	Critical              int64  `json:"critical"`
	High                  int64  `json:"high"`
	Med                   int64  `json:"medium"`
	Coverage              int64  `json:"coverage"`
	CoverageMonthlyTrend  int64  `json:"coveragemonthlytrend"`
	TotalCounts           int64  `json:"totalcounts"`
	Successful            int64  `json:"successful"`
	UnmanagedEC2          int64  `json:"unmanagedec2"`
	StoppedEC2            int64  `json:"stoppedec2"`
	ScanEligExpired       int64  `json:"scaneligexpired"`
	UnsupportedOS         int64  `json:"unsupportedos"`
	UnsupportedRuntime    int64  `json:"unsupportedruntime"`
	Noinventory           int64  `json:"noinventory"`
	Ttl                   int64  `json:"TTL"`
}

func main() {

	log.Println("I am a monthly vuln awareness mailer for account owners")

	accounts := make(map[string][]string)
	//accounts["429809261411"] = []string{"briann@surveymonkey.com", "abanerjee@surveymonkey.com", "xchen@surveymonkey.com", "craikp@surveymonkey.com"}
	accounts["226349544664"] = []string{"abanerjee@surveymonkey.com", "xchen@surveymonkey.com"} //true
	//accounts["027213543997"] = []string{"abanerjee@surveymonkey.com", "xchen@surveymonkey.com", "craikp@surveymonkey.com", "briann@surveymonkey.com"}
	//accounts["657361762326"] = []string{"abanerjee@surveymonkey.com", "xchen@surveymonkey.com", "craikp@surveymonkey.com", "briann@surveymonkey.com"}
	accounts["952640041478"] = []string{"abanerjee@surveymonkey.com", "xchen@surveymonkey.com", "jkovac@surveymonkey.com"}
	accounts["192624006956"] = []string{"abanerjee@surveymonkey.com", "xchen@surveymonkey.com"}
	accounts["240515070661"] = []string{"abanerjee@surveymonkey.com", "xchen@surveymonkey.com"}
	accounts["461454529543"] = []string{"abanerjee@surveymonkey.com", "xchen@surveymonkey.com"}
	accounts["991569372446"] = []string{"abanerjee@surveymonkey.com", "xchen@surveymonkey.com"} //true
	accounts["644152709166"] = []string{"abanerjee@surveymonkey.com", "xchen@surveymonkey.com"}
	accounts["962324499987"] = []string{"abanerjee@surveymonkey.com", "xchen@surveymonkey.com"}
	accounts["410822185673"] = []string{"abanerjee@surveymonkey.com", "xchen@surveymonkey.com", "bdziekan@surveymonkey.com"}
	accounts["729264933105"] = []string{"abanerjee@surveymonkey.com", "xchen@surveymonkey.com", "bdziekan@surveymonkey.com"}
	//add pci nextgen prod
	accounts["273354643469"] = []string{"abanerjee@surveymonkey.com", "xchen@surveymonkey.com"} //mntv-us-cde-prod-01
	accounts["396913698580"] = []string{"abanerjee@surveymonkey.com", "xchen@surveymonkey.com"} //mntv-eu-cde-prod-01
	//add wufoo prod
	accounts["893142797386"] = []string{"abanerjee@surveymonkey.com", "xchen@surveymonkey.com", "jkovac@surveymonkey.com"} //mntv-us-wufoo-01

	ctx := context.Background()
	region := "us-west-2"

	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(region),
	)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	stsclient := sts.NewFromConfig(cfg)
	stsgcio, err := stsclient.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	log.Printf("Caller Identity Arn: %s", *stsgcio.Arn)

	now, err := getPKDateISO8601()
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}
	log.Println("PK: ", now)

	ddbclient := dynamodb.NewFromConfig(cfg)
	sesclient := ses.NewFromConfig(cfg)
	TABLE := "inspectordataaggregator"

	for k, v := range accounts {
		ddbqi := dynamodb.QueryInput{
			TableName:              aws.String(TABLE),
			KeyConditionExpression: aws.String("PK = :pkval AND begins_with(SK, :skval)"),
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":pkval": &types.AttributeValueMemberS{Value: now},
				":skval": &types.AttributeValueMemberS{Value: k},
			},
		}

		ddbqo, err := ddbclient.Query(ctx, &ddbqi)
		if err != nil {
			log.Fatalf("ERROR: %v", err)
			//We can't send vuln mail if this query does not succeed
		}

		log.Println("Query Results: ", ddbqo.Count)

		var vmd []InspAggData

		if ddbqo.Count > 0 {

			for _, item := range ddbqo.Items {
				var data InspAggData
				err := attributevalue.UnmarshalMap(item, &data)
				if err != nil {
					log.Fatalf("ERROR: %v", err)
					//We can't send vuln mail if we cannot unmarshal the data
				}

				vmd = append(vmd, data)
			}

			body, err := constructEmailBodyHTML(vmd)
			if err != nil {
				log.Fatalf("ERROR: %v", err)
				//Issue constructing body of email
			}

			err = sendNotification(body, ctx, sesclient, v)
			if err != nil {
				log.Fatalf("ERROR: %v", err)
				//Issue sending email
			}
		}
	}
}

func sendNotification(b string, ctx context.Context, c *ses.Client, v []string) error {
	sii := ses.SendEmailInput{
		Destination: &sestypes.Destination{
			ToAddresses: v,
		},
		Message: &sestypes.Message{
			Body: &sestypes.Body{
				Html: &sestypes.Content{
					Charset: aws.String("UTF-8"),
					Data:    aws.String(b),
				},
			},
			Subject: &sestypes.Content{
				Charset: aws.String("UTF-8"),
				Data:    aws.String("Vulnerability Management Monthly Update"),
			},
		},
		Source: aws.String("awssecurity@surveymonkey.com"),
	}

	result, err := c.SendEmail(ctx, &sii)
	if err != nil {
		return err
	}
	log.Println("Message ID: ", *result.MessageId)

	return nil
}

func getPKDateISO8601() (string, error) {
	location, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		return "", err
	}

	return time.Now().In(location).Format("2006-01-02"), nil
}

func getValueArrow(t int64) string {
	if t < 0 {
		return fmt.Sprint(t) + "%" + " \u2193"
	} else if t > 0 {
		return fmt.Sprint(t) + "%" + " \u2191"
	} else {
		return fmt.Sprint(t) + "%" + " \u2192"
	}
}

func constructEmailBodyHTML(vmd []InspAggData) (string, error) {
	var t hermes.Table
	var data [][]hermes.Entry
	for _, i := range vmd {
		entry := []hermes.Entry{
			{Key: "Account-Region", Value: i.SK},
			//{Key: "Account Name", Value: i.Accname},
			{Key: "Coverage", Value: fmt.Sprint(i.Coverage)},
			{Key: "Coverage Monthly Trend", Value: getValueArrow(i.CoverageMonthlyTrend)},
			{Key: "Total Vulnerabilities", Value: fmt.Sprint(i.TotalVuln)},
			{Key: "Vulnerabilities Monthly Trend", Value: getValueArrow(i.TotalVulnMonthlyTrend)},
			{Key: "Critical Vulnerabilities", Value: fmt.Sprint(i.Critical)},
			{Key: "Unmanaged EC2", Value: fmt.Sprint(i.UnmanagedEC2)},
			{Key: "Unsupported OS", Value: fmt.Sprint(i.UnsupportedOS)},
		}

		data = append(data, entry)
	}

	t.Data = data

	h := hermes.Hermes{
		Product: hermes.Product{
			Name:      "Trust & Security @ SurveyMonkey",
			Link:      "https://www.surveymonkey.com",
			Logo:      "https://webassets.secops.momentive.ai/svmk.png",
			Copyright: "Copyright © 2025 SurveyMonkey Inc.",
		},
	}

	email := hermes.Email{
		Body: hermes.Body{
			Title:     "Vulnerability data for " + vmd[0].Accname + " account",
			Signature: "Sincerely",
			// Dictionary: []hermes.Entry{
			// 	{Key: "Account-Region", Value: vmd[0].SK},
			// 	{Key: "Account Name", Value: vmd[0].Accname},
			// 	{Key: "Coverage", Value: fmt.Sprint(vmd[0].Coverage)},
			// 	{Key: "Coverage Monthly Trend", Value: fmt.Sprint(vmd[0].CoverageMonthlyTrend)},
			// 	{Key: "Total Vulnerabilities", Value: fmt.Sprint(vmd[0].TotalVuln)},
			// 	{Key: "Total Vulnerabilities Monthly Trend", Value: fmt.Sprint(vmd[0].TotalVulnMonthlyTrend)},
			// 	{Key: "Critical Vulnerabilities", Value: fmt.Sprint(vmd[0].Critical)},
			// 	{Key: "Unmanaged EC2", Value: fmt.Sprint(vmd[0].UnmanagedEC2)},
			// 	{Key: "Unsupported OS", Value: fmt.Sprint(vmd[0].UnsupportedOS)},
			// },
			Table: t,
			Outros: []string{
				"Need help, contact us at awssecurity@surveymonkey.com.\nYou can also find details of vulnerability management data for your account and resources through Inspector console.",
			},
		},
	}

	// Generate an HTML email with the provided contents (for modern clients)
	emailBody, err := h.GenerateHTML(email)
	if err != nil {
		return "", err
	}

	return emailBody, nil

}
