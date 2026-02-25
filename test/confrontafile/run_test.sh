#!/bin/bash
set -e
cd "$(dirname "$0")/../.."

./build confrontafile
bin/confrontafile test/confrontafile/input/file1.txt test/confrontafile/input/file2.txt

diff error.txt test/confrontafile/expected/error.txt
diff mancanti.txt test/confrontafile/expected/mancanti.txt
echo "confrontafile: OK"
rm -f error.txt mancanti.txt
