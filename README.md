# Gitana

Gitana es el bot por defecto de [Poliléxico](https://github.com/DavierSB/Polilexico), una aplicación de Scrabble en español para Android. Parte de HastyBot, el bot estático del motor [macondo](https://github.com/domino14/macondo), y le añade dos cosas:

1. **Una búsqueda propia de finales**, para cuando la bolsa está vacía, que cabe en un móvil: unos 2 segundos por jugada y casi nada de memoria.
2. **Reglas para el pre-final**, cuando quedan pocas fichas, centradas en no quedarse con la Q y en reconocer cuándo basta con pasar para ganar.

Este repositorio contiene el código de los experimentos, los datos partida a partida y las conclusiones, incluidas las ideas que no funcionaron.

## Resultados

Victorias en partidas completas, con margen del 95 %:

| Enfrentamiento | Partidas | Victorias | Diferencia media |
| --- | ---: | ---: | ---: |
| HastyBot con la búsqueda de finales contra HastyBot | 6.000 | 51,5 % ± 1,3 | +4,3 ± 3,1 |
| Gitana contra el mismo bot sin reglas de pre-final | 3.000 | 52,8 % ± 1,8 | – |
| Gitana contra el Máster de la Duplicada* | 2.000 | 71,4 % ± 2,0 | +72,6 ± 5,5 |

\* Un jugador que siempre hace la jugada de más puntos, como en la modalidad Duplicada. La ventaja de Gitana equivale a 159 puntos Elo (entre 142 y 176).

Las dos mejoras son pequeñas, pero significativas. En los finales, que es donde actúa la búsqueda, la diferencia se ve mejor: en 200 finales jugados desde los dos asientos, la primera versión ganó a HastyBot 129, empató 69 y perdió 2.

Gitana termina con la Q en el atril en el 4,4 % de las partidas; el Máster, en el 37,5 %.

## Documentación

- [docs/endgame.md](docs/endgame.md): la búsqueda de finales y sus variantes.
- [docs/preendgame.md](docs/preendgame.md): las reglas de la Q y «gano pasándome».
- [docs/ideas.md](docs/ideas.md): ideas abiertas, sin probar o descartadas.
- [results/README.md](results/README.md): qué contiene cada archivo de datos.

## Uso

Requiere Go 1.26 o posterior y los dos archivos del léxico, que **no se incluyen** (ver [lexicon/README.md](lexicon/README.md)).

```sh
git clone --recurse-submodules https://github.com/DavierSB/gitana-scrabble-bot
cd gitana-scrabble-bot
go build -o bin/ ./cmd/...
go test ./kit ./endgame ./preendgame ./stuckletters
```

Las tablas de este documento se recalculan en segundos a partir de los datos publicados:

```sh
scripts/recompute-results.sh
```

Para repetir los experimentos con partidas nuevas:

| Experimento | Orden |
| --- | --- |
| Finales contra HastyBot, partidas completas | `bin/endgame match -games 6000 -cache out/match.jsonl` |
| Gitana con y sin pre-final | `bin/preendgame versus -games 3000` |
| Gitana contra el Máster | `bin/preendgame master -games 2000` |
| Duelo de pre-final | `bin/preendgame duel -pairs 2500` |
| Duelo de finales | `bin/endgame generate -positions 200` y después `bin/endgame duel -candidates haz-mixto-r,hasty` |
| Finales con N comodines | `bin/endgame generate -positions 200 -blanks N -file out/finals-N.cgp` |

Todos se pueden interrumpir con Ctrl+C y continuar después: lo jugado queda en `out/`. Conviene no apuntar `-cache` a `results/` al jugar partidas nuevas, porque se añadirían a los datos publicados.

## Organización

| Carpeta | Contenido |
| --- | --- |
| `kit/` | Partidas, enfrentamientos en paralelo, márgenes de error y lectura de datos |
| `endgame/` | Búsqueda de finales |
| `preendgame/` | Reglas de pre-final; aquí se arma Gitana |
| `stuckletters/` | Modelo para penalizar letras difíciles, aún sin entrenar |
| `cmd/` | Los comandos de los experimentos |
| `results/` | Datos partida a partida, sin palabras ni tableros |

## Reproducibilidad

Las búsquedas tienen límite de tiempo, así que la jugada elegida depende de la velocidad del ordenador: dos corridas no coinciden partida a partida, pero sí dentro del margen de error. Los experimentos originales se hicieron en un portátil de 8 hilos con 2 segundos por jugada.

Los finales, el duelo de pre-final y las partidas contra el Máster parten de bolsas con semilla fija. Las partidas de `match` y `versus` son al azar.

Los finales de los duelos originales se generaron sin semilla. Sus tableros no se publican porque están hechos de palabras del léxico; en los datos aparecen como `final-001` a `final-200`.

## Licencia

© 2026 Davier Sánchez Bello. GPL-3.0 o posterior, igual que macondo. El léxico FILE2017 pertenece a la FISE y no forma parte de este repositorio.
