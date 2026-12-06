package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"text/template"
	"time"

	"github.com/360EntSecGroup-Skylar/excelize"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/securityhub"
	"github.com/aws/aws-sdk-go-v2/service/securityhub/types"
)

// InspectorFinding simplified data struct to store one finding from Inspector
type InspectorFinding struct {
	FindingID       string
	AWSAccount      string
	CreatedAt       string
	UpdatedAt       string
	FirstObservedAt string
	LastObservedAt  string
	Title           string
	Description     string
	RemediationRec  string
	Resources       []types.Resource
	Vulnerabilities []types.Vulnerability
	Severity        types.SeverityLabel
	Age             int
}

var jiraIssueKey string
var ju, jp string

// JiraSecret for JIRA credentials stored in secret manager
type JiraSecret struct {
	Jirausername string `json:"jirausername"`
	Jirapassword string `json:"jirapassword"`
}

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

func main() {
	inspecFindings := []InspectorFinding{}
	region := "us-west-2"
	profile := "mntv-us-audit-admin"
	acc := "429809261411"
	sev := "CRITICAL"
	ageThreshold := 30 //30 days
	createJira := true
	//var cveid string
	//days := int32(1)
	//fmt.Println("Using Go SDK v2...")
	// fmt.Println("Enter a CVE ID: ")
	// fmt.Scanf("%s", &cveid)
	// fmt.Println("CVE ID entered: ", cveid)

	ctx := context.TODO()
	fmt.Printf("Create a Security Hub Session using Profile %v in Region %v \n", profile, region)
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(region),
		config.WithSharedConfigProfile(profile),
	)
	if err != nil {
		log.Fatalf("ERROR: %s", err)
	}

	svc := securityhub.NewFromConfig(cfg)
	getfindingsinput := &securityhub.GetFindingsInput{
		Filters: &types.AwsSecurityFindingFilters{
			AwsAccountId: []types.StringFilter{
				types.StringFilter{
					Comparison: "EQUALS",
					Value:      aws.String(acc)},
			},
			ProductName: []types.StringFilter{
				types.StringFilter{
					Comparison: "EQUALS",
					Value:      aws.String("Inspector")},
			},
			SeverityLabel: []types.StringFilter{
				types.StringFilter{
					Comparison: "EQUALS",
					Value:      aws.String(sev),
				},
			},
			// CreatedAt: []types.DateFilter{
			// 	types.DateFilter{
			// 		DateRange: &types.DateRange{
			// 			Unit:  "DAYS",
			// 			Value: days,
			// 		},
			// 	},
			// },
			WorkflowStatus: []types.StringFilter{
				types.StringFilter{
					Comparison: "EQUALS",
					Value:      aws.String("NEW"),
				},
			},
			RecordState: []types.StringFilter{
				types.StringFilter{
					Comparison: "NOT_EQUALS",
					Value:      aws.String("ARCHIVED"),
				},
			},
			// Title: []types.StringFilter{
			// 	types.StringFilter{
			// 		Comparison: "PREFIX",
			// 		Value:      aws.String(cveid),
			// 	},
			// },
		},
		//	MaxResults: 100,
	}

	getsechubinspectorfindings(ctx, svc, &inspecFindings, getfindingsinput, ageThreshold)
	fmt.Printf("Back in main... Number of total findings %v \n", len(inspecFindings))

	if len(inspecFindings) > 0 {
		fmt.Println("Writing findings to Excel...")
		f := excelize.NewFile()
		writeInspectorFindingsToExcel(f, region, &inspecFindings)
		saveFile(f, region, profile)
	} else {
		fmt.Println("Nothing to write")
	}

	m := aggVulnByResourceTag("roles", inspecFindings)

	for k, v := range m {
		fmt.Printf(k+":"+"There are %v vulnerabilities found for resources with this roles tag\n", len(v))
	}

	if createJira && len(m) > 0 {
		//call a func with the map m to create a jira ticket with vulnerabilites found with the specific criteria.
		ct := time.Now()
		summary := ct.Format("Jan 2006") + " [ Inspector - Vulnerabilities detected in AWS Account ] " + acc + " exceeded age threshold " + strconv.Itoa(ageThreshold) + " days"
		jk, jiraerr := logJiraforThreat(m, "SECHUB", summary, "2-Major")
		if jiraerr != nil {
			log.Fatalf("ERROR: %v", jiraerr)
		}

		jiraurl := "https://surveymonkey.atlassian.net/browse/" + jk
		log.Println(jiraurl)
	}

}

func saveFile(f *excelize.File, r string, p string) {
	if ferr := f.SaveAs("InspectorFindings" + "_" + r + "_" + p + "_" + time.Now().Format("Mon Jan _2 2006 15|04|05") + ".xlsx"); ferr != nil {
		fmt.Println(ferr)
	}
}

