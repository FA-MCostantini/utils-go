#!/bin/bash
set -e
cd "$(dirname "$0")/../.."

./build checkjson

# Prepara cartelle temporanee
TMPDIR=$(mktemp -d)
SRCDIR="$TMPDIR/source"
ERRDIR="$TMPDIR/errors"
mkdir -p "$SRCDIR" "$ERRDIR"

cp test/checkjson/input/valid.json "$SRCDIR/"
cp test/checkjson/input/invalid.json "$SRCDIR/"

bin/checkjson "$SRCDIR" "$ERRDIR"

# valid.json deve restare in source, invalid.json deve essere spostato in errors
if [ ! -f "$SRCDIR/valid.json" ]; then
    echo "FALLITO: valid.json non trovato in source"
    rm -rf "$TMPDIR"
    exit 1
fi

if [ ! -f "$ERRDIR/invalid.json" ]; then
    echo "FALLITO: invalid.json non trovato in errors"
    rm -rf "$TMPDIR"
    exit 1
fi

if [ -f "$SRCDIR/invalid.json" ]; then
    echo "FALLITO: invalid.json ancora presente in source"
    rm -rf "$TMPDIR"
    exit 1
fi

echo "checkjson: OK"
rm -rf "$TMPDIR"
