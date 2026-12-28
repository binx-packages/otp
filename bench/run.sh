#!/bin/sh
# Compares the speed with Go and Rust: bench/run.sh
#
# They take turns, three times each, and the best counts.
set -eu
cd "$(dirname "$0")"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

binx build speed.bx -o "$work/binx" > /dev/null
binx build --unchecked speed.bx -o "$work/tuned" > /dev/null
(cd go && go build -o "$work/go" .)
(cd rust && cargo build --release --quiet)
rust="${CARGO_TARGET_DIR:-rust/target}/release/bench"

for round in 1 2 3; do
  "$work/binx" | sed 's/^/binx	/' >> "$work/all"
  "$work/tuned" | sed 's/^/tuned	/' >> "$work/all"
  "$work/go" | sed 's/^/go	/' >> "$work/all"
  "$rust" | sed 's/^/rust	/' >> "$work/all"
done

uptime
echo "| Nanoseconds | otp | otp (tuned) | Go | Rust |"
echo "|---|---|---|---|---|"
awk -F '\t' '
  !($2 in seen) { seen[$2] = 1; names[++n] = $2; sum[$2] = $4 }
  !(($1, $2) in best) || $3 < best[$1, $2] { best[$1, $2] = $3 }
  sum[$2] != $4 { wrong[$2] = 1 }
  END {
    for (i = 1; i <= n; i++) {
      k = names[i]
      print "| " k " | " best["binx", k] " | " best["tuned", k] " | " best["go", k] " | " best["rust", k] " |"
    }
    for (k in wrong) print "different answers: " k
  }' "$work/all"
