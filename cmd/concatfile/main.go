package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"refactools/lib"
	"time"
)

const nomeTool = "ConcatFile"

func mostraUso() {
	fmt.Fprintf(os.Stderr, "Uso: %s <pattern> <file_output>\n\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "Descrizione:\n")
	fmt.Fprintf(os.Stderr, "  Concatena tutti i file che corrispondono al glob pattern in un unico file di output.\n\n")
	fmt.Fprintf(os.Stderr, "Argomenti:\n")
	fmt.Fprintf(os.Stderr, "  pattern      Glob pattern per selezionare i file (es. \"*.csv\")\n")
	fmt.Fprintf(os.Stderr, "  file_output  Percorso del file di output\n\n")
	fmt.Fprintf(os.Stderr, "Configurazione (config.json):\n")
	fmt.Fprintf(os.Stderr, "  Sezione \"concatfile\" — nessun parametro specifico\n")
}

func main() {
	if len(os.Args) != 3 {
		mostraUso()
		os.Exit(1)
	}

	pattern := os.Args[1]
	fileOutput := os.Args[2]

	inizio := time.Now()
	lib.StampaIntestazione(nomeTool, fmt.Sprintf("Pattern: %s → %s", pattern, fileOutput))

	files, err := filepath.Glob(pattern)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore: glob pattern non valido: %v\n", err)
		os.Exit(1)
	}
	if len(files) == 0 {
		fmt.Fprintf(os.Stderr, "Errore: nessun file trovato per il pattern %q\n", pattern)
		os.Exit(1)
	}

	outFile, writerBuf, err := lib.CreaWriterBufferizzato(fileOutput)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}
	defer outFile.Close()

	totaleRigheLette := 0
	for _, inputFile := range files {
		righe, err := lib.ContaRigheFileVeloce(inputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Errore conteggio righe %s: %v\n", inputFile, err)
			continue
		}
		totaleRigheLette += righe
		fmt.Fprintf(os.Stderr, "  %s — %d righe\n", inputFile, righe)

		f, err := os.Open(inputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Errore apertura %s: %v\n", inputFile, err)
			continue
		}
		if _, err := io.Copy(writerBuf, f); err != nil {
			f.Close()
			fmt.Fprintf(os.Stderr, "Errore copia %s: %v\n", inputFile, err)
			continue
		}
		f.Close()
	}

	if err := writerBuf.Flush(); err != nil {
		fmt.Fprintf(os.Stderr, "Errore flush: %v\n", err)
		os.Exit(1)
	}

	righeOutput, _ := lib.ContaRigheFileVeloce(fileOutput)

	durata := time.Since(inizio)
	lib.StampaRiepilogoFinale(nomeTool, durata,
		fmt.Sprintf("File elaborati: %d", len(files)),
		fmt.Sprintf("Righe lette: %d, Righe scritte: %d", totaleRigheLette, righeOutput),
	)
}
