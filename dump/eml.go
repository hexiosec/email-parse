package main

import (
	"fmt"
	"log"
	"net/mail"
	"strings"
	"time"

	"github.com/hexiosec/email-parse/emlparse"
	"github.com/xuri/excelize/v2"
)

// dumpEmlProperties dumps the properties of an EML file to an Excel spreadsheet
func dumpEmlProperties(email *emlparse.Eml) {
	// open CSV output file
	filename := fmt.Sprintf("%s_eml_dump.xlsx", time.Now().Format(timestampFormat))
	spreadsheet := createSpreadsheet()

	writeHeaders(spreadsheet, email.Message.Header)

	// finalise it
	saveSpreadsheet(spreadsheet, filename)
}

// writeHeaders writes the email headers to a spreadsheet
func writeHeaders(spreadsheet *excelize.File, header mail.Header) {
	sheetName := "Headers"
	streamWriter := getNewPageWriter(spreadsheet, sheetName, []string{"Field", "Value"})
	rowID := 1

	for field, value := range header {
		row := []interface{}{field, strings.Join(value, ", ")}

		cell, _ := excelize.CoordinatesToCellName(1, rowID+1)
		err := streamWriter.SetRow(cell, row)

		if err != nil {
			log.Fatalf("Failed to write row %d", rowID)
		}

		rowID++
	}

	if err := streamWriter.Flush(); err != nil {
		log.Fatalf("Failed to flush StreamWriter after writing data: %s", err.Error())
	} else {
		log.Printf("Wrote %d rows of data to sheet %q.\n", rowID, sheetName)
	}
}