func writeInspectorFindingsToExcel(f *excelize.File, r string, i *[]InspectorFinding) {
	f.SetSheetName("Sheet1", r)
	rows := f.GetRows(r)
	rowcount := len(rows)
	f.SetCellValue(r, "A"+strconv.Itoa(rowcount+1), "FindingID")
	f.SetCellValue(r, "B"+strconv.Itoa(rowcount+1), "AWSAccount")
	f.SetCellValue(r, "C"+strconv.Itoa(rowcount+1), "CreatedAt")
	f.SetCellValue(r, "D"+strconv.Itoa(rowcount+1), "UpdatedAt")
	f.SetCellValue(r, "E"+strconv.Itoa(rowcount+1), "FirstObservedAt")
	f.SetCellValue(r, "F"+strconv.Itoa(rowcount+1), "LastObservedAt")
	f.SetCellValue(r, "G"+strconv.Itoa(rowcount+1), "Title")
	f.SetCellValue(r, "H"+strconv.Itoa(rowcount+1), "Description")
	f.SetCellValue(r, "I"+strconv.Itoa(rowcount+1), "Remediation Recommendation")
	f.SetCellValue(r, "J"+strconv.Itoa(rowcount+1), "Vulnerability Details")
	f.SetCellValue(r, "K"+strconv.Itoa(rowcount+1), "Severity")
	f.SetCellValue(r, "L"+strconv.Itoa(rowcount+1), "Resources")
	f.SetCellValue(r, "M"+strconv.Itoa(rowcount+1), "Age")

	for _, finding := range *i {
		rows := f.GetRows(r)
		rowcount := len(rows)
		fmt.Printf("Writing row %v in excel\n", rowcount)
		f.SetCellValue(r, "A"+strconv.Itoa(rowcount+1), finding.FindingID)
		f.SetCellValue(r, "B"+strconv.Itoa(rowcount+1), finding.AWSAccount)
		f.SetCellValue(r, "C"+strconv.Itoa(rowcount+1), finding.CreatedAt)
		f.SetCellValue(r, "D"+strconv.Itoa(rowcount+1), finding.UpdatedAt)
		f.SetCellValue(r, "E"+strconv.Itoa(rowcount+1), finding.FirstObservedAt)
		f.SetCellValue(r, "F"+strconv.Itoa(rowcount+1), finding.LastObservedAt)

		f.SetCellValue(r, "G"+strconv.Itoa(rowcount+1), finding.Title)
		f.SetCellValue(r, "H"+strconv.Itoa(rowcount+1), finding.Description)
		f.SetCellValue(r, "I"+strconv.Itoa(rowcount+1), finding.RemediationRec)

		if len(finding.Vulnerabilities) > 0 {
			var vulndetails string
			for _, vuln := range finding.Vulnerabilities {
				vid := *vuln.Id
				exa := vuln.ExploitAvailable
				fixa := vuln.FixAvailable
				vendorname := *vuln.Vendor.Name
				url := *vuln.Vendor.Url
				var vulnpackagedetails string
				for _, vp := range vuln.VulnerablePackages {
					vpname := *vp.Name
					vppkgmgr := *vp.PackageManager
					//vprelease := *vp.Release
					vpfixedinversion := *vp.FixedInVersion
					rem := *vp.Remediation
					vulnpackagedetails += "Package Name: " + vpname + "\n" + "Package Manager: " + vppkgmgr + "\n" + /*"Release: " + vprelease + "\n" +*/ "Fixed In Version: " + vpfixedinversion + "\n" + "Remediation: " + rem + "\n"
				}
				vulndetails += "Vuln ID: " + vid + "\n" + "Exploit Available: " + string(exa) + "\n" + "Fix Available: " + string(fixa) + "\n" + "Vendor Name: " + vendorname + "\n" + "URL: " + url + "\n" + vulnpackagedetails + "\n"
			}
			f.SetCellValue(r, "J"+strconv.Itoa(rowcount+1), vulndetails)
		}

		f.SetCellValue(r, "K"+strconv.Itoa(rowcount+1), finding.Severity)

		var hval string
		for _, res := range finding.Resources {
			var tags string
			rid := *res.Id
			rtype := *res.Type
			rereg := *res.Region
			for k, v := range res.Tags {
				tags += k + ":" + v + "\n"
			}
			hval += "Resource Id: " + rid + "\n" + "Resource Type: " + rtype + "\n" + "Resource Region: " + rereg + "\n" + tags + "\n"
		}
		f.SetCellValue(r, "L"+strconv.Itoa(rowcount+1), hval)
		f.SetCellValue(r, "M"+strconv.Itoa(rowcount+1), finding.Age)
	}
}

