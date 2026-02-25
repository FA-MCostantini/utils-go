package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"refactools/lib"
	"sort"
	"strings"
	"time"
)

const nomeTool = "FileUnsplitter"

func mostraUso() {
	fmt.Fprintf(os.Stderr, "Uso: %s <base_filename>\n\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "Descrizione:\n")
	fmt.Fprintf(os.Stderr, "  Riassembla file CSV precedentemente splittati da filesplitter.\n")
	fmt.Fprintf(os.Stderr, "  Cerca file con pattern <base>.*.csv, rimuove i separatori ';'\n")
	fmt.Fprintf(os.Stderr, "  e concatena tutto in un unico file _reconstructed.\n\n")
	fmt.Fprintf(os.Stderr, "Argomenti:\n")
	fmt.Fprintf(os.Stderr, "  base_filename  Nome base del file originale (es. file.txt)\n\n")
	fmt.Fprintf(os.Stderr, "Configurazione (config.json):\n")
	fmt.Fprintf(os.Stderr, "  Sezione \"fileunsplitter\" — nessun parametro specifico\n")
}

func main() {
	if len(os.Args) != 2 {
		mostraUso()
		os.Exit(1)
	}

	baseFilename := os.Args[1]
	baseDir := filepath.Dir(baseFilename)
	baseName := filepath.Base(baseFilename)

	inizio := time.Now()
	lib.StampaIntestazione(nomeTool, fmt.Sprintf("Base: %s", baseFilename))

	// Cerca tutti i file CSV splittati
	pattern := fmt.Sprintf("%s.*.csv", strings.TrimSuffix(baseName, filepath.Ext(baseName)))
	files, err := filepath.Glob(filepath.Join(baseDir, pattern))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore ricerca file CSV: %v\n", err)
		os.Exit(1)
	}
	if len(files) == 0 {
		fmt.Fprintf(os.Stderr, "Errore: nessun file CSV trovato per il pattern %q\n", pattern)
		os.Exit(1)
	}

	sort.Strings(files)
	fmt.Fprintf(os.Stderr, "File trovati: %d\n", len(files))

	// Crea file di output
	outputFilename := fmt.Sprintf("%s_reconstructed%s",
		strings.TrimSuffix(baseFilename, filepath.Ext(baseFilename)),
		filepath.Ext(baseFilename))

	outputFile, writer, err := lib.CreaWriterBufferizzato(outputFilename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}
	defer outputFile.Close()

	totalLines := 0

	for i, file := range files {
		fmt.Fprintf(os.Stderr, "\r  Elaborazione file %d/%d: %s", i+1, len(files), filepath.Base(file))

		f, err := os.Open(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "\n  Errore apertura %s: %v\n", file, err)
			continue
		}

		scanner := bufio.NewScanner(f)
		scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
		linesInFile := 0

		for scanner.Scan() {
			line := strings.ReplaceAll(scanner.Text(), ";", "")
			writer.WriteString(line + "\n")
			linesInFile++
		}

		if err := scanner.Err(); err != nil {
			fmt.Fprintf(os.Stderr, "\n  Errore lettura %s: %v\n", file, err)
		}

		f.Close()
		totalLines += linesInFile
	}

	writer.Flush()

	fmt.Fprintf(os.Stderr, "\n")

	// Confronto dimensioni
	dettagli := []string{
		fmt.Sprintf("File elaborati: %d", len(files)),
		fmt.Sprintf("Righe totali scritte: %d", totalLines),
		fmt.Sprintf("Output: %s", outputFilename),
	}

	inputInfo, errInput := os.Stat(baseFilename)
	outputInfo, errOutput := os.Stat(outputFilename)
	if errInput == nil && errOutput == nil {
		dettagli = append(dettagli,
			fmt.Sprintf("Dimensione originale: %d byte", inputInfo.Size()),
			fmt.Sprintf("Dimensione ricostruito: %d byte", outputInfo.Size()),
		)
		if inputInfo.Size() == outputInfo.Size() {
			dettagli = append(dettagli, "Dimensioni identiche: OK")
		} else {
			dettagli = append(dettagli,
				fmt.Sprintf("Differenza: %d byte", outputInfo.Size()-inputInfo.Size()))
		}
	}

	durata := time.Since(inizio)
	lib.StampaRiepilogoFinale(nomeTool, durata, dettagli...)
}
