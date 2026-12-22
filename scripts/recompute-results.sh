#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

main() {
  go build -o bin/ ./cmd/...
  full_games
  endgame_duels
}

full_games() {
  bin/endgame match -games 6000 -cache results/match.jsonl
  bin/preendgame versus -games 3000 -cache results/versus.jsonl
  bin/preendgame master -games 2000 -cache results/master.jsonl
  bin/preendgame duel -pairs 2500 -cache results/preendgame.jsonl
}

endgame_duels() {
  standings duel búsqueda,hasty
  for blanks in 0 1 2; do
    echo "######## Finales con $blanks comodines"
    for pair in búsqueda,haz haz,variado haz,haz-mixto haz,haz-mixto-r haz-mixto-r,haz-mixto-rc; do
      standings "duel-blanks$blanks" "$pair"
    done
  done
}

standings() {
  bin/endgame duel -file results/finals.txt -cache "results/$1.jsonl" -candidates "$2"
}

main "$@"
