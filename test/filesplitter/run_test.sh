#!/bin/bash
set -e
cd "$(dirname "$0")/../.."

./build filesplitter

TMPDIR=$(mktemp -d)
cp test/filesplitter/input/test.txt "$TMPDIR/"
bin/filesplitter "$TMPDIR/test.txt"

# Verifica che i file di output per i tipi 000, 250, 999 esistano e abbiano 1 riga ciascuno
for tipo in 000 250 999; do
    FILE="$TMPDIR/test.$tipo.csv"
    if [ ! -f "$FILE" ]; then
        echo "FALLITO: $FILE non trovato"
        rm -rf "$TMPDIR"
        exit 1
    fi
    LINES=$(wc -l < "$FILE" | tr -d ' ')
    if [ "$LINES" -ne 1 ]; then
        echo "FALLITO: $FILE ha $LINES righe, attesa 1"
        rm -rf "$TMPDIR"
        exit 1
    fi
done

echo "filesplitter: OK"
rm -rf "$TMPDIR"
