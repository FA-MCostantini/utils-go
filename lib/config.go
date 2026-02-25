package lib

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// ConfigGlobal — struttura per la sezione "global"
type ConfigGlobal struct {
	BufferSize int `json:"buffer_size"`
}

// PercorsoConfig restituisce il percorso di config.json accanto all'eseguibile
func PercorsoConfig() string {
	eseguibile, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore: impossibile determinare la cartella dell'eseguibile: %v\n", err)
		os.Exit(1)
	}
	return filepath.Join(filepath.Dir(eseguibile), "config.json")
}

// CaricaConfigurazioneGlobale legge config.json e restituisce la mappa raw delle sezioni
func CaricaConfigurazioneGlobale() (map[string]json.RawMessage, error) {
	percorso := PercorsoConfig()

	dati, err := os.ReadFile(percorso)
	if err != nil {
		return nil, fmt.Errorf("errore lettura %s: %w", percorso, err)
	}

	var config map[string]json.RawMessage
	if err := json.Unmarshal(dati, &config); err != nil {
		return nil, fmt.Errorf("errore parsing %s: %w", percorso, err)
	}

	return config, nil
}

// DecodificaSezione decodifica una sezione specifica del config in una struct
func DecodificaSezione[T any](config map[string]json.RawMessage, sezione string) (T, error) {
	var risultato T

	raw, ok := config[sezione]
	if !ok {
		return risultato, fmt.Errorf("sezione %q non trovata in config.json", sezione)
	}

	if err := json.Unmarshal(raw, &risultato); err != nil {
		return risultato, fmt.Errorf("errore decodifica sezione %q: %w", sezione, err)
	}

	return risultato, nil
}
