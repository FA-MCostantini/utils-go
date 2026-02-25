package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"refactools/lib"
	"sort"
	"strings"
	"time"
)

const nomeTool = "MultiCheck"

// ConfigMulticheck — sezione "multicheck" del config.json
type ConfigMulticheck struct {
	PrefixA string `json:"prefix_a"`
	PrefixB string `json:"prefix_b"`
	Suffix  string `json:"suffix"`
}

// FileInfo rappresenta un file con la sua data estratta dal nome
type FileInfo struct {
	Date string
	Path string
}

func mostraUso() {
	fmt.Fprintf(os.Stderr, "Uso: %s <cartella_a> <cartella_b> <output>\n\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "Descrizione:\n")
	fmt.Fprintf(os.Stderr, "  Incrocia file CSV da due cartelle. Per ogni riga del file A cerca\n")
	fmt.Fprintf(os.Stderr, "  corrispondenze sui campi 9 e 11 nei file B dalla stessa data in poi.\n\n")
	fmt.Fprintf(os.Stderr, "Argomenti:\n")
	fmt.Fprintf(os.Stderr, "  cartella_a  Cartella contenente i file sorgente\n")
	fmt.Fprintf(os.Stderr, "  cartella_b  Cartella contenente i file di riscontro\n")
	fmt.Fprintf(os.Stderr, "  output      File CSV di output\n\n")
	fmt.Fprintf(os.Stderr, "Configurazione (config.json):\n")
	fmt.Fprintf(os.Stderr, "  Sezione \"multicheck\" — prefix_a, prefix_b, suffix per i nomi file\n")
}

func main() {
	if len(os.Args) != 4 {
		mostraUso()
		os.Exit(1)
	}

	folderA := os.Args[1]
	folderB := os.Args[2]
	output := os.Args[3]

	if err := lib.VerificaCartella(folderA); err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}
	if err := lib.VerificaCartella(folderB); err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}

	// Carica configurazione
	configGlobale, err := lib.CaricaConfigurazioneGlobale()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}
	config, err := lib.DecodificaSezione[ConfigMulticheck](configGlobale, "multicheck")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Avviso: %v — uso valori predefiniti\n", err)
		config = ConfigMulticheck{
			PrefixA: "BPER_Movimenti_",
			PrefixB: "FA_BPER_Movimenti_",
			Suffix:  ".csv",
		}
	}

	inizio := time.Now()
	lib.StampaIntestazione(nomeTool, fmt.Sprintf("A: %s, B: %s → %s", folderA, folderB, output))

	// Leggi file A ordinati cronologicamente
	var filesA []FileInfo
	filepath.WalkDir(folderA, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		name := d.Name()
		if strings.HasPrefix(name, config.PrefixA) && strings.HasSuffix(name, config.Suffix) {
			date := strings.TrimSuffix(strings.TrimPrefix(name, config.PrefixA), config.Suffix)
			filesA = append(filesA, FileInfo{Date: date, Path: path})
		}
		return nil
	})
	sort.Slice(filesA, func(i, j int) bool { return filesA[i].Date < filesA[j].Date })
	fmt.Fprintf(os.Stderr, "File A trovati: %d\n", len(filesA))

	// Leggi file B in mappa data → percorso
	filesB := make(map[string]string)
	filepath.WalkDir(folderB, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		name := d.Name()
		if strings.HasPrefix(name, config.PrefixB) && strings.HasSuffix(name, config.Suffix) {
			date := strings.TrimSuffix(strings.TrimPrefix(name, config.PrefixB), config.Suffix)
			filesB[date] = path
		}
		return nil
	})
	fmt.Fprintf(os.Stderr, "File B trovati: %d\n", len(filesB))

	var datesB []string
	for date := range filesB {
		datesB = append(datesB, date)
	}
	sort.Strings(datesB)

	// Apri file output
	outFile, writer, err := lib.CreaWriterBufferizzato(output)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}
	defer outFile.Close()
	defer writer.Flush()

	writer.WriteString("dataA;campo9;campo11;status;riga\n")

	// Processa ogni file A in ordine cronologico
	for _, fa := range filesA {
		fmt.Fprintf(os.Stderr, "  Analizzo flusso A: %s\n", fa.Date)

		if _, ok := filesB[fa.Date]; !ok {
			continue
		}

		searchFilesB := filesFromDateOnward(datesB, filesB, fa.Date)
		processFileA(fa, searchFilesB, writer)
	}

	durata := time.Since(inizio)
	lib.StampaRiepilogoFinale(nomeTool, durata,
		fmt.Sprintf("Risultati scritti in: %s", output),
	)
}

func filesFromDateOnward(datesB []string, filesB map[string]string, dateA string) []FileInfo {
	var list []FileInfo
	for _, d := range datesB {
		if d >= dateA {
			list = append(list, FileInfo{Date: d, Path: filesB[d]})
		}
	}
	return list
}

func processFileA(fa FileInfo, filesB []FileInfo, writer *bufio.Writer) {
	f, err := os.Open(fa.Path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore apertura %s: %v\n", fa.Path, err)
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Split(line, ";")
		if len(fields) < 11 {
			continue
		}

		campo9 := strings.TrimSpace(fields[8])
		campo11 := strings.TrimSpace(fields[10])
		key := campo9 + "|" + campo11

		foundIn := searchInFilesB(key, filesB)
		if foundIn == "" {
			writer.WriteString(fmt.Sprintf("%s;%s;%s;mancante;%s\n", fa.Date, campo9, campo11, line))
		}
	}
}

func searchInFilesB(key string, filesB []FileInfo) string {
	for _, fb := range filesB {
		f, err := os.Open(fb.Path)
		if err != nil {
			continue
		}

		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			fields := strings.Split(scanner.Text(), ";")
			if len(fields) < 11 {
				continue
			}
			campo9 := strings.TrimSpace(fields[8])
			campo11 := strings.TrimSpace(fields[10])
			if key == campo9+"|"+campo11 {
				f.Close()
				return fb.Date
			}
		}
		f.Close()
	}
	return ""
}
