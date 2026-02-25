#!/bin/bash
set -e
cd "$(dirname "$0")/../.."

./build extractfield

TMPDIR=$(mktemp -d)
bin/extractfield test/extractfield/input/test.csv "$TMPDIR/output.csv"

diff "$TMPDIR/output.csv" test/extractfield/expected/output.csv
echo "extractfield: OK"
rm -rf "$TMPDIR"
