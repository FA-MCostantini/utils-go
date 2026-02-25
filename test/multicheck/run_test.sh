#!/bin/bash
set -e
cd "$(dirname "$0")/../.."

./build multicheck

TMPDIR=$(mktemp -d)
FOLDER_A="$TMPDIR/folderA"
FOLDER_B="$TMPDIR/folderB"
mkdir -p "$FOLDER_A" "$FOLDER_B"

# Crea file A: BPER_Movimenti_20240101.csv
echo "f1;f2;f3;f4;f5;f6;f7;f8;CAMPO9A;f10;CAMPO11A" > "$FOLDER_A/BPER_Movimenti_20240101.csv"

# Crea file B: FA_BPER_Movimenti_20240101.csv con corrispondenza
echo "f1;f2;f3;f4;f5;f6;f7;f8;CAMPO9A;f10;CAMPO11A" > "$FOLDER_B/FA_BPER_Movimenti_20240101.csv"

OUTPUT="$TMPDIR/esito.csv"
bin/multicheck "$FOLDER_A" "$FOLDER_B" "$OUTPUT"

if [ ! -f "$OUTPUT" ]; then
    echo "FALLITO: file output non trovato"
    rm -rf "$TMPDIR"
    exit 1
fi

# La riga A ha corrispondenza in B, quindi esito dovrebbe avere solo l'header
LINES=$(wc -l < "$OUTPUT" | tr -d ' ')
if [ "$LINES" -ne 1 ]; then
    echo "FALLITO: atteso solo header (1 riga), trovate $LINES"
    cat "$OUTPUT"
    rm -rf "$TMPDIR"
    exit 1
fi

echo "multicheck: OK"
rm -rf "$TMPDIR"
