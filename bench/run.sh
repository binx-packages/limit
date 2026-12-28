#!/bin/sh
# Nanoseconds per question with this package, golang.org/x/time/rate and governor
# (Rust): three short runs each, taking turns, the best of each kept. Needs Go,
# Rust and python3. BINX=another-binx ./run.sh builds with another compiler.
set -eu
cd "$(dirname "$0")"

binx=${BINX:-binx}
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT

$binx build speed.bx -o "$dir/speed" >/dev/null
$binx build --unchecked speed.bx -o "$dir/tuned" >/dev/null
(cd go && go build -o "$dir/go" .)
(cd rust && nice cargo build --release --quiet --target-dir "$dir/target")

uptime
for turn in 1 2 3; do
  "$dir/speed" >> "$dir/all.txt"
  "$dir/tuned" | sed 's/|limit|/|limit (tuned)|/' >> "$dir/all.txt"
  "$dir/go" >> "$dir/all.txt"
  "$dir/target/release/limitbench" >> "$dir/all.txt"
done
uptime

python3 - "$dir/all.txt" <<'P'
import sys
best = {}
for line in open(sys.argv[1]):
    what, who, ns, passed = line.strip().split("|")
    best[what, who] = min(float(ns), best.get((what, who), 1e9))
names = list(dict.fromkeys(w for _, w in best))
print("| Nanoseconds per question | " + " | ".join(names) + " |")
print("|---" * (len(names) + 1) + "|")
for what in dict.fromkeys(w for w, _ in best):
    print(f"| {what} | " + " | ".join((f"{best[what, n]:.0f}" if best[what, n] >= 10 else f"{best[what, n]:.1f}") for n in names) + " |")
P
