package main

import (
	"bufio"
	"fmt"
	"os"
	"refactools/lib"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const nomeTool = "FileSplitter"

// ConfigFilesplitter — sezione "filesplitter" del config.json
type ConfigFilesplitter struct {
	RecordTypes map[string]string `json:"record_types"`
}

// ProcessedLine contiene il tipo record e il contenuto processato
type ProcessedLine struct {
	recordType string
	content    string
}

// LineProcessor gestisce la pipeline di elaborazione
type LineProcessor struct {
	recordTypes map[string]string
	inputChan   chan string
	outputChan  chan ProcessedLine
	outputChans map[string]chan string
	processorWg *sync.WaitGroup
	writerWg    *sync.WaitGroup
	writtenRows *uint64
	totalRows   uint64
	done        chan bool
}

func mostraUso() {
	fmt.Fprintf(os.Stderr, "Uso: %s <input_file>\n\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "Descrizione:\n")
	fmt.Fprintf(os.Stderr, "  Splitta un file fixed-width in CSV multipli, uno per record type.\n")
	fmt.Fprintf(os.Stderr, "  I primi 3 caratteri di ogni riga identificano il tipo di record.\n")
	fmt.Fprintf(os.Stderr, "  Le posizioni di taglio sono configurate in config.json.\n\n")
	fmt.Fprintf(os.Stderr, "Argomenti:\n")
	fmt.Fprintf(os.Stderr, "  input_file  File di input a larghezza fissa\n\n")
	fmt.Fprintf(os.Stderr, "Configurazione (config.json):\n")
	fmt.Fprintf(os.Stderr, "  Sezione \"filesplitter\" — record_types: mappa tipo → posizioni di taglio\n")
}

func newLineProcessor(recordTypes map[string]string, totalRows uint64) *LineProcessor {
	return &LineProcessor{
		recordTypes: recordTypes,
		inputChan:   make(chan string, 10000),
		outputChan:  make(chan ProcessedLine, 10000),
		outputChans: make(map[string]chan string),
		processorWg: &sync.WaitGroup{},
		writerWg:    &sync.WaitGroup{},
		writtenRows: new(uint64),
		totalRows:   totalRows,
		done:        make(chan bool),
	}
}

func (lp *LineProcessor) processLine(line string) (string, string) {
	if len(line) < 3 {
		return "", ""
	}

	recordType := line[:3]
	indices, exists := lp.recordTypes[recordType]
	if !exists {
		return "", ""
	}

	idxStrings := strings.Split(indices, ",")
	var lastIdx, end int
	var result strings.Builder

	lastIdx = 0
	for _, idxStr := range idxStrings {
		if lastIdx >= len(line) {
			result.WriteString(";")
			continue
		}

		idx := 0
		fmt.Sscanf(idxStr, "%d", &idx)

		if idx > len(line) {
			end = len(line)
		} else {
			end = idx
		}

		result.WriteString(line[lastIdx:end])
		result.WriteString(";")
		lastIdx = idx
	}

	return recordType, result.String()
}

func (lp *LineProcessor) startProcessor(numWorkers int) {
	for i := 0; i < numWorkers; i++ {
		lp.processorWg.Add(1)
		go func() {
			defer lp.processorWg.Done()
			for line := range lp.inputChan {
				recordType, processed := lp.processLine(line)
				if recordType != "" && processed != "" {
					lp.outputChan <- ProcessedLine{recordType: recordType, content: processed}
				}
			}
		}()
	}

	go func() {
		lp.processorWg.Wait()
		close(lp.outputChan)
	}()
}

func (lp *LineProcessor) distributeOutput() {
	go func() {
		for pl := range lp.outputChan {
			if ch, exists := lp.outputChans[pl.recordType]; exists {
				ch <- pl.content
			}
		}
		for _, ch := range lp.outputChans {
			close(ch)
		}
	}()
}

func (lp *LineProcessor) startWriters(baseFilename string) map[string]*uint64 {
	lineCounters := make(map[string]*uint64)

	for recordType := range lp.recordTypes {
		lp.outputChans[recordType] = make(chan string, 10000)
		lineCounters[recordType] = new(uint64)

		outputFile := fmt.Sprintf("%s.%s.csv", baseFilename[:len(baseFilename)-4], recordType)

		lp.writerWg.Add(1)
		go func(rt string, counter *uint64) {
			defer lp.writerWg.Done()

			f, err := os.Create(outputFile)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Errore creazione file per record type %s: %v\n", rt, err)
				return
			}
			defer f.Close()

			writer := bufio.NewWriter(f)
			defer writer.Flush()

			for line := range lp.outputChans[rt] {
				writer.WriteString(line + "\n")
				atomic.AddUint64(counter, 1)
				atomic.AddUint64(lp.writtenRows, 1)
			}
		}(recordType, lineCounters[recordType])
	}

	go func() {
		lp.writerWg.Wait()
		lp.done <- true
	}()

	return lineCounters
}

func main() {
	if len(os.Args) != 2 {
		mostraUso()
		os.Exit(1)
	}

	inputFile := os.Args[1]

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
	config, err := lib.DecodificaSezione[ConfigFilesplitter](configGlobale, "filesplitter")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}

	inizio := time.Now()
	lib.StampaIntestazione(nomeTool, fmt.Sprintf("Input: %s", inputFile))

	totalRows, err := lib.ContaRigheFileVeloce(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore conteggio righe: %v\n", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "Righe totali: %d\n", totalRows)

	numCPU := runtime.NumCPU()
	numWorkers := numCPU / 2
	if numWorkers < 1 {
		numWorkers = 1
	}
	fmt.Fprintf(os.Stderr, "Worker: %d\n", numWorkers)

	processor := newLineProcessor(config.RecordTypes, uint64(totalRows))
	lineCounters := processor.startWriters(inputFile)
	processor.distributeOutput()
	processor.startProcessor(numWorkers)

	// Progress monitoring
	progressDone := make(chan bool)
	go func() {
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-progressDone:
				return
			case <-ticker.C:
				written := atomic.LoadUint64(processor.writtenRows)
				fmt.Fprintf(os.Stderr, "\r  Scritte: %d/%d (%.2f%%)",
					written, totalRows, float64(written)/float64(totalRows)*100)
			}
		}
	}()

	// Leggi e processa il file input
	file, err := os.Open(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore apertura file input: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	for scanner.Scan() {
		processor.inputChan <- scanner.Text()
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Errore lettura file: %v\n", err)
		os.Exit(1)
	}

	close(processor.inputChan)
	<-processor.done
	progressDone <- true

	fmt.Fprintf(os.Stderr, "\n")

	// Riepilogo per tipo
	dettagli := []string{}
	totalWritten := uint64(0)
	for recordType, counter := range lineCounters {
		count := atomic.LoadUint64(counter)
		if count > 0 {
			dettagli = append(dettagli, fmt.Sprintf("  %s.csv: %d righe", recordType, count))
			totalWritten += count
		}
	}
	dettagli = append(dettagli, fmt.Sprintf("Totale righe scritte: %d", totalWritten))

	durata := time.Since(inizio)
	lib.StampaRiepilogoFinale(nomeTool, durata, dettagli...)
}