func getsechubinspectorfindings(ctx context.Context, svc *securityhub.Client, inspecFindings *[]InspectorFinding, gfi *securityhub.GetFindingsInput, ageThreshold int) {
	// Build the request with its input parameters
	resp, err := svc.GetFindings(ctx, gfi)

	if err != nil {
		log.Fatalf("failed to list findings, %v", err)
	}

	if len(resp.Findings) > 0 {
		for _, f := range resp.Findings {
			newf := InspectorFinding{}
			newf.FirstObservedAt = *f.FirstObservedAt
			newf.Age = calcVulnAge(newf.FirstObservedAt /*, newf.LastObservedAt*/)
			if newf.Age > ageThreshold {
				newf.FindingID = *f.Id
				newf.AWSAccount = *f.AwsAccountId
				newf.CreatedAt = *f.CreatedAt
				newf.UpdatedAt = *f.UpdatedAt
				newf.LastObservedAt = *f.LastObservedAt
				newf.Title = *f.Title
				newf.Description = *f.Description
				newf.RemediationRec = *f.Remediation.Recommendation.Text
				newf.Severity = f.Severity.Label
				newf.Resources = append(newf.Resources, f.Resources...)
				newf.Vulnerabilities = append(newf.Vulnerabilities, f.Vulnerabilities...)
				*inspecFindings = append(*inspecFindings, newf)
			} else {
				continue
			}

		}

		if resp.NextToken != nil {
			fmt.Println("NextToken is not nil, recursion...")
			fmt.Println(len(*inspecFindings))
			gfi.NextToken = resp.NextToken
			getsechubinspectorfindings(ctx, svc, inspecFindings, gfi, ageThreshold)
		}
	}

}

func calcVulnAge(foa /*, loa*/ string) int {
	foadt, err1 := time.Parse(time.RFC3339, foa)
	//loadt, err2 := time.Parse(time.RFC3339, loa) //loa date out of sechub and inspector gives 1 day less in age than what is shown in inspector console
	curdttm := time.Now().Format(time.RFC3339)
	curdt, err2 := time.Parse(time.RFC3339, curdttm)

	if err1 != nil || err2 != nil {
		log.Printf("Cannot calculate age due to error %v or %v", err1, err2)
		return -1
	}

	ageindays := int(math.Round((curdt.Sub(foadt).Hours() / 24)))

	return ageindays

}

// This function receives groupByTagKey of type string from the caller and the original findings of type slice of InspectorFinding.
// The groupByTagKey is expected to be a string like "Name" or "roles" that are present as tag key in the resources with vulnerabilities.
// There are situations when the resource is a lambda and does not have roles or other tags, in those cases the the group by tag key will be cloudeng for now.
func aggVulnByResourceTag(groupByTagKey string, findings []InspectorFinding) map[string][]InspectorFinding {
	vulnsGroupedByResTag := make(map[string][]InspectorFinding)
	for _, f := range findings {
		for _, r := range f.Resources {
			//check if there are any tags associated to the resource
			if r.Tags == nil || len(r.Tags[groupByTagKey]) == 0 {
				//there are tags for the resource but not the desired tag "roles" for eg
				if _, ok := vulnsGroupedByResTag["cloudeng"]; ok {
					vulnsGroupedByResTag["cloudeng"] = append(vulnsGroupedByResTag["cloudeng"], f)
				} else {
					vulnsGroupedByResTag["cloudeng"] = []InspectorFinding{f}
				}
			} else {
				//check if the key exist in the map, if it does add it to the slice value for that key, if it doesnt create a new slice add the value to the slice and assign the value to the key
				//if for eg: the tagkey roles that we are looking for exist
				if v, ok := r.Tags[groupByTagKey]; ok {
					if _, ok := vulnsGroupedByResTag[v]; ok {
						vulnsGroupedByResTag[v] = append(vulnsGroupedByResTag[v], f)
					} else {
						vulnsGroupedByResTag[v] = []InspectorFinding{f}
					}
				}
			}
		}
	}
	return vulnsGroupedByResTag
}

