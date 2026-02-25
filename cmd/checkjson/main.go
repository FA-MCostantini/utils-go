package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"refactools/lib"
	"time"
)

const nomeTool = "CheckJson"

// ConfigCheckjson — sezione "checkjson" del config.json
type ConfigCheckjson struct {
	SearchPattern string `json:"search_pattern"`
	BufferSize    int    `json:"buffer_size"`
}

func mostraUso() {
	fmt.Fprintf(os.Stderr, "Uso: %s <cartella_sorgente> <cartella_errori>\n\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "Descrizione:\n")
	fmt.Fprintf(os.Stderr, "  Valida file JSON verificando la presenza di un pattern nei primi N byte.\n")
	fmt.Fprintf(os.Stderr, "  I file che non contengono il pattern vengono spostati nella cartella errori.\n\n")
	fmt.Fprintf(os.Stderr, "Argomenti:\n")
	fmt.Fprintf(os.Stderr, "  cartella_sorgente  Cartella contenente i file .json da validare\n")
	fmt.Fprintf(os.Stderr, "  cartella_errori    Cartella in cui spostare i file non validi\n\n")
	fmt.Fprintf(os.Stderr, "Configurazione (config.json):\n")
	fmt.Fprintf(os.Stderr, "  Sezione \"checkjson\" — search_pattern, buffer_size\n")
}

func main() {
	if len(os.Args) != 3 {
		mostraUso()
		os.Exit(1)
	}

	sourceDir := os.Args[1]
	errorDir := os.Args[2]

	if err := lib.VerificaCartella(sourceDir); err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}

	// Crea cartella errori se non esiste
	if err := os.MkdirAll(errorDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Errore creazione cartella errori: %v\n", err)
		os.Exit(1)
	}

	// Carica configurazione
	configGlobale, err := lib.CaricaConfigurazioneGlobale()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}
	config, err := lib.DecodificaSezione[ConfigCheckjson](configGlobale, "checkjson")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Avviso: %v — uso valori predefiniti\n", err)
		config = ConfigCheckjson{
			SearchPattern: `"Status":"valid"`,
			BufferSize:    200,
		}
	}

	inizio := time.Now()
	lib.StampaIntestazione(nomeTool, fmt.Sprintf("Sorgente: %s, Errori: %s", sourceDir, errorDir))
	fmt.Fprintf(os.Stderr, "Pattern: %s, Buffer: %d byte\n", config.SearchPattern, config.BufferSize)

	matches, err := filepath.Glob(filepath.Join(sourceDir, "*.json"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore ricerca file: %v\n", err)
		os.Exit(1)
	}
	if len(matches) == 0 {
		fmt.Fprintf(os.Stderr, "Nessun file .json trovato in %s\n", sourceDir)
		os.Exit(0)
	}

	buffer := make([]byte, config.BufferSize)
	searchPattern := []byte(config.SearchPattern)

	totalFiles := 0
	errorFiles := 0

	for _, match := range matches {
		totalFiles++
		file, err := os.Open(match)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  Errore apertura %s: %v\n", match, err)
			continue
		}
		n, _ := file.Read(buffer)
		file.Close()

		if !bytes.Contains(buffer[:n], searchPattern) {
			errorFiles++
			newPath := filepath.Join(errorDir, filepath.Base(match))
			if err := os.Rename(match, newPath); err != nil {
				fmt.Fprintf(os.Stderr, "  Errore spostamento %s: %v\n", match, err)
			}
		}
	}

	durata := time.Since(inizio)
	lib.StampaRiepilogoFinale(nomeTool, durata,
		fmt.Sprintf("File processati: %d", totalFiles),
		fmt.Sprintf("File con errore (spostati): %d", errorFiles),
		fmt.Sprintf("File validi: %d", totalFiles-errorFiles),
	)
}
