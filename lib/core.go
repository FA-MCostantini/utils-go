package lib

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Risultato di una singola occorrenza trovata
type Occorrenza struct {
	TermineCercato string
	FileContenente string
	NumeroRiga     int
	EstrattoCodice string
}

// Risultato aggregato per un singolo termine cercato
type RisultatoRicerca struct {
	Termine    string
	Occorrenze []Occorrenza
}

// Contenuto pre-caricato di un file
type ContenutoFile struct {
	Percorso string
	Righe    []string
}

// Numero massimo di goroutine concorrenti per operazioni I/O
var MaxWorkers = runtime.NumCPU() * 2

// FunzioneCerca definisce la logica di ricerca per un termine nei contenuti caricati.
// Ogni tool implementa la propria: substring match, word boundary, ecc.
type FunzioneCerca func(termine string, contenuti []ContenutoFile) []Occorrenza

// Regex per rimuovere sequenze di escape ANSI dal log
var regexANSI = regexp.MustCompile(`\x1b\[[0-9;?]*[a-zA-Z]`)

// VerificaFile controlla che il percorso esista e sia un file regolare
func VerificaFile(percorso string) error {
	info, err := os.Stat(percorso)
	if err != nil {
		return fmt.Errorf("file non accessibile: %w", err)
	}
	if info.IsDir() {
		return fmt.Errorf("'%s' è una cartella, non un file", percorso)
	}
	return nil
}

// ContaRigheFile conta le righe di un file con buffer da 1MB
func ContaRigheFile(percorso string) (int, error) {
	file, err := os.Open(percorso)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	contatore := 0
	buf := make([]byte, 1024*1024)
	for {
		n, err := file.Read(buf)
		for i := 0; i < n; i++ {
			if buf[i] == '\n' {
				contatore++
			}
		}
		if err != nil {
			break
		}
	}
	// Se il file non è vuoto e non termina con newline, conta l'ultima riga
	if contatore > 0 || fileNonVuoto(percorso) {
		// Verifica se l'ultimo byte è un newline
		file.Seek(-1, 2)
		ultimo := make([]byte, 1)
		n, _ := file.Read(ultimo)
		if n == 1 && ultimo[0] != '\n' {
			contatore++
		}
	}
	return contatore, nil
}

func fileNonVuoto(percorso string) bool {
	info, err := os.Stat(percorso)
	return err == nil && info.Size() > 0
}

// CreaWriterBufferizzato crea un file e un bufio.Writer con buffer 1MB
func CreaWriterBufferizzato(percorso string) (*os.File, *bufio.Writer, error) {
	file, err := os.Create(percorso)
	if err != nil {
		return nil, nil, fmt.Errorf("impossibile creare file '%s': %w", percorso, err)
	}
	writer := bufio.NewWriterSize(file, 1024*1024)
	return file, writer, nil
}

// ContaRigheFileVeloce conta le righe contando i '\n' con buffer da 1MB (senza seek finale)
func ContaRigheFileVeloce(percorso string) (int, error) {
	file, err := os.Open(percorso)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	contatore := 0
	buf := make([]byte, 1024*1024)
	for {
		n, err := file.Read(buf)
		contatore += bytes.Count(buf[:n], []byte{'\n'})
		if err != nil {
			break
		}
	}
	return contatore, nil
}

// StampaIntestazione stampa un header uniforme su stderr
func StampaIntestazione(nomeTool string, descrizione string) {
	fmt.Fprintf(os.Stderr, "=== %s ===\n", nomeTool)
	if descrizione != "" {
		fmt.Fprintf(os.Stderr, "%s\n", descrizione)
	}
}

// StampaRiepilogoFinale stampa un footer uniforme su stderr con durata
func StampaRiepilogoFinale(nomeTool string, durata time.Duration, dettagli ...string) {
	for _, d := range dettagli {
		fmt.Fprintf(os.Stderr, "%s\n", d)
	}
	fmt.Fprintf(os.Stderr, "=== %s completato in %s ===\n", nomeTool, durata.Round(time.Millisecond))
}

