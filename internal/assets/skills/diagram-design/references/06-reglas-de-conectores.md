# 6. Seis reglas de conectores (no negociables)

1. **Codos ortogonales con arco.** Entre nodos fuera de eje use siempre codo en angulo recto con arco de `r=8` (minimo 6 en layouts densos). Linea recta solo si comparten X o Y. Diagonal es falla automatica.
2. **Aire de 6 a 10px entre etiqueta y linea.** La etiqueta nunca tapa su flecha. El borde inferior de la mascara queda a 6px minimo del trazo. Si se ve apretado, suba a 8 o 10px.
3. **Sin traslapes.** Dos conectores nunca comparten trazo ni corren uno sobre otro. En cruce puntual use puente o salto. Si dos flechas quieren traslaparse, separe ruteo por 12px minimo. Si se acumulan, el layout esta mal o sobran nodos.
4. **Un punto de conexion por flecha en cada borde.** Cuando N conectores entran o salen por el mismo borde, reparta puntos con 12px minimo entre ellos (8px en cajas muy chicas). Punto k en borde de largo L va a `L * k / (N + 1)` desde la esquina. Paralelas mantienen 12px en todo el recorrido, no solo en el arranque.
5. **Ninguna flecha pasa detras de una caja que no es su origen o destino.** Redirija por defecto. Excepcion estrecha: nodo transversal inevitable en el unico camino recto. En ese caso el trazo va en dashed `4,3` para senalar transito, la etiqueta va en el extremo visible y la punta resuelve solo en el destino real. Ante la duda, redirija.
6. **Ninguna mascara de etiqueta choca con un nodo posterior.** Los nodos se pintan despues de las etiquetas, asi que una mascara a medio cubrir corta el texto. Ubique la etiqueta en canvas abierto. Una mascara totalmente dentro de un nodo es un chip y esta bien. Una sobre contenedor de zona tambien, porque las zonas se pintan primero.

