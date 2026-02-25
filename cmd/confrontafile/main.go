package main

import (
	"bufio"
	"fmt"
	"os"
	"refactools/lib"
	"time"
)

const nomeTool = "ConfrontaFile"

func mostraUso() {
	fmt.Fprintf(os.Stderr, "Uso: %s <file_da_verificare> <file_riferimento>\n\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "Descrizione:\n")
	fmt.Fprintf(os.Stderr, "  Confronta due file riga per riga. Produce error.txt (righe del primo file\n")
	fmt.Fprintf(os.Stderr, "  assenti nel secondo) e mancanti.txt (righe del secondo non matchate).\n\n")
	fmt.Fprintf(os.Stderr, "Argomenti:\n")
	fmt.Fprintf(os.Stderr, "  file_da_verificare  File le cui righe vengono cercate nel riferimento\n")
	fmt.Fprintf(os.Stderr, "  file_riferimento    File di riferimento\n\n")
	fmt.Fprintf(os.Stderr, "Configurazione (config.json):\n")
	fmt.Fprintf(os.Stderr, "  Sezione \"confrontafile\" — nessun parametro specifico\n")
}

func main() {
	if len(os.Args) != 3 {
		mostraUso()
		os.Exit(1)
	}

	file1Path := os.Args[1]
	file2Path := os.Args[2]

	if err := lib.VerificaFile(file1Path); err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}
	if err := lib.VerificaFile(file2Path); err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}

	inizio := time.Now()
	lib.StampaIntestazione(nomeTool, fmt.Sprintf("Verifica: %s vs %s", file1Path, file2Path))

	// Carica il file riferimento in memoria
	fmt.Fprintf(os.Stderr, "Caricamento file riferimento in memoria...\n")
	file2Lines := make(map[string]bool)
	file2LinesOrdered := make([]string, 0)
	totaleFile2 := 0

	file2, err := os.Open(file2Path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore apertura file riferimento: %v\n", err)
		os.Exit(1)
	}
	defer file2.Close()

	scanner2 := bufio.NewScanner(file2)
	scanner2.Buffer(make([]byte, 1024*1024), 1024*1024)
	for scanner2.Scan() {
		line := scanner2.Text()
		file2Lines[line] = false
		file2LinesOrdered = append(file2LinesOrdered, line)
		totaleFile2++
	}
	if err := scanner2.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Errore lettura file riferimento: %v\n", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "Righe riferimento caricate: %d\n", totaleFile2)

	// Crea file di output
	errorFile, errorWriter, err := lib.CreaWriterBufferizzato("error.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}
	defer errorFile.Close()

	missingFile, missingWriter, err := lib.CreaWriterBufferizzato("mancanti.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}
	defer missingFile.Close()

	// Confronta righe file1 con il riferimento
	file1, err := os.Open(file1Path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore apertura file da verificare: %v\n", err)
		os.Exit(1)
	}
	defer file1.Close()

	fmt.Fprintf(os.Stderr, "Confronto in corso...\n")
	scanner1 := bufio.NewScanner(file1)
	scanner1.Buffer(make([]byte, 1024*1024), 1024*1024)

	righeProcessate := 0
	erroriTrovati := 0
	ultimoAggiornamento := time.Now()

	for scanner1.Scan() {
		line := scanner1.Text()
		righeProcessate++

		if time.Since(ultimoAggiornamento) > 500*time.Millisecond {
			fmt.Fprintf(os.Stderr, "\r  Processate %d righe, trovati %d errori", righeProcessate, erroriTrovati)
			ultimoAggiornamento = time.Now()
		}

		if _, exists := file2Lines[line]; !exists {
			errorWriter.WriteString(line + "\n")
			erroriTrovati++
		} else {
			file2Lines[line] = true
		}
	}
	if err := scanner1.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "\nErrore lettura file da verificare: %v\n", err)
		os.Exit(1)
	}
	errorWriter.Flush()

	// Scrivi righe non matchate del file2
	mancanti := 0
	for _, line := range file2LinesOrdered {
		if !file2Lines[line] {
			missingWriter.WriteString(line + "\n")
			mancanti++
		}
	}
	missingWriter.Flush()

	durata := time.Since(inizio)
	fmt.Fprintf(os.Stderr, "\n")
	lib.StampaRiepilogoFinale(nomeTool, durata,
		fmt.Sprintf("Righe processate: %d", righeProcessate),
		fmt.Sprintf("Righe non trovate nel riferimento (error.txt): %d", erroriTrovati),
		fmt.Sprintf("Righe riferimento non matchate (mancanti.txt): %d", mancanti),
	)
}
