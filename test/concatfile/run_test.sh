#!/bin/bash
set -e
cd "$(dirname "$0")/../.."

./build concatfile
bin/concatfile "test/concatfile/input/file*.txt" test/concatfile/output.txt

diff test/concatfile/output.txt test/concatfile/expected/output.txt
echo "concatfile: OK"
rm -f test/concatfile/output.txt
