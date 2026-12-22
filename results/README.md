# Datos

Un registro JSON por línea y por partida. No hay palabras ni tableros.

| Archivo | Registros | Contenido |
| --- | ---: | --- |
| `match.jsonl` | 6.000 | HastyBot con búsqueda de finales contra HastyBot: asiento y diferencia |
| `versus.jsonl` | 3.000 | Gitana contra el mismo bot sin pre-final: asiento y diferencia |
| `master.jsonl` | 2.000 | Gitana contra el Máster: puntos, scrabbles, fichas, A, S, comodines y Q de cada bando |
| `preendgame.jsonl` | 4.175 | Duelo de pre-final: 2.500 pares y 1.675 posiciones saltadas porque la Q ya se había jugado |
| `duel.jsonl` | 400 | Búsqueda contra HastyBot en 200 finales, desde los dos asientos |
| `duel-blanks0.jsonl`, `-blanks1`, `-blanks2` | 2.000 cada uno | Variantes de la búsqueda, 200 finales con 0, 1 y 2 comodines en los atriles |
| `finals.txt` | 200 | Etiquetas que sustituyen a los tableros |

`final-001` es un final distinto en cada archivo de duelos. Los tiempos están en nanosegundos y las diferencias se miden desde el bando evaluado o desde quien abre el final.
