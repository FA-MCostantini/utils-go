package main

import (
	"refactools/lib"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Opzioni CLI
type Opzioni struct {
	RicorsivoSorgente bool // -s
	RicorsivoRicerca  bool // -t
	CartellaSorgente  string
	CartellaRicerca   string
}

func mostraUso() {
	fmt.Fprintf(os.Stderr, "Uso: %s [-st] <cartella_sorgente> <cartella_ricerca>\n\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "Opzioni (combinabili, es. -st):\n")
	fmt.Fprintf(os.Stderr, "  -s  Leggi ricorsivamente le sottocartelle della sorgente\n")
	fmt.Fprintf(os.Stderr, "  -t  Leggi ricorsivamente le sottocartelle della ricerca\n\n")
	fmt.Fprintf(os.Stderr, "Argomenti:\n")
	fmt.Fprintf(os.Stderr, "  cartella_sorgente  Contiene i file (es. script ajax) i cui nomi verranno cercati\n")
	fmt.Fprintf(os.Stderr, "  cartella_ricerca   Contiene i file (es. controller) in cui cercare le occorrenze\n")
}

func parsaOpzioni(args []string) (Opzioni, error) {
	var opt Opzioni
	var posizionali []string

	for _, arg := range args {
		if len(arg) > 1 && arg[0] == '-' && arg[1] != '-' {
			for _, flag := range arg[1:] {
				switch flag {
				case 's':
					opt.RicorsivoSorgente = true
				case 't':
					opt.RicorsivoRicerca = true
				default:
					return opt, fmt.Errorf("opzione sconosciuta: -%c", flag)
				}
			}
		} else {
			posizionali = append(posizionali, arg)
		}
	}

	if len(posizionali) < 2 {
		return opt, fmt.Errorf("servono 2 cartelle, ricevute %d", len(posizionali))
	}
	opt.CartellaSorgente = posizionali[0]
	opt.CartellaRicerca = posizionali[1]
	return opt, nil
}

func main() {
	if len(os.Args) < 3 {
		mostraUso()
		os.Exit(1)
	}

	opt, err := parsaOpzioni(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n\n", err)
		mostraUso()
		os.Exit(1)
	}

	cartellaSorgente := opt.CartellaSorgente
	cartellaRicerca := opt.CartellaRicerca

	if err := lib.VerificaCartella(cartellaSorgente); err != nil {
		fmt.Fprintf(os.Stderr, "Errore cartella sorgente: %v\n", err)
		os.Exit(1)
	}
	if err := lib.VerificaCartella(cartellaRicerca); err != nil {
		fmt.Fprintf(os.Stderr, "Errore cartella ricerca: %v\n", err)
		os.Exit(1)
	}

	inizio := time.Now()

	// STEP 1: Leggi i nomi dei file dalla cartella sorgente
	percorsiSorgente, err := lib.LeggiPercorsiFile(cartellaSorgente, opt.RicorsivoSorgente)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore lettura cartella sorgente: %v\n", err)
		os.Exit(1)
	}
	nomiFile := estraiNomiBase(percorsiSorgente)
	if len(nomiFile) == 0 {
		fmt.Println("Nessun file trovato nella cartella sorgente.")
		os.Exit(0)
	}
	modalitaSorgente := "solo primo livello"
	if opt.RicorsivoSorgente {
		modalitaSorgente = "ricorsivo"
	}
	fmt.Fprintf(os.Stderr, "File da cercare: %d (%s)\n", len(nomiFile), modalitaSorgente)

	// STEP 2: Leggi la lista dei file nella cartella di ricerca
	fileRicerca, err := lib.LeggiPercorsiFile(cartellaRicerca, opt.RicorsivoRicerca)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore lettura cartella ricerca: %v\n", err)
		os.Exit(1)
	}
	if len(fileRicerca) == 0 {
		fmt.Println("Nessun file trovato nella cartella di ricerca.")
		os.Exit(0)
	}
	modalitaRicerca := "solo primo livello"
	if opt.RicorsivoRicerca {
		modalitaRicerca = "ricorsivo"
	}
	fmt.Fprintf(os.Stderr, "File in cui cercare: %d (%s)\n", len(fileRicerca), modalitaRicerca)
	fmt.Fprintf(os.Stderr, "Worker paralleli: %d\n", lib.MaxWorkers)

	// STEP 3: Pre-carica i file target con worker pool
	contenuti := lib.PrecaricaContenuti(fileRicerca)
	fmt.Fprintf(os.Stderr, "File caricati in memoria: %d\n", len(contenuti))

	// STEP 4: Ricerca parallela con worker pool
	risultati := lib.CercaConWorkerPool(nomiFile, contenuti, cercaNomeInFile)

	// STEP 5: Ordina per nome file
	sort.Slice(risultati, func(i, j int) bool {
		return risultati[i].Termine < risultati[j].Termine
	})

	durata := time.Since(inizio)

	// STEP 6: Output — schermo solo riepilogo, log solo occorrenze trovate + comando rimozione
	riepilogoSchermo := generaRiepilogo(risultati, durata)
	dettaglioLog := generaDettaglioLog(risultati)
	comandoRimozione := generaComandoRimozione(risultati, cartellaSorgente)

	fmt.Print(riepilogoSchermo)

	nomeLog := fmt.Sprintf("filefinder_%s.log", time.Now().Format("20060102_150405"))
	if err := lib.SalvaLog(nomeLog, dettaglioLog, comandoRimozione); err != nil {
		fmt.Fprintf(os.Stderr, "Errore salvataggio log: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("\nLog salvato in: %s\n", nomeLog)
}

func estraiNomiBase(percorsi []string) []string {
	nomi := make([]string, 0, len(percorsi))
	for _, p := range percorsi {
		nomi = append(nomi, filepath.Base(p))
	}
	return nomi
}

// cercaNomeInFile cerca un nome file come sottostringa in tutti i contenuti caricati (case insensitive)
func cercaNomeInFile(nomeCercato string, contenuti []lib.ContenutoFile) []lib.Occorrenza {
	nomeLower := strings.ToLower(nomeCercato)
	var occorrenze []lib.Occorrenza

	for _, contenuto := range contenuti {
		for indice, riga := range contenuto.Righe {
			if strings.Contains(strings.ToLower(riga), nomeLower) {
				estratto := lib.EstraiContesto(contenuto.Righe, indice, 1)
				occorrenze = append(occorrenze, lib.Occorrenza{
					TermineCercato: nomeCercato,
					FileContenente: contenuto.Percorso,
					NumeroRiga:     indice + 1,
					EstrattoCodice: estratto,
				})
			}
		}
	}
	return occorrenze
}

// generaRiepilogo produce l'output per lo schermo: solo il riepilogo numerico
func generaRiepilogo(risultati []lib.RisultatoRicerca, durata time.Duration) string {
	trovati, nonTrovati, totaleOccorrenze := lib.ContaRisultati(risultati)

	var builder strings.Builder
	separatore := strings.Repeat("=", 100) + "\n"

	builder.WriteString("\n" + separatore)
	builder.WriteString("  RIEPILOGO RICERCA FILE\n")
	builder.WriteString(separatore)
	fmt.Fprintf(&builder, "  Referenziati: %d, Non referenziati: %d (su %d totali) — %d occorrenze trovate\n",
		trovati, nonTrovati, trovati+nonTrovati, totaleOccorrenze)
	fmt.Fprintf(&builder, "  Tempo di esecuzione: %s\n", durata.Round(time.Millisecond))
	builder.WriteString(separatore)

	return builder.String()
}

// generaDettaglioLog produce l'output per il log: solo i file con occorrenze trovate
func generaDettaglioLog(risultati []lib.RisultatoRicerca) string {
	var builder strings.Builder
	separatore := strings.Repeat("=", 100) + "\n"

	builder.WriteString(separatore)
	builder.WriteString("  DETTAGLIO OCCORRENZE TROVATE\n")
	builder.WriteString(separatore)

	for _, r := range risultati {
		if len(r.Occorrenze) == 0 {
			continue
		}

		fmt.Fprintf(&builder, "\n  [TROVATO] %s — %d occorrenza/e\n", r.Termine, len(r.Occorrenze))
		builder.WriteString(strings.Repeat("-", 80) + "\n")

		for i, occ := range r.Occorrenze {
			fmt.Fprintf(&builder, "  #%d  File: %s  (riga %d)\n", i+1, occ.FileContenente, occ.NumeroRiga)
			builder.WriteString(occ.EstrattoCodice)
			if i < len(r.Occorrenze)-1 {
				builder.WriteString("\n")
			}
		}
	}

	builder.WriteString("\n")
	return builder.String()
}

func generaComandoRimozione(risultati []lib.RisultatoRicerca, cartellaSorgente string) string {
	var fileNonTrovati []string
	for _, r := range risultati {
		if len(r.Occorrenze) == 0 {
			percorso := filepath.Join(cartellaSorgente, r.Termine)
			fileNonTrovati = append(fileNonTrovati, percorso)
		}
	}

	if len(fileNonTrovati) == 0 {
		return "\nTutti i file sono referenziati — nessun file da rimuovere.\n"
	}

	sort.Strings(fileNonTrovati)

	var builder strings.Builder
	fmt.Fprintf(&builder, "\n# Comando per rimuovere i %d file non referenziati:\nrm -v \\\n", len(fileNonTrovati))
	for i, f := range fileNonTrovati {
		if i < len(fileNonTrovati)-1 {
			fmt.Fprintf(&builder, "  %q \\\n", f)
		} else {
			fmt.Fprintf(&builder, "  %q\n", f)
		}
	}
	return builder.String()
}
