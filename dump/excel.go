package main

import (
	"log"

	"github.com/xuri/excelize/v2"
)

// createSpreadsheet initializes a new Excel spreadsheet
func createSpreadsheet() *excelize.File {
	// setup excel spreadsheet
	spreadsheet := excelize.NewFile()
	spreadsheet.SetDefaultFont("Cambria")

	return spreadsheet
}

// saveSpreadsheet saves the Excel spreadsheet to the given filename
func saveSpreadsheet(spreadsheet *excelize.File, filename string) {
	// get rid of the default first sheet
	spreadsheet.DeleteSheet("Sheet1")

	// Save spreadsheet by the given path.
	if err := spreadsheet.SaveAs(filename); err != nil {
		log.Fatalf(err.Error())
	}

	log.Printf("Results output to %s\n", filename)
}

// getNewPageWriter creates a new sheet with headings and returns its stream writer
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
