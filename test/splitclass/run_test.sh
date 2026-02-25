#!/bin/bash
set -e
cd "$(dirname "$0")/../.."

./build splitclass

# Copia input in una cartella temporanea per non inquinare input/
TMPDIR=$(mktemp -d)
cp test/splitclass/input/test.php "$TMPDIR/"
bin/splitclass "$TMPDIR/test.php"

diff "$TMPDIR/ClasseUno.php" test/splitclass/expected/ClasseUno.php
diff "$TMPDIR/ClasseDue.php" test/splitclass/expected/ClasseDue.php
echo "splitclass: OK"
rm -rf "$TMPDIR"
