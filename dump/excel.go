package main

import (
	"log"

	"github.com/xuri/excelize/v2"
)

func createSpreadsheet() *excelize.File {
	// setup excel spreadsheet
	spreadsheet := excelize.NewFile()
	spreadsheet.SetDefaultFont("Cambria")

	return spreadsheet
}

func saveSpreadsheet(spreadsheet *excelize.File, filename string) {
	// get rid of the default first sheet
	spreadsheet.DeleteSheet("Sheet1")

	// Save spreadsheet by the given path.
	if err := spreadsheet.SaveAs(filename); err != nil {
		log.Fatalf(err.Error())
	}

	log.Printf("Results output to %s\n", filename)
}

func getNewPageWriter(spreadsheet *excelize.File, sheetname string, headings []string) *excelize.StreamWriter {
	// create sheet
	spreadsheet.NewSheet(sheetname)
	streamWriter, err := spreadsheet.NewStreamWriter(sheetname)

	if err != nil {
		log.Fatalf("Failed to create streamWriter: %s", err.Error())
	}

	// convert headings, write them
	headerInf := make([]interface{}, len(headings))

	for i, h := range headings {
		headerInf[i] = h
	}

	err = streamWriter.SetRow("A1", headerInf)

	if err != nil {
		log.Fatalf("Failed to set row: %s", err.Error())
	}

	return streamWriter
}