// VerificaCartella controlla che il percorso esista e sia una cartella
func VerificaCartella(percorso string) error {
	info, err := os.Stat(percorso)
	if err != nil {
		return fmt.Errorf("percorso non accessibile: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("'%s' non è una cartella", percorso)
	}
	return nil
}

// normalizzaPercorso converte un percorso in assoluto e pulito.
// Garantisce che percorsi come "./src", "src", "/home/user/src" producano lo stesso risultato.
func normalizzaPercorso(cartella string) (string, error) {
	assoluto, err := filepath.Abs(cartella)
	if err != nil {
		return "", fmt.Errorf("impossibile risolvere percorso '%s': %w", cartella, err)
	}
	return filepath.Clean(assoluto), nil
}

// LeggiPercorsiFile restituisce i percorsi assoluti dei file in una cartella.
// Se estensioni è specificato, filtra solo i file con quelle estensioni (es. ".php").
func LeggiPercorsiFile(cartella string, ricorsivo bool, estensioni ...string) ([]string, error) {
	cartellaAbs, err := normalizzaPercorso(cartella)
	if err != nil {
		return nil, err
	}
	filtro := creaFiltroEstensione(estensioni)

	if !ricorsivo {
		entries, err := os.ReadDir(cartellaAbs)
		if err != nil {
			return nil, err
		}
		var percorsi []string
		for _, entry := range entries {
			if !entry.IsDir() && filtro(entry.Name()) {
				percorsi = append(percorsi, filepath.Join(cartellaAbs, entry.Name()))
			}
		}
		return percorsi, nil
	}

	var percorsi []string
	err = filepath.WalkDir(cartellaAbs, func(percorso string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && filtro(d.Name()) {
			percorsi = append(percorsi, percorso)
		}
		return nil
	})
	return percorsi, err
}

// LeggiPercorsiFileFiltrati è come LeggiPercorsiFile ma permette di escludere cartelle per nome.
// Le esclusioni sono nomi di cartella (es. "vendor", "var"), non percorsi completi.
// I percorsi restituiti sono sempre assoluti.
func LeggiPercorsiFileFiltrati(cartella string, ricorsivo bool, estensioni []string, esclusioni []string) ([]string, error) {
	cartellaAbs, err := normalizzaPercorso(cartella)
	if err != nil {
		return nil, err
	}
	filtro := creaFiltroEstensione(estensioni)
	escludi := creaFiltroEsclusione(esclusioni)

	if !ricorsivo {
		entries, err := os.ReadDir(cartellaAbs)
		if err != nil {
			return nil, err
		}
		var percorsi []string
		for _, entry := range entries {
			if !entry.IsDir() && filtro(entry.Name()) {
				percorsi = append(percorsi, filepath.Join(cartellaAbs, entry.Name()))
			}
		}
		return percorsi, nil
	}

	var percorsi []string
	err = filepath.WalkDir(cartellaAbs, func(percorso string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && escludi(d.Name()) {
			return filepath.SkipDir
		}
		if !d.IsDir() && filtro(d.Name()) {
			percorsi = append(percorsi, percorso)
		}
		return nil
	})
	return percorsi, err
}

func creaFiltroEsclusione(esclusioni []string) func(string) bool {
	if len(esclusioni) == 0 {
		return func(string) bool { return false }
	}
	set := make(map[string]struct{}, len(esclusioni))
	for _, e := range esclusioni {
		set[e] = struct{}{}
	}
	return func(nome string) bool {
		_, ok := set[nome]
		return ok
	}
}

func creaFiltroEstensione(estensioni []string) func(string) bool {
	if len(estensioni) == 0 {
		return func(string) bool { return true }
	}
	set := make(map[string]struct{}, len(estensioni))
	for _, e := range estensioni {
		set[strings.ToLower(e)] = struct{}{}
	}
	return func(nome string) bool {
		_, ok := set[strings.ToLower(filepath.Ext(nome))]
		return ok
	}
}

// PrecaricaContenuti carica in memoria il contenuto di tutti i file usando un worker pool
func PrecaricaContenuti(percorsi []string) []ContenutoFile {
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		semaf = make(chan struct{}, MaxWorkers)
	)

	contenuti := make([]ContenutoFile, 0, len(percorsi))

	for _, percorso := range percorsi {
		wg.Add(1)
		semaf <- struct{}{}

		go func(p string) {
			defer wg.Done()
			defer func() { <-semaf }()

			righe, err := LeggiRigheFile(p)
			if err != nil {
				return
			}

			mu.Lock()
			contenuti = append(contenuti, ContenutoFile{Percorso: p, Righe: righe})
			mu.Unlock()
		}(percorso)
	}

	wg.Wait()
	return contenuti
}

