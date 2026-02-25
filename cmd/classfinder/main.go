package main

import (
	"fmt"
	"os"
	"refactools/lib"
	"regexp"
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

// ConfigClassfinder — sezione "classfinder" del config.json
type ConfigClassfinder struct {
	Exclude []string `json:"exclude"`
}

// SimboloPHP rappresenta una dichiarazione di classe, interfaccia o enum trovata nel sorgente
type SimboloPHP struct {
	Nome              string // "MioServizio"
	Tipo              string // "class", "interface", "enum"
	FileDichiarazione string // percorso completo del file che lo dichiara
	RigaDichiarazione int    // riga della dichiarazione
}

// Cattura dichiarazioni PHP: [abstract|final|readonly] class|interface|enum NomeSimbolo
var regexDichiarazione = regexp.MustCompile(
	`(?:abstract\s+|final\s+|readonly\s+)*\b(class|interface|enum)\s+([A-Za-z_]\w*)`,
)

func mostraUso() {
	fmt.Fprintf(os.Stderr, "Uso: %s [-st] <cartella_sorgente> <cartella_ricerca>\n\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "Opzioni (combinabili, es. -st):\n")
	fmt.Fprintf(os.Stderr, "  -s  Leggi ricorsivamente le sottocartelle della sorgente\n")
	fmt.Fprintf(os.Stderr, "  -t  Leggi ricorsivamente le sottocartelle della ricerca\n\n")
	fmt.Fprintf(os.Stderr, "Argomenti:\n")
	fmt.Fprintf(os.Stderr, "  cartella_sorgente  Contiene i file .php da cui estrarre classi/interfacce/enum\n")
	fmt.Fprintf(os.Stderr, "  cartella_ricerca   Progetto completo in cui cercare gli utilizzi\n\n")
	fmt.Fprintf(os.Stderr, "Senza flag -s/-t la scansione è solo al primo livello della cartella.\n\n")
	fmt.Fprintf(os.Stderr, "Configurazione (config.json):\n")
	fmt.Fprintf(os.Stderr, "  Sezione \"classfinder\" — lista cartelle da escludere dalla scansione.\n")
	fmt.Fprintf(os.Stderr, "  Formato: {\"classfinder\":{\"exclude\":[\"vendor\",\"var\",\"cache\"]}}\n\n")
	fmt.Fprintf(os.Stderr, "Il file in cui un simbolo è dichiarato viene automaticamente escluso dalla ricerca.\n\n")
	fmt.Fprintf(os.Stderr, "Pattern di utilizzo rilevati:\n")
	fmt.Fprintf(os.Stderr, "  new NomeClasse         — istanziazione\n")
	fmt.Fprintf(os.Stderr, "  extends NomeClasse      — ereditarietà\n")
	fmt.Fprintf(os.Stderr, "  implements NomeClasse   — implementazione interfaccia\n")
	fmt.Fprintf(os.Stderr, "  NomeClasse::            — chiamata statica\n")
	fmt.Fprintf(os.Stderr, "  use NomeClasse          — trait / import\n")
	fmt.Fprintf(os.Stderr, "  instanceof NomeClasse   — type check\n")
	fmt.Fprintf(os.Stderr, "  type hint, return type  — qualsiasi riferimento come parola intera\n")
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

	// Carica config.json con namespace
	configGlobale, err := lib.CaricaConfigurazioneGlobale()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}
	config, err := lib.DecodificaSezione[ConfigClassfinder](configGlobale, "classfinder")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Avviso: %v — uso configurazione vuota\n", err)
		config = ConfigClassfinder{}
	}

	if err := lib.VerificaCartella(cartellaSorgente); err != nil {
		fmt.Fprintf(os.Stderr, "Errore cartella sorgente: %v\n", err)
		os.Exit(1)
	}
	if err := lib.VerificaCartella(cartellaRicerca); err != nil {
		fmt.Fprintf(os.Stderr, "Errore cartella ricerca: %v\n", err)
		os.Exit(1)
	}

	if len(config.Exclude) > 0 {
		fmt.Fprintf(os.Stderr, "Cartelle escluse: %s\n", strings.Join(config.Exclude, ", "))
	}

	inizio := time.Now()

	// STEP 1: Leggi i file .php dalla cartella sorgente
	percorsiSorgente, err := lib.LeggiPercorsiFileFiltrati(cartellaSorgente, opt.RicorsivoSorgente, []string{".php"}, config.Exclude)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore lettura cartella sorgente: %v\n", err)
		os.Exit(1)
	}
	if len(percorsiSorgente) == 0 {
		fmt.Println("Nessun file .php trovato nella cartella sorgente.")
		os.Exit(0)
	}
	modalitaSorgente := "solo primo livello"
	if opt.RicorsivoSorgente {
		modalitaSorgente = "ricorsivo"
	}
	fmt.Fprintf(os.Stderr, "File .php sorgente: %d (%s)\n", len(percorsiSorgente), modalitaSorgente)

	// STEP 2: Pre-carica i file sorgente ed estrai le dichiarazioni
	contenutiFonte := lib.PrecaricaContenuti(percorsiSorgente)
	simboli := estraiDichiarazioni(contenutiFonte)
	if len(simboli) == 0 {
		fmt.Println("Nessuna classe, interfaccia o enum trovata nella sorgente.")
		os.Exit(0)
	}
	conteggiPerTipo := contaPerTipo(simboli)
	fmt.Fprintf(os.Stderr, "Simboli trovati: %d (%d classi, %d interfacce, %d enum)\n",
		len(simboli), conteggiPerTipo["class"], conteggiPerTipo["interface"], conteggiPerTipo["enum"])

	// STEP 3: Leggi TUTTI i file dalla cartella di ricerca.
	// Nessun filtro su estensione: le classi possono essere citate in .sql, .yaml, .xml, .js, ecc.
	percorsiRicerca, err := lib.LeggiPercorsiFileFiltrati(cartellaRicerca, opt.RicorsivoRicerca, nil, config.Exclude)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore lettura cartella ricerca: %v\n", err)
		os.Exit(1)
	}
	if len(percorsiRicerca) == 0 {
		fmt.Println("Nessun file trovato nella cartella di ricerca.")
		os.Exit(0)
	}
	modalitaRicerca := "solo primo livello"
	if opt.RicorsivoRicerca {
		modalitaRicerca = "ricorsivo"
	}
	fmt.Fprintf(os.Stderr, "File ricerca: %d (%s)\n", len(percorsiRicerca), modalitaRicerca)
	fmt.Fprintf(os.Stderr, "Worker paralleli: %d\n", lib.MaxWorkers)

	// STEP 4: Pre-carica tutti i file target in memoria
	contenutiRicerca := lib.PrecaricaContenuti(percorsiRicerca)
	fmt.Fprintf(os.Stderr, "File caricati in memoria: %d\n", len(contenutiRicerca))

	// STEP 5: Costruisci mappa simbolo → file dichiarazione per escluderlo dalla ricerca
	mappaEsclusioni := costruisciMappaEsclusioni(simboli)

	// STEP 6: Ricerca parallela — per ogni simbolo cerca utilizzi in tutto il progetto,
	//         escludendo il file in cui il simbolo è dichiarato
	nomiSimboli := estraiNomiSimboli(simboli)
	cercaUtilizzo := creaFunzioneCercaUtilizzo(mappaEsclusioni)
	risultati := lib.CercaConWorkerPool(nomiSimboli, contenutiRicerca, cercaUtilizzo)

	// STEP 7: Ordina per nome simbolo
	sort.Slice(risultati, func(i, j int) bool {
		return risultati[i].Termine < risultati[j].Termine
	})

	durata := time.Since(inizio)

	// STEP 8: Output — schermo solo riepilogo, log solo occorrenze trovate + comando rimozione
	mappaSimboliInfo := costruisciMappaInfo(simboli)
	riepilogoSchermo := generaRiepilogo(risultati, durata, conteggiPerTipo)
	dettaglioLog := generaDettaglioLog(risultati, mappaSimboliInfo)
	comandoRimozione := generaComandoRimozione(risultati, mappaSimboliInfo)

	fmt.Print(riepilogoSchermo)

	nomeLog := fmt.Sprintf("classfinder_%s.log", time.Now().Format("20060102_150405"))
	if err := lib.SalvaLog(nomeLog, dettaglioLog, comandoRimozione); err != nil {
		fmt.Fprintf(os.Stderr, "Errore salvataggio log: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("\nLog salvato in: %s\n", nomeLog)
}

// estraiDichiarazioni scansiona i file sorgente pre-caricati ed estrae le dichiarazioni PHP.
// Ignora le righe che sono commenti (// # /* */) per evitare falsi positivi.
func estraiDichiarazioni(contenuti []lib.ContenutoFile) []SimboloPHP {
	var simboli []SimboloPHP
	nomiVisti := make(map[string]struct{})

	for _, contenuto := range contenuti {
		dentroCommentoBlocco := false

		for indice, riga := range contenuto.Righe {
			dentroCommentoBlocco = aggiornaStatoCommento(riga, dentroCommentoBlocco)
			if dentroCommentoBlocco || isRigaCommento(riga) {
				continue
			}

			// Rimuovi la parte commentata inline prima di cercare dichiarazioni
			rigaPulita := rimuoviCommentoInline(riga)

			matches := regexDichiarazione.FindAllStringSubmatch(rigaPulita, -1)
			for _, match := range matches {
				tipo := match[1] // class, interface, enum
				nome := match[2] // NomeSimbolo

				// Evita duplicati: se la stessa classe è dichiarata in più file,
				// teniamo solo la prima occorrenza
				if _, visto := nomiVisti[nome]; visto {
					continue
				}
				nomiVisti[nome] = struct{}{}

				simboli = append(simboli, SimboloPHP{
					Nome:              nome,
					Tipo:              tipo,
					FileDichiarazione: contenuto.Percorso,
					RigaDichiarazione: indice + 1,
				})
			}
		}
	}
	return simboli
}

func contaPerTipo(simboli []SimboloPHP) map[string]int {
	conteggi := map[string]int{"class": 0, "interface": 0, "enum": 0}
	for _, s := range simboli {
		conteggi[s.Tipo]++
	}
	return conteggi
}

// costruisciMappaEsclusioni associa ogni nome simbolo al file in cui è dichiarato
func costruisciMappaEsclusioni(simboli []SimboloPHP) map[string]string {
	mappa := make(map[string]string, len(simboli))
	for _, s := range simboli {
		mappa[s.Nome] = s.FileDichiarazione
	}
	return mappa
}

func estraiNomiSimboli(simboli []SimboloPHP) []string {
	nomi := make([]string, 0, len(simboli))
	for _, s := range simboli {
		nomi = append(nomi, s.Nome)
	}
	return nomi
}

// creaFunzioneCercaUtilizzo restituisce una FunzioneCerca che:
// 1. Esclude il file in cui il simbolo è dichiarato
// 2. Ignora righe di commento (// # /* */)
// 3. Cerca il nome come parola intera (word boundary) per evitare falsi positivi
func creaFunzioneCercaUtilizzo(esclusioni map[string]string) lib.FunzioneCerca {
	return func(nomeSimbolo string, contenuti []lib.ContenutoFile) []lib.Occorrenza {
		fileDichiarazione := esclusioni[nomeSimbolo]
		simboloLower := strings.ToLower(nomeSimbolo)
		var occorrenze []lib.Occorrenza

		for _, contenuto := range contenuti {
			if contenuto.Percorso == fileDichiarazione {
				continue
			}

			dentroCommentoBlocco := false

			for indice, riga := range contenuto.Righe {
				dentroCommentoBlocco = aggiornaStatoCommento(riga, dentroCommentoBlocco)
				if dentroCommentoBlocco || isRigaCommento(riga) {
					continue
				}

				rigaPulita := rimuoviCommentoInline(riga)

				if contieneParolaIntera(strings.ToLower(rigaPulita), simboloLower) {
					estratto := lib.EstraiContesto(contenuto.Righe, indice, 1)
					occorrenze = append(occorrenze, lib.Occorrenza{
						TermineCercato: nomeSimbolo,
						FileContenente: contenuto.Percorso,
						NumeroRiga:     indice + 1,
						EstrattoCodice: estratto,
					})
				}
			}
		}
		return occorrenze
	}
}

// contieneParolaIntera verifica che la parola appaia come token isolato nella riga.
// Controlla i confini: il carattere prima e dopo non deve essere alfanumerico o underscore.
// Copre tutti i pattern PHP: new Classe, extends Classe, Classe::metodo(), $var instanceof Classe, ecc.
func contieneParolaIntera(riga string, parola string) bool {
	lunghezzaParola := len(parola)
	lunghezzaRiga := len(riga)
	indice := 0

	for {
		posizione := strings.Index(riga[indice:], parola)
		if posizione == -1 {
			return false
		}
		posizione += indice

		inizioOK := posizione == 0 || !isCarattereParola(riga[posizione-1])
		finePos := posizione + lunghezzaParola
		fineOK := finePos >= lunghezzaRiga || !isCarattereParola(riga[finePos])

		if inizioOK && fineOK {
			return true
		}

		indice = posizione + lunghezzaParola
		if indice >= lunghezzaRiga {
			return false
		}
	}
}

func isCarattereParola(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
}

// isRigaCommento verifica se la riga (trimmed) inizia con // o #
func isRigaCommento(riga string) bool {
	trimmed := strings.TrimSpace(riga)
	return strings.HasPrefix(trimmed, "//") ||
		strings.HasPrefix(trimmed, "#") ||
		strings.HasPrefix(trimmed, "*") ||
		strings.HasPrefix(trimmed, "/**")
}

// aggiornaStatoCommento traccia i blocchi /* ... */ multilinea.
// Restituisce true se dopo questa riga siamo ancora dentro un commento blocco.
func aggiornaStatoCommento(riga string, dentroCommento bool) bool {
	if dentroCommento {
		if strings.Contains(riga, "*/") {
			return false
		}
		return true
	}
	// Non siamo dentro un commento — verifica se ne apriamo uno
	posApertura := strings.Index(riga, "/*")
	if posApertura == -1 {
		return false
	}
	// Verifica se si chiude sulla stessa riga
	posChiusura := strings.Index(riga[posApertura+2:], "*/")
	if posChiusura != -1 {
		return false // Aperto e chiuso sulla stessa riga
	}
	return true
}

// rimuoviCommentoInline rimuove la parte dopo // o # da una riga di codice,
// e rimuove i blocchi /* ... */ inline.
func rimuoviCommentoInline(riga string) string {
	// Rimuovi blocchi /* ... */ inline
	risultato := riga
	for {
		posApertura := strings.Index(risultato, "/*")
		if posApertura == -1 {
			break
		}
		posChiusura := strings.Index(risultato[posApertura+2:], "*/")
		if posChiusura == -1 {
			// Blocco non chiuso su questa riga — tronca da qui
			risultato = risultato[:posApertura]
			break
		}
		// Rimuovi il blocco inline
		risultato = risultato[:posApertura] + risultato[posApertura+2+posChiusura+2:]
	}

	// Rimuovi commenti // e # (fuori da stringhe — approccio pragmatico)
	for _, marcatore := range []string{"//", "#"} {
		if pos := strings.Index(risultato, marcatore); pos != -1 {
			risultato = risultato[:pos]
		}
	}

	return risultato
}

// costruisciMappaInfo associa ogni nome simbolo al suo SimboloPHP per accesso rapido nell'output
func costruisciMappaInfo(simboli []SimboloPHP) map[string]SimboloPHP {
	mappa := make(map[string]SimboloPHP, len(simboli))
	for _, s := range simboli {
		mappa[s.Nome] = s
	}
	return mappa
}

func generaComandoRimozione(risultati []lib.RisultatoRicerca, info map[string]SimboloPHP) string {
	// Mappa file → conteggio simboli totali e simboli non utilizzati
	totalePerFile := make(map[string]int)
	nonUsatiPerFile := make(map[string]int)

	for _, r := range risultati {
		simbolo := info[r.Termine]
		totalePerFile[simbolo.FileDichiarazione]++
		if len(r.Occorrenze) == 0 {
			nonUsatiPerFile[simbolo.FileDichiarazione]++
		}
	}

	// Un file è rimovibile solo se TUTTI i suoi simboli sono non utilizzati
	var rimovibili []string
	for file, totale := range totalePerFile {
		if nonUsatiPerFile[file] == totale {
			rimovibili = append(rimovibili, file)
		}
	}

	if len(rimovibili) == 0 {
		return "\nTutti i file contengono almeno un simbolo utilizzato — nessun file da rimuovere.\n"
	}

	sort.Strings(rimovibili)

	var builder strings.Builder
	fmt.Fprintf(&builder, "\n# Comando per rimuovere i %d file con soli simboli non utilizzati:\nrm -v \\\n", len(rimovibili))
	for i, f := range rimovibili {
		if i < len(rimovibili)-1 {
			fmt.Fprintf(&builder, "  %q \\\n", f)
		} else {
			fmt.Fprintf(&builder, "  %q\n", f)
		}
	}
	return builder.String()
}

// generaRiepilogo produce l'output per lo schermo: solo il riepilogo numerico
func generaRiepilogo(risultati []lib.RisultatoRicerca, durata time.Duration, conteggiTipo map[string]int) string {
	utilizzati, nonUtilizzati, totaleOccorrenze := lib.ContaRisultati(risultati)

	var builder strings.Builder
	separatore := strings.Repeat("=", 100) + "\n"

	builder.WriteString("\n" + separatore)
	builder.WriteString("  RIEPILOGO ANALISI CLASSI PHP\n")
	builder.WriteString(separatore)
	fmt.Fprintf(&builder, "  Utilizzati: %d, Non utilizzati: %d (su %d totali) — %d occorrenze trovate\n",
		utilizzati, nonUtilizzati, utilizzati+nonUtilizzati, totaleOccorrenze)
	fmt.Fprintf(&builder, "  Simboli: %d classi, %d interfacce, %d enum\n",
		conteggiTipo["class"], conteggiTipo["interface"], conteggiTipo["enum"])
	fmt.Fprintf(&builder, "  Tempo di esecuzione: %s\n", durata.Round(time.Millisecond))
	builder.WriteString(separatore)

	return builder.String()
}

// generaDettaglioLog produce l'output per il log: solo i simboli con occorrenze trovate
func generaDettaglioLog(risultati []lib.RisultatoRicerca, info map[string]SimboloPHP) string {
	var builder strings.Builder
	separatore := strings.Repeat("=", 100) + "\n"

	builder.WriteString(separatore)
	builder.WriteString("  DETTAGLIO OCCORRENZE TROVATE\n")
	builder.WriteString(separatore)

	for _, r := range risultati {
		if len(r.Occorrenze) == 0 {
			continue
		}

		simbolo := info[r.Termine]
		fmt.Fprintf(&builder, "\n  [UTILIZZATA] %s (%s) — dichiarata in %s:%d — %d occorrenza/e\n",
			r.Termine, simbolo.Tipo, simbolo.FileDichiarazione, simbolo.RigaDichiarazione, len(r.Occorrenze))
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

