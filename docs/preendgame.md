# Reglas de pre-final

## El problema

HastyBot valora las fichas que se queda con una tabla de promedios que no depende del momento de la partida. No sabe si quedan U por salir, si hay hueco en el tablero para la Q ni cuántas fichas quedan. En las posiciones estudiadas terminaba con la Q en el atril en el 41,7 % de las partidas, y en español eso cuesta caro.

## Las reglas

Se aplican a las jugadas que dejan 7 fichas o menos en la bolsa, mientras la Q no se haya jugado. En las demás decide HastyBot. P es la penalización, 30 puntos.

Dos preguntas previas:

- **¿Puede colocarla el rival?** Sí, si entre las fichas no vistas hay una U o un comodín, y además una E, una I, otro comodín o una A y una D.
- **¿Puedo colocarla yo?** Sí, si en el tablero que queda tras la jugada hay dos jugadas con la Q independientes, que no comparten casillas ni se tocan por un lado. Se piden dos porque el rival puede tapar una.

Con la Q en el atril:

| Opción | Ajuste |
| --- | --- |
| Quedársela | −P si no puede colocarse |
| Jugarla | 0 |
| Cambiarla | +P si el rival no podría colocarla |

Con la Q sin aparecer y sin sitio para ella, robar fichas es un riesgo: se resta P · min(1, n/B), donde n son las fichas que se roban y B las que quedan en la bolsa.

### «Gano pasándome»

Si el bot va ganando y quedan entre 1 y 7 fichas en la bolsa, puede que baste con pasar: el rival, si no quiere perder, tendrá que robar. Se comprueba en el peor caso:

1. Se da por hecho que el rival tiene a su disposición todas las fichas no vistas. Si alguna secuencia de jugadas lo pone por delante antes de quedarse con 7, no se pasa.
2. Desde ahí se resuelve el final con la búsqueda. Solo se pasa si el bot gana.

Sin tiempo para demostrarlo, no se pasa.

### Scrabble en vez de pasar

Si va ganando y tiene un scrabble, antes de pasar se comprueba si jugarlo también gana en el peor caso: que robe la Q y reciba el peor reparto posible de las demás. Si gana, lo juega. Esta regla se añadió el 21 de octubre de 2026 por criterio de juego y **no se midió por separado**.

## Medición

**Duelo por parejas** (19 de octubre, antes de la regla del scrabble). Se toman posiciones en las que la bolsa baja a 14 fichas o menos por primera vez y la Q no se ha jugado. Cada una se juega dos veces con los asientos cambiados y la misma bolsa. Los dos bandos usan la misma búsqueda de finales. En 2.500 pares:

| | |
| --- | ---: |
| Las reglas dan la vuelta a la posición | 144 |
| HastyBot le da la vuelta | 108 |
| Mismo resultado | 2.248 |
| Ventaja en victorias por posición | +1,5 % ± 1,2 |
| Ventaja en puntos por par | +0,9 ± 1,8 (no significativa) |
| Q trabada: con reglas / sin ellas | 17,5 % / 41,7 % |

«Gano pasándome» se usó 975 veces. En los primeros 500 pares, las 111 partidas en que actuó se ganaron, pero el bot sin reglas también ganaba 110 de ellas: es segura, aunque casi siempre actúa en partidas ya ganadas.

**Partidas completas** (26 de octubre, con todas las reglas). Gitana gana el 52,8 % ± 1,8 de 3.000 partidas al mismo bot sin pre-final. El duelo anterior hacía esperar algo menos, unos 0,9 puntos porcentuales en la diferencia de victorias. Los dos resultados apuntan en la misma dirección, pero la magnitud no está bien determinada.

**Contra el Máster** (22 de octubre). En 2.000 partidas, 1.423 victorias, 9 empates y 568 derrotas. Por partida, 517,5 puntos contra 444,9 y 3,2 scrabbles contra 1,7. A Gitana no le tocan mejores fichas: por cada 100 que pasan por su mano, 11,79 A, 5,87 S y 1,92 comodines, frente a 11,62, 5,90 y 1,98 del Máster.
