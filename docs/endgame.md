# La búsqueda de finales

## El problema

Con la bolsa vacía no hay azar: cada jugador deduce el atril del otro y el final se puede calcular. HastyBot no lo hace. Elige por puntos y por las fichas que le quedan, así que no ve la respuesta del rival, no bloquea y no aprovecha que esté trabado.

El solver de macondo es exacto, pero reserva al menos 256 MB de memoria y tarda decenas de segundos en finales de 11 a 14 fichas, incluso en un ordenador. No sirve para un móvil.

## La idea

Un minimax con poda alfa-beta y profundización iterativa en el que **el valor de cada hoja es terminar la partida a ojo**:

1. **Playout.** Desde una posición, cada jugador hace la jugada que mejor parece a simple vista, contando el premio por cerrar, hasta que uno cierra o los dos pasan. Vale la diferencia final.
2. **Nota de una jugada.** Hacerla y terminar a ojo. Las jugadas se ordenan por sus consecuencias y no por sus puntos.
3. **Niveles 1 y 2 completos.** Todas las jugadas propias y todas las respuestas del rival, con poda.
4. **Desde el nivel 3, un haz.** De las 30 mejores por el orden barato se calcula la nota y se siguen solo las 8, 5 o 3 mejores.
5. **Tiempo.** Se profundiza hasta agotar el presupuesto y se juega la mejor jugada del último nivel completo. Si todas las líneas llegan al cierre sin recortes, el resultado es exacto.

Un playout cuesta entre 0,24 y 0,66 ms en un ordenador.

## Cómo se comparan las variantes

En cada final, dos candidatos juegan hasta el cierre desde los dos asientos. Gana el que obtiene más diferencia partiendo de la misma situación, como en la modalidad Duplicada. Así se cancela la ventaja de la posición.

## Evolución

**Primera versión** (200 finales, 2 s). Contra HastyBot, 126 victorias, 64 empates y 10 derrotas, +11,6 ± 2,9 puntos por final. Contra el solver de macondo a dos niveles, sin tabla, quedó en empate técnico (46/125/29, −0,6 ± 1,4), pero ese solver no tiene tope de tiempo y llegó a 30 s en una jugada. Los datos partida a partida de este duelo no se conservan.

**El playout ve los cierres.** El análisis de las derrotas mostró que el playout ignoraba el premio por cerrar. Al corregirlo: 129/69/2, +12,9 ± 2,7.

**Haz adaptativo (`haz`).** Con comodines hay miles de jugadas en la raíz y el primer nivel se comía el presupuesto. Cuando hay más de 250 jugadas, se recorta también en los primeros niveles.

| Comodines | Gana la búsqueda | Empate | Gana `haz` | Ventaja de `haz` | Jugada más lenta |
| ---: | ---: | ---: | ---: | ---: | --- |
| 0 | 27 | 137 | 36 | 0,0 ± 0,9 | 2,1 → 2,0 s |
| 1 | 26 | 120 | 54 | +4,1 ± 2,0 | 12,3 → 2,6 s |
| 2 | 14 | 127 | 59 | +4,4 ± 1,6 | 38,3 → 3,5 s |

**Jugadas invitadas.** En los 27 finales sin comodines que `haz` perdió, 10 de las jugadas buenas estaban entre los puestos 84 y 556 del orden barato, pero entre los 6 primeros por nota: el recorte hundía jugadas pequeñas, como bloqueos y preparaciones. Se probaron dos remedios:

- `variado` elige candidatos por seis criterios (puntos, bloqueo, tranque, soltar fichas difíciles, rendimiento y cierre). Mejora sin comodines y empeora con ellos: descartado.
- `haz-mixto` conserva el recorte por puntos e *invita* además a unas pocas jugadas por bloqueo, por tranque y por soltar lo difícil. `haz-mixto-r` añade el rendimiento.

| Contra `haz` (victorias de `haz` / empates / derrotas) | 0 comodines | 1 comodín | 2 comodines |
| --- | ---: | ---: | ---: |
| `variado` | 32/126/42 | 40/141/19 | 27/164/9 |
| `haz-mixto` | 10/184/6 | 5/187/8 | 1/192/7 |
| `haz-mixto-r` | 7/182/11 | 8/178/14 | 5/187/8 |

En los 600 finales, `haz-mixto-r` gana 33 y pierde 20 contra `haz`, con el mismo tiempo. La ventaja es muy pequeña, pero no cuesta nada: **es la búsqueda que usa Gitana**.

**Conservación (`haz-mixto-rc`).** Heurística tomada del programa MAGPIE: si el rival está trabado, no cerrar deprisa. No mejoró (41 victorias contra 48) y costaba un 5 % más de tiempo. Descartada.

## En partidas completas

HastyBot con `haz-mixto-r` al vaciarse la bolsa gana a HastyBot el 51,5 % ± 1,3 de 6.000 partidas, con +4,3 ± 3,1 puntos de media. El efecto es pequeño porque la mayoría de las partidas llegan decididas al final.

## Límites conocidos

- El tiempo no es estricto. El primer nivel siempre se completa y con dos comodines alguna jugada llegó a 9,3 s en los duelos.
- No se ha medido qué porcentaje de las jugadas es óptimo. `bin/endgame compare` lo calcula con el solver exacto de macondo como árbitro, pero no se ha corrido a gran escala.