// Write functions to create a Jira ticket in the SECHUB Jira with the Vulnrability data in the map vulnsGroupedByResTag
func logJiraforThreat(m map[string][]InspectorFinding, q string, s string, p string) (jiraissuekey string, e error) {
	log.Println("Logging Jira for Inspector Vulnerabilities detected on PCI instances")
	var data interface{}

	d, err := resultStringBuilder(m)
	if err != nil {
		return "", err
	}

	switch q {
	// case "AWS":
	// 	data = AWSPayload{
	// 		AWSFields{
	// 			Project:     Project{Key: q},
	// 			Summary:     "[Security Hub] " + t,
	// 			Description: d,
	// 			Issuetype:   Issuetype{Name: "Task"},
	// 			Priority:    Priority{Name: p},
	// 			RequestingOrg: RequestingOrg{
	// 				ID:    "25715",
	// 				Value: "Other",
	// 			},
	// 			PlannedvsUnplanned: PlannedvsUnplanned{
	// 				ID:    "25717",
	// 				Value: "Unplanned",
	// 			},
	// 		},
	// 	}
	default:
		data = Payload{
			Fields{
				Project:     Project{Key: q},
				Summary:     s, //"[Inspector Vulnerabilities detected on PCI instances] ",
				Description: d,
				Issuetype:   Issuetype{Name: "Task"},
				Priority:    Priority{Name: p},
			},
		}
	}

	payloadBytes, err := json.Marshal(data)
	if err != nil {
		log.Printf("ERROR: %v\n", err)
		return "", err
	}
	body := bytes.NewReader(payloadBytes)
	//log.Print(data) //Payload
	req, err := http.NewRequest("POST", "https://surveymonkey.atlassian.net/rest/api/2/issue/", body)
	if err != nil {
		log.Printf("ERROR: %v\n", err)
		log.Println("Jira issue could not be created")
		return "", err
	}

	//Calling Secrets Manager
	s, gsecerr := getSecret()
	if gsecerr != nil {
		log.Printf("ERROR: Jira Secret Issue %v", gsecerr)
		return "", gsecerr
	}

	var j JiraSecret
	err1 := json.Unmarshal([]byte(s), &j)
	if err1 != nil {
		log.Printf("ERROR: %v\n", err1)
		return "", err1
	}

	ju = j.Jirausername
	jp = j.Jirapassword
	req.SetBasicAuth(ju, jp)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("ERROR: %v", err)
		return "", err
	}

	log.Print("-----JIRA response-----")
	//log.Print(resp)
	defer resp.Body.Close()
	respbody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Printf("ERROR: %v", err)
		return "", err
	}

	log.Print(string(respbody))
	var ticket JiraTicket
	err2 := json.Unmarshal(respbody, &ticket)
	if err2 != nil {
		log.Printf("ERROR: %v", err2)
		return "", err2
	}

	jiraIssueKey = ticket.Key
	return jiraIssueKey, nil
}

func getSecret() (secret string, e error) {

	var secretString string
	secretName := "JiraAutomationCredentials"
	profile := "mntv-us-audit-admin"
	region := "us-west-2"

	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion(region), config.WithSharedConfigProfile(profile))
	if err != nil {
		log.Printf("Unable to load SDK config, %v", err)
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
		log.Printf("ERROR: getSecret: Error retrieving Jira secret from Secrets Manager %v", err)
		return "", err
	}

	if result.SecretString != nil {
		secretString = *result.SecretString
	}
	return secretString, nil
}

func resultStringBuilder(m map[string][]InspectorFinding) (string, error) {
	var result string
	const tableTmpl = `
	Inspector Findings by Resource Role: {{ .Key }}
	|| AWS Account || Title || Description || Vulnerability Details || Severity || Age || Resources ||{{ range .Findings }}
	|{{ .AWSAccount }}|{{ .Title }}|{{ .Description }}|{{ range .Vulnerabilities }} *Vuln ID*: {{ .Id }}
		*Exploit Available*: {{ .ExploitAvailable}}
		*Fix Available*: {{ .FixAvailable }}
		*Vendor Name* : {{ .Vendor.Name }}
		*Url* : {{ .Vendor.Url }}
		{{ range .VulnerablePackages }} *Package Name*: {{ .Name }}
		*Package Manager*: {{ .PackageManager }}
		*Fixed In Version*: {{ .FixedInVersion }}
		*Remediation*: {{ .Remediation }}{{ end }}{{ end }}|{{ .Severity }}|{{ .Age }}|{{ range .Resources }} *Resource ID*: {{ .Id }}
		*Resource Type*: {{ .Type }}
		*Resource Region*: 
		{{ .Region }}
		*Tags*: {{ range $k, $v := .Tags}}{{ $k }}:{{ $v }}
		{{ end }}|{{ end }}{{ end }}
	`

	tmpl, err := template.New("table").Parse(tableTmpl)
	if err != nil {
		return "", err
	}

	for key, findings := range m {
		var strBuilder strings.Builder

		data := struct {
			Key      string
			Findings []InspectorFinding
		}{
			Key:      key,
			Findings: findings,
		}

		err := tmpl.Execute(&strBuilder, data)
		if err != nil {
			return "", err
		}

		result += strBuilder.String()
	}

	return result, nil
}
