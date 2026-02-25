#!/bin/bash
set -e
cd "$(dirname "$0")/../.."

./build calctotalnav
bin/calctotalnav test/calctotalnav/input/

diff product_totals.csv test/calctotalnav/expected/product_totals.csv
echo "calctotalnav: OK"
rm -f product_totals.csv
