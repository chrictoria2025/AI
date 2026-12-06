package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/organizations"
	"google.golang.org/api/sheets/v4"
)

var rows int64
var reqs []*sheets.Request

func Handler(ctx context.Context, event events.CloudWatchEvent) {

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatalf("ERROR: Unable to load SDK config, %v", err)
	}

	//Write to Google Sheet
	var activeaccounts []string

	fileID := "1cTF6L1ldiwlxKaZI3VKGLlKJNmDtHpbhds89efY_QdI" //US google sheet
	//Create a new google sheet service client
	sheetsService, err := sheets.NewService(ctx)
	if err != nil {
		log.Fatalf("ERROR: Unable to create new service for Google Sheets, aborting: %v", err)
	}
	//Create a new sheet with sheet name (dd month yyyy)in Google Sheet in fileID
	y, m, d := time.Now().Date()
	name := fmt.Sprint(d) + " " + fmt.Sprint(m) + " " + fmt.Sprint(y)
	sid := createSheetwithName(sheetsService, fileID, name) //this will delete all other sheets except for the one created today
	headerstr := "ID|Name|Team Name|Team Jira|Team Email|Team Slack|Status|Email|Arn|Joined Method|Joined Date Time"
	delim := "|"
	//add req to slice reqs
	addreq(sid, headerstr, delim)
	listAccounts(ctx, cfg, nil, &activeaccounts, sheetsService, fileID, sid, delim) //passing NextToken as nil
	log.Println("Number of active accounts: ", len(activeaccounts))
	writeData(sheetsService, fileID)

}

func addreq(sid int64, rowdata string, delim string) {
	newreq := &sheets.Request{
		PasteData: &sheets.PasteDataRequest{
			Coordinate: &sheets.GridCoordinate{
				ColumnIndex: 0,
				RowIndex:    rows,
				SheetId:     sid,
			},
			Data:      rowdata,
			Delimiter: delim,
			Html:      false,
			Type:      "PASTE_NORMAL",
		},
	}
	reqs = append(reqs, newreq)
	rows = rows + 1
}

// recursive
func listAccounts(ctx context.Context, cfg aws.Config, nt *string, aa *[]string, sheetsService *sheets.Service, fileID string, sid int64, delim string) {
	var datatowrite string
	orgclient := organizations.NewFromConfig(cfg)
	lai := &organizations.ListAccountsInput{NextToken: nt}
	lao, err := orgclient.ListAccounts(ctx, lai)
	if err != nil {
		log.Fatalf("ERROR: ListAccounts error: %v\n", err)
	}
	if len(lao.Accounts) > 0 {
		for _, a := range lao.Accounts {
			if a.Status == "ACTIVE" {
				var tname, temail, tslack, tjira string
				*aa = append(*aa, *a.Id)
				ltfri := &organizations.ListTagsForResourceInput{
					ResourceId: a.Id,
				}
				ltfro, err := orgclient.ListTagsForResource(ctx, ltfri)
				if err != nil {
					log.Fatalf("ERROR: Unable to get account attributes...aborting %v\n", err)
				}
				if len(ltfro.Tags) > 0 {
					for _, t := range ltfro.Tags {
						switch *t.Key {
						case "team-name":
							tname = *t.Value
						case "team-email":
							temail = *t.Value
						case "team-slack":
							tslack = *t.Value
						case "team-jira-project":
							tjira = *t.Value
						default:
							//do nothing
							//log.Println(*a.Id + " tag " + *t.Key + " A tag we are not looking for...")
						}
					}
				}
				datatowrite = *a.Id + "|" + *a.Name + "|" + tname + "|" + tjira + "|" + temail + "|" + tslack + "|" + string(a.Status) + "|" + *a.Email + "|" + *a.Arn + "|" + string(a.JoinedMethod) + "|" + a.JoinedTimestamp.String()
				addreq(sid, datatowrite, delim)
			}
		}
	}
	if lao.NextToken != nil {
		lai.NextToken = lao.NextToken
		//log.Println("----------------")
		listAccounts(ctx, cfg, lai.NextToken, aa, sheetsService, fileID, sid, delim)
	}
}

func createSheetwithName(sheetsService *sheets.Service, fileID string, name string) (sheetid int64) {
	var sheetID int64
	busreq := &sheets.BatchUpdateSpreadsheetRequest{
		IncludeSpreadsheetInResponse: true,
		Requests: []*sheets.Request{
			&sheets.Request{
				AddSheet: &sheets.AddSheetRequest{
					Properties: &sheets.SheetProperties{
						Title: name,
					},
				},
			},
		},
	}

	res, err := BatchUpdateSpreadsheet(sheetsService, fileID, busreq)
	if err != nil {
		log.Fatalf("ERROR: %v\n", err)
	}

	for _, s := range res.UpdatedSpreadsheet.Sheets {
		log.Printf("Sheet ID: %v Sheet Title: %v\n", s.Properties.SheetId, s.Properties.Title)
		if s.Properties.Title != name {
			log.Printf("Deleting Sheet ID: %v Sheet Title: %v\n", s.Properties.SheetId, s.Properties.Title)
			busdeletereq := &sheets.BatchUpdateSpreadsheetRequest{
				IncludeSpreadsheetInResponse: true,
				Requests: []*sheets.Request{
					&sheets.Request{
						DeleteSheet: &sheets.DeleteSheetRequest{
							SheetId: s.Properties.SheetId,
						},
					},
				},
			}
			_, err := BatchUpdateSpreadsheet(sheetsService, fileID, busdeletereq)
			if err != nil {
				log.Fatalf("ERROR: %v\n", err)
			}
		} else {
			sheetID = s.Properties.SheetId
		}
	}
	return sheetID
}

func BatchUpdateSpreadsheet(sheetsService *sheets.Service, fileID string, busreq *sheets.BatchUpdateSpreadsheetRequest) (*sheets.BatchUpdateSpreadsheetResponse, error) {
	busres, err := sheetsService.Spreadsheets.BatchUpdate(fileID, busreq).Do()
	if err != nil {
		return busres, err
	}
	return busres, nil
}

func writeData(sheetsService *sheets.Service, fileID string) {
	writedatareq := &sheets.BatchUpdateSpreadsheetRequest{
		IncludeSpreadsheetInResponse: true,
		ResponseIncludeGridData:      true,
		Requests:                     reqs,
	}

	writerowres, err := BatchUpdateSpreadsheet(sheetsService, fileID, writedatareq)
	if err != nil {
		log.Fatalf("ERROR: %v\n", err)
	}

	log.Println("SpreadSheet ID", writerowres.SpreadsheetId)
	for _, sh := range writerowres.UpdatedSpreadsheet.Sheets {
		if sh.Properties.SheetType == "GRID" {
			for _, gd := range sh.Data {
				log.Println("Number of Rows in the sheet: ", len(gd.RowData))
				rows = int64(len(gd.RowData))
			}
		}
	}
}

func main() {
	lambda.Start(Handler)
}
