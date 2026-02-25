#!/bin/bash
set -e
cd "$(dirname "$0")/../.."

./build fileunsplitter

TMPDIR=$(mktemp -d)

# Crea file CSV splittati simulati
echo "AAA;BBB;CCC" > "$TMPDIR/data.000.csv"
echo "DDD;EEE;FFF" > "$TMPDIR/data.001.csv"

bin/fileunsplitter "$TMPDIR/data.txt"

OUTPUT="$TMPDIR/data_reconstructed.txt"
if [ ! -f "$OUTPUT" ]; then
    echo "FALLITO: file output non trovato"
    rm -rf "$TMPDIR"
    exit 1
fi

# Verifica che i separatori siano stati rimossi
EXPECTED=$(printf "AAABBBCCC\nDDDEEEFFF\n")
ACTUAL=$(cat "$OUTPUT")

if [ "$EXPECTED" = "$ACTUAL" ]; then
    echo "fileunsplitter: OK"
else
    echo "FALLITO: output non corrispondente"
    echo "Atteso: $EXPECTED"
    echo "Ottenuto: $ACTUAL"
    rm -rf "$TMPDIR"
    exit 1
fi

rm -rf "$TMPDIR"