// LeggiRigheFile legge tutte le righe di un file con buffer da 1MB
func LeggiRigheFile(percorso string) ([]string, error) {
	file, err := os.Open(percorso)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var righe []string
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	for scanner.Scan() {
		righe = append(righe, scanner.Text())
	}
	return righe, scanner.Err()
}

// CercaConWorkerPool distribuisce la ricerca tra N worker fissi.
// La funzione di ricerca è iniettata per permettere logiche diverse tra i tool.
func CercaConWorkerPool(termini []string, contenuti []ContenutoFile, cerca FunzioneCerca) []RisultatoRicerca {
	lavori := make(chan string, len(termini))
	canaleRisultati := make(chan RisultatoRicerca, len(termini))

	var wg sync.WaitGroup
	numWorker := MaxWorkers
	if len(termini) < numWorker {
		numWorker = len(termini)
	}

	for w := 0; w < numWorker; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for termine := range lavori {
				occorrenze := cerca(termine, contenuti)
				canaleRisultati <- RisultatoRicerca{
					Termine:    termine,
					Occorrenze: occorrenze,
				}
			}
		}()
	}

	for _, termine := range termini {
		lavori <- termine
	}
	close(lavori)

	go func() {
		wg.Wait()
		close(canaleRisultati)
	}()

	risultati := make([]RisultatoRicerca, 0, len(termini))
	for r := range canaleRisultati {
		risultati = append(risultati, r)
	}
	return risultati
}

// EstraiContesto estrae le righe circostanti a un match con raggio configurabile.
// La riga corrente è marcata con "> ", le altre con spazi.
func EstraiContesto(righe []string, indiceCorrente int, raggio int) string {
	inizio := indiceCorrente - raggio
	if inizio < 0 {
		inizio = 0
	}
	fine := indiceCorrente + raggio + 1
	if fine > len(righe) {
		fine = len(righe)
	}

	var builder strings.Builder
	for i := inizio; i < fine; i++ {
		marcatore := "  "
		if i == indiceCorrente {
			marcatore = "> "
		}
		fmt.Fprintf(&builder, "  %s%4d | %s\n", marcatore, i+1, righe[i])
	}
	return builder.String()
}

// ContaRisultati restituisce il numero di trovati, non trovati e occorrenze totali
func ContaRisultati(risultati []RisultatoRicerca) (trovati int, nonTrovati int, totaleOccorrenze int) {
	for _, r := range risultati {
		if len(r.Occorrenze) > 0 {
			trovati++
			totaleOccorrenze += len(r.Occorrenze)
		} else {
			nonTrovati++
		}
	}
	return
}

// SalvaLog salva le sezioni fornite in un file di log con timestamp.
// Rimuove automaticamente le sequenze di escape ANSI.
func SalvaLog(nomeFile string, sezioni ...string) error {
	file, err := os.Create(nomeFile)
	if err != nil {
		return fmt.Errorf("impossibile creare file di log: %w", err)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	fmt.Fprintf(writer, "Data: %s\n\n", time.Now().Format("2006-01-02 15:04:05"))
	for _, sezione := range sezioni {
		pulita := regexANSI.ReplaceAllString(sezione, "")
		writer.WriteString(pulita)
	}
	return writer.Flush()
}
