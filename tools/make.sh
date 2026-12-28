#!/bin/sh
# Makes tests/data/ again, with Go and Rust: tools/make.sh
set -eu
cd "$(dirname "$0")"

(cd go && go run .) > ../tests/data/go.jsonl
(cd rust && cargo run --release --quiet) > ../tests/data/rust.jsonl
