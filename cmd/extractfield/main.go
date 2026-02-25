package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"refactools/lib"
	"strings"
	"time"
)

const nomeTool = "ExtractField"

const (
	dateFormatInput  = "20060102"
	dateFormatOutput = "2006-01-02"
)

// ConfigExtractfield — sezione "extractfield" del config.json
type ConfigExtractfield struct {
	CsvSeparator string          `json:"csv_separator"`
	RecordFields json.RawMessage `json:"record_fields"`
}

// FieldConfig rappresenta un campo da estrarre/trasformare
type FieldConfig struct {
	Index     int               `json:"index"`
	Name      string            `json:"name"`
	Type      string            `json:"type"`
	DecodeMap map[string]string `json:"decode_map"`
}

func mostraUso() {
	fmt.Fprintf(os.Stderr, "Uso: %s <input.csv> <output.csv>\n\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "Descrizione:\n")
	fmt.Fprintf(os.Stderr, "  Estrae e trasforma campi specifici da un file CSV.\n")
	fmt.Fprintf(os.Stderr, "  Supporta trasformazioni: string (copia), decode (mappa valori), date (formato).\n")
	fmt.Fprintf(os.Stderr, "  I record duplicati (stesso code_company) vanno in un file separato.\n\n")
	fmt.Fprintf(os.Stderr, "Argomenti:\n")
	fmt.Fprintf(os.Stderr, "  input.csv   File CSV di input\n")
	fmt.Fprintf(os.Stderr, "  output.csv  File CSV di output (i duplicati vanno in output_secondLine.csv)\n\n")
	fmt.Fprintf(os.Stderr, "Configurazione (config.json):\n")
	fmt.Fprintf(os.Stderr, "  Sezione \"extractfield\" — csv_separator, record_fields (lista campi da estrarre)\n")
}

func main() {
	if len(os.Args) != 3 {
		mostraUso()
		os.Exit(1)
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	if err := lib.VerificaFile(inputFile); err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}

	// Carica configurazione
	configGlobale, err := lib.CaricaConfigurazioneGlobale()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}
	config, err := lib.DecodificaSezione[ConfigExtractfield](configGlobale, "extractfield")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}

	var recordFields []FieldConfig
	if err := json.Unmarshal(config.RecordFields, &recordFields); err != nil {
		fmt.Fprintf(os.Stderr, "Errore parsing record_fields: %v\n", err)
		os.Exit(1)
	}

	separatore := ';'
	if len(config.CsvSeparator) > 0 {
		separatore = rune(config.CsvSeparator[0])
	}

	inizio := time.Now()
	lib.StampaIntestazione(nomeTool, fmt.Sprintf("Input: %s → %s", inputFile, outputFile))

	ext := filepath.Ext(outputFile)
	baseFileName := outputFile[:len(outputFile)-len(ext)]
	duplicatesFile := baseFileName + "_secondLine" + ext

	file, err := os.Open(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore apertura file input: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	reader := csv.NewReader(bufio.NewReaderSize(file, 1024*1024))
	reader.Comma = separatore
	reader.ReuseRecord = true

	outFile, outWriter, outBufWriter, err := createCSVWriter(outputFile, separatore)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}
	defer outFile.Close()

	dupFile, dupWriter, dupBufWriter, err := createCSVWriter(duplicatesFile, separatore)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}
	defer dupFile.Close()

	processedCompanies := make(map[string]bool)
	var processedRecords, duplicateRecords int

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "  Errore lettura: %v\n", err)
			continue
		}

		codeCompany := strings.TrimSpace(record[2])
		newRecord := processRecord(record, recordFields)

		if processedCompanies[codeCompany] {
			if err := dupWriter.Write(newRecord); err != nil {
				fmt.Fprintf(os.Stderr, "  Errore scrittura duplicato: %v\n", err)
				continue
			}
			duplicateRecords++
			if duplicateRecords%10000 == 0 {
				dupWriter.Flush()
				fmt.Fprintf(os.Stderr, "  Processati %d record duplicati...\n", duplicateRecords)
			}
		} else {
			processedCompanies[codeCompany] = true
			if err := outWriter.Write(newRecord); err != nil {
				fmt.Fprintf(os.Stderr, "  Errore scrittura: %v\n", err)
				continue
			}
			processedRecords++
			if processedRecords%10000 == 0 {
				outWriter.Flush()
				fmt.Fprintf(os.Stderr, "  Processati %d record unici...\n", processedRecords)
			}
		}
	}

	outWriter.Flush()
	outBufWriter.Flush()
	dupWriter.Flush()
	dupBufWriter.Flush()

	durata := time.Since(inizio)
	lib.StampaRiepilogoFinale(nomeTool, durata,
		fmt.Sprintf("Record unici: %d → %s", processedRecords, outputFile),
		fmt.Sprintf("Record duplicati: %d → %s", duplicateRecords, duplicatesFile),
	)
}

func processRecord(record []string, fields []FieldConfig) []string {
	newRecord := make([]string, len(fields))
	for i, field := range fields {
		if field.Index >= len(record) {
			continue
		}
		value := strings.TrimSpace(record[field.Index])

		if value != "" && field.DecodeMap != nil {
			switch field.Type {
			case "date":
				for inputFormat, outputFormat := range field.DecodeMap {
					if date, err := time.Parse(inputFormat, value); err == nil {
						value = date.Format(outputFormat)
						break
					}
				}
			case "decode":
				if newVal, ok := field.DecodeMap[value]; ok {
					value = newVal
				}
			}
		}
		newRecord[i] = value
	}
	return newRecord
}

func createCSVWriter(filename string, separatore rune) (*os.File, *csv.Writer, *bufio.Writer, error) {
	file, err := os.Create(filename)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("errore creazione file %s: %v", filename, err)
	}
	bufferedWriter := bufio.NewWriterSize(file, 1024*1024)
	writer := csv.NewWriter(bufferedWriter)
	writer.Comma = separatore
	return file, writer, bufferedWriter, nil
}
