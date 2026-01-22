package main

import (
	"flag"
	"log"
	"os"
	"path"

	"github.com/hexiosec/email-parse/emlparse"
	"github.com/hexiosec/email-parse/msgparse"
)

const (
	timestampFormat = "20060102_150405"
)

func main() {
	var inputFilePath string
	var verbose bool
	flag.StringVar(&inputFilePath, "i", "", "Input file")
	flag.BoolVar(&verbose, "v", false, "Verbose console output")
	flag.Parse()

	if inputFilePath == "" {
		flag.Usage()
		log.Fatalln("No input file provided")
	} else if !fileExists(inputFilePath) {
		log.Fatalf("Can't find file %q", inputFilePath)
	}

	log.Printf("Reading input file %q\n", inputFilePath)

	switch path.Ext(inputFilePath) {
	case ".msg":
		email, err := msgparse.ReadMsgFile(inputFilePath, verbose)

		if err != nil {
			log.Fatalf("Error parsing file %q: %s", inputFilePath, err.Error())
		}

		log.Printf("Parsed %d known properties and %d unknown properties from email.\n", len(email.Properties), len(email.UnknownProperties))

		dumpMsgProperties(email)
		log.Println("Fin.")
	case ".eml":
		email, err := emlparse.ReadFromFile(inputFilePath)

		if err != nil {
			log.Fatalf("Error parsing file %q: %s", inputFilePath, err.Error())
		}

		dumpEmlProperties(email)
		log.Println("Fin.")

	default:
		log.Fatalln("Only works on .msg and .eml files")
	}
}

func fileExists(filepath string) bool {
	_, err := os.Stat(filepath)
	return !os.IsNotExist(err)
}
