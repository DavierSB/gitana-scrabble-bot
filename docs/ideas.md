# Ideas abiertas y descartadas

## Sin probar

**Sesgo de las vocales en la apertura.** Al valorar la primera jugada, macondo resta 0,7 puntos por cada vocal colocada junto a una casilla de doble letra. El ajuste viene de Maven, se pensó para el inglés y su propio código lo describe como muy aproximado. La hipótesis es que en español, con más vocales y otras letras de valor, está mal calibrado o sobra. Hay dos experimentos diseñados y **ninguno se ha hecho**:

1. Tomar aperturas con los mismos puntos y las mismas fichas conservadas, que solo se distinguen en la colocación, y estimar con simulación de Montecarlo cuánto vale en realidad cada vocal expuesta.
2. Enfrentar a HastyBot con y sin el ajuste en unas 20.000 partidas.

**Un coste aprendido para la Q.** En lugar de una penalización fija, una tabla que dependa de las fichas en la bolsa, de las U y comodines que faltan, de si se conserva alguno y de los huecos del tablero. Se aprendería la diferencia entre el valor estático y el simulado de cada jugada, que es lineal en los costes y se ajusta por mínimos cuadrados. El paquete `stuckletters` ya incorpora la tabla al bot, pero **falta entrenarla**; con la tabla vacía juega igual que HastyBot (53,2 % ± 4,9 en 400 partidas, ruido).

**Otras letras difíciles.** Ñ, X, J, CH, LL y RR podrían recibir el mismo tratamiento que la Q. `stuckletters` ya recibe la letra como parámetro.

**Huecos después de la jugada.** `stuckletters` cuenta los huecos para la Q antes de jugar, y una jugada puede abrirlos o cerrarlos.

**Tiempo estricto en los finales.** Interrumpir también el primer nivel, o repartirlo entre varios hilos.

## Descartadas

**Penalizar la Q con una cantidad fija durante toda la partida.** Con 10 puntos no hubo efecto visible: la tabla de fichas conservadas ya la castiga.

**Valorar un pase con equity 0.** El equity no tiene un cero natural, y la tabla no incluye atriles completos de 7 fichas. Las tres maneras probadas de estimarlos se equivocan entre 5 y 12 puntos.

**Conservación de MAGPIE y variante `variado`.** Se explican en [endgame.md](endgame.md).

**El solver de macondo recortado.** Dos niveles y sin tabla: juega como la primera versión de la búsqueda, pero sin control del tiempo.
