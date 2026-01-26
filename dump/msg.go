package main

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log"
	"time"

	"github.com/hexiosec/email-parse/msgparse"
	"github.com/xuri/excelize/v2"
)

const (
	binaryEncoding = "Binary"
)

// dumpMsgProperties dumps the .msg properties to an Excel file
func dumpMsgProperties(email *msgparse.Message) {
	// open CSV output file
	filename := fmt.Sprintf("%s_msg_dump.xlsx", time.Now().Format(timestampFormat))
	spreadsheet := createSpreadsheet()

	log.Println("Writing to spreadsheet")

	// write props
	writeKnownFieldsSheet(spreadsheet, email.Properties, "Known Fields")
	writeUnknownFieldsSheet(spreadsheet, email.UnknownProperties, "Unknown Fields")

	// finalise it
	saveSpreadsheet(spreadsheet, filename)
}

// writeKnownFieldsSheet writes known fields to the first sheet
func writeKnownFieldsSheet(spreadsheet *excelize.File, properties map[string]string, sheetName string) {
	streamWriter := getNewPageWriter(spreadsheet, sheetName, []string{"Field Name", "Value"})
	rowID := 1

	for field, value := range properties {
		row := []interface{}{field, value}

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
		log.Printf("\tWrote %d rows of data to sheet %q.\n", rowID, sheetName)
	}
}

// writeUnknownFieldsSheet writes unknown fields to the second sheet
func writeUnknownFieldsSheet(spreadsheet *excelize.File, properties map[int64]msgparse.UnknownProperty, sheetName string) {
	streamWriter := getNewPageWriter(spreadsheet, sheetName, []string{"Type", "Encoding", "Value"})
	rowID := 1

	for _, value := range properties {
		var row []interface{}
		encodingName, err := msgparse.GetEncodingName(value.Encoding)

		if err != nil {
			row = []interface{}{fmt.Sprintf("0x%s", value.PropertyType), encodingName, value.Data}
		} else {
			// try to decode b64
			if encodingName == binaryEncoding {
				b64Data, _ := base64.StdEncoding.DecodeString(value.Data)
				b64DataString := fmt.Sprintf("%x", b64Data)
				bytes, err := hex.DecodeString(b64DataString)

				if err == nil {
					hexDump := viewString(bytes)

					row = []interface{}{fmt.Sprintf("0x%s", value.PropertyType), "Decoded Base64 Binary Data", hexDump}
				}

			} else {
				row = []interface{}{fmt.Sprintf("0x%s", value.PropertyType), "Unknown", value.Data}
			}
		}

		cell, _ := excelize.CoordinatesToCellName(1, rowID+1)
		err = streamWriter.SetRow(cell, row)

		if err != nil {
			log.Fatalf("Failed to write row %d", rowID)
		}

		rowID++
	}

	if err := streamWriter.Flush(); err != nil {
		log.Fatalf("Failed to flush StreamWriter after writing data: %s", err.Error())
	} else {
		log.Printf("\tWrote %d rows of data to sheet %q.\n", rowID, sheetName)
	}
}
