package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"refactools/lib"
	"regexp"
	"strings"
	"time"
)

const nomeTool = "SplitClass"

var classRegex = regexp.MustCompile(`(?m)(^|\s)(abstract\s+|final\s+)?class\s+(\w+)(?:\s+extends\s+\w+)?(?:\s+implements\s+(?:\w+(?:\s*,\s*\w+)*))?[\s\n\r]*\{`)

// Class rappresenta una classe PHP con nome e contenuto
type Class struct {
	Name    string
	Content string
}

func mostraUso() {
	fmt.Fprintf(os.Stderr, "Uso: %s <file_php>\n\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "Descrizione:\n")
	fmt.Fprintf(os.Stderr, "  Estrae le classi PHP da un file e le salva in file separati\n")
	fmt.Fprintf(os.Stderr, "  nella stessa cartella del file sorgente.\n\n")
	fmt.Fprintf(os.Stderr, "Argomenti:\n")
	fmt.Fprintf(os.Stderr, "  file_php  File PHP contenente una o piu' classi\n\n")
	fmt.Fprintf(os.Stderr, "Configurazione (config.json):\n")
	fmt.Fprintf(os.Stderr, "  Sezione \"splitclass\" — nessun parametro specifico\n")
}

func main() {
	if len(os.Args) != 2 {
		mostraUso()
		os.Exit(1)
	}

	filePath := os.Args[1]

	if err := lib.VerificaFile(filePath); err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}

	inizio := time.Now()
	lib.StampaIntestazione(nomeTool, fmt.Sprintf("File: %s", filePath))

	classes, err := extractClasses(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore estrazione classi: %v\n", err)
		os.Exit(1)
	}

	dir := filepath.Dir(filePath)
	scritte := 0
	for _, class := range classes {
		outputPath := filepath.Join(dir, class.Name+".php")
		if err := writeClassToFile(outputPath, class.Content); err != nil {
			fmt.Fprintf(os.Stderr, "Errore scrittura classe %s: %v\n", class.Name, err)
			continue
		}
		fmt.Fprintf(os.Stderr, "  Creato: %s\n", outputPath)
		scritte++
	}

	durata := time.Since(inizio)
	lib.StampaRiepilogoFinale(nomeTool, durata,
		fmt.Sprintf("Classi trovate: %d, File creati: %d", len(classes), scritte),
	)
}

func extractClasses(filePath string) ([]Class, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("impossibile leggere il file: %w", err)
	}

	fileContent := string(content)

	phpStartIdx := strings.Index(fileContent, "<?php")
	if phpStartIdx >= 0 {
		phpEndIdx := strings.LastIndex(fileContent, "?>")
		if phpEndIdx > phpStartIdx {
			fileContent = fileContent[phpStartIdx : phpEndIdx+2]
		} else {
			fileContent = fileContent[phpStartIdx:]
		}
	}

	classMatches := classRegex.FindAllStringSubmatchIndex(fileContent, -1)
	if len(classMatches) == 0 {
		return nil, fmt.Errorf("nessuna classe trovata nel file")
	}

	var classes []Class
	for i, match := range classMatches {
		className := fileContent[match[6]:match[7]]
		startIdx := match[0]

		endIdx := len(fileContent)
		if i < len(classMatches)-1 {
			nextClassStartIdx := classMatches[i+1][0]
			potentialEndSection := fileContent[startIdx:nextClassStartIdx]
			lastBraceIdx := strings.LastIndex(potentialEndSection, "}")
			if lastBraceIdx >= 0 {
				endIdx = startIdx + lastBraceIdx + 1
			} else {
				endIdx = nextClassStartIdx
			}
		} else {
			lastBraceIdx := strings.LastIndex(fileContent[startIdx:], "}")
			if lastBraceIdx >= 0 {
				endIdx = startIdx + lastBraceIdx + 1
			}
		}

		classContent := "<?php\n" + fileContent[startIdx:endIdx]
		classes = append(classes, Class{Name: className, Content: classContent})
	}

	return classes, nil
}

func writeClassToFile(filePath, content string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	_, err = writer.WriteString(content)
	if err != nil {
		return err
	}
	return writer.Flush()
}
