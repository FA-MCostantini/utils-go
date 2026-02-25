package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"refactools/lib"
	"strconv"
	"strings"
	"time"
)

const nomeTool = "CalcTotalNav"

// ConfigCalctotalnav — sezione "calctotalnav" del config.json
type ConfigCalctotalnav struct {
	OutputFile string `json:"output_file"`
}

// Policy rappresenta la struttura JSON di una polizza
type Policy struct {
	Status     string     `json:"Status"`
	PolicyData PolicyData `json:"PolicyData"`
}

// PolicyData contiene i dati della polizza
type PolicyData struct {
	PolicyStatus string      `json:"PolicyStatus"`
	ProductCode  string      `json:"ProductCode"`
	Valuation    []Valuation `json:"Valuation"`
}

// Valuation contiene il valore della riserva
type Valuation struct {
	TotalReservePolicyCurrency string `json:"TotalReservePolicyCurrency"`
}

func mostraUso() {
	fmt.Fprintf(os.Stderr, "Uso: %s <cartella_json>\n\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "Descrizione:\n")
	fmt.Fprintf(os.Stderr, "  Legge file JSON di polizze, somma i NAV (TotalReservePolicyCurrency)\n")
	fmt.Fprintf(os.Stderr, "  per ciascun ProductCode e produce un CSV di riepilogo.\n\n")
	fmt.Fprintf(os.Stderr, "Argomenti:\n")
	fmt.Fprintf(os.Stderr, "  cartella_json  Cartella contenente i file .json delle polizze\n\n")
	fmt.Fprintf(os.Stderr, "Configurazione (config.json):\n")
	fmt.Fprintf(os.Stderr, "  Sezione \"calctotalnav\" — output_file: nome del file CSV di output\n")
}

func main() {
	if len(os.Args) != 2 {
		mostraUso()
		os.Exit(1)
	}

	dirPath := os.Args[1]

	if err := lib.VerificaCartella(dirPath); err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}

	// Carica configurazione
	configGlobale, err := lib.CaricaConfigurazioneGlobale()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}
	config, err := lib.DecodificaSezione[ConfigCalctotalnav](configGlobale, "calctotalnav")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Avviso: %v — uso valori predefiniti\n", err)
		config = ConfigCalctotalnav{OutputFile: "product_totals.csv"}
	}

	inizio := time.Now()
	lib.StampaIntestazione(nomeTool, fmt.Sprintf("Cartella: %s → %s", dirPath, config.OutputFile))

	jsonFiles, err := filepath.Glob(filepath.Join(dirPath, "*.json"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore ricerca file JSON: %v\n", err)
		os.Exit(1)
	}
	if len(jsonFiles) == 0 {
		fmt.Fprintf(os.Stderr, "Errore: nessun file JSON trovato in %s\n", dirPath)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "File JSON trovati: %d\n", len(jsonFiles))

	productTotals := make(map[string]float64)
	fileValidi := 0
	fileScartati := 0

	for _, file := range jsonFiles {
		data, err := os.ReadFile(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  Errore lettura %s: %v\n", file, err)
			fileScartati++
			continue
		}

		var policy Policy
		if err := json.Unmarshal(data, &policy); err != nil {
			fmt.Fprintf(os.Stderr, "  Errore parsing %s: %v\n", file, err)
			fileScartati++
			continue
		}

		if policy.Status != "valid" || policy.PolicyData.PolicyStatus != "active" {
			fileScartati++
			continue
		}

		fileValidi++
		productCode := policy.PolicyData.ProductCode
		for _, val := range policy.PolicyData.Valuation {
			amount, err := strconv.ParseFloat(strings.TrimSpace(val.TotalReservePolicyCurrency), 64)
			if err != nil {
				fmt.Fprintf(os.Stderr, "  Errore conversione importo in %s: %v\n", file, err)
				continue
			}
			productTotals[productCode] += amount
		}
	}

	// Scrivi CSV di output
	outFile, writer, err := lib.CreaWriterBufferizzato(config.OutputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}
	defer outFile.Close()

	writer.WriteString("ProductCode,Amount\n")
	for code, amount := range productTotals {
		writer.WriteString(fmt.Sprintf("%s,%.2f\n", code, amount))
	}
	writer.Flush()

	durata := time.Since(inizio)
	lib.StampaRiepilogoFinale(nomeTool, durata,
		fmt.Sprintf("File validi: %d, Scartati: %d", fileValidi, fileScartati),
		fmt.Sprintf("Prodotti trovati: %d", len(productTotals)),
		fmt.Sprintf("Output: %s", config.OutputFile),
	)
}
