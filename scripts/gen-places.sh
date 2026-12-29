#!/usr/bin/env bash
# Rebuilds internal/platform/place/places.tsv from GeoNames' list of places
# with 15,000 people or more (https://www.geonames.org, CC BY 4.0).
# Columns: name, country code, latitude, longitude, population, GeoNames id.
set -euo pipefail

url="https://download.geonames.org/export/dump/cities15000.zip"
out="$(cd "$(dirname "$0")/.." && pwd)/internal/platform/place/places.tsv"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

curl -fsSL "$url" -o "$work/cities.zip"
unzip -q "$work/cities.zip" -d "$work"

# Feature codes PPLX (a section of a city), PPLH, PPLQ and PPLW (historical,
# abandoned and destroyed) aren't cities anyone would look for.
awk -F '\t' '$8 !~ /^PPL[XHQW]$/ { printf "%s\t%s\t%.4f\t%.4f\t%d\t%s\n", $2, $9, $5, $6, $15, $1 }' \
  "$work/cities15000.txt" |
  LC_ALL=C sort -t "$(printf '\t')" -k5,5nr -k1,1 -k2,2 -k3,3 -k4,4 \
    >"$work/places.tsv"

[ "$(wc -l <"$work/places.tsv")" -gt 20000 ] || { echo "GeoNames list looks too short" >&2; exit 1; }
mv "$work/places.tsv" "$out"
echo "Wrote $(wc -l <"$out" | tr -d ' ') places to ${out#"$PWD"/}"
