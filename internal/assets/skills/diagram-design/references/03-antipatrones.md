# 3. Anti-patrones (marca de descuido generico)

Nunca haga esto, en ningun tipo:

| Anti-patron | Por que falla |
|---|---|
| Dark mode con brillo cyan o purpura | Parece tecnico sin decision de diseno |
| JetBrains Mono como fuente general dev | La mono es solo para contenido tecnico: puertos, comandos, URL. Los nombres van en sans |
| Cajas identicas para todo | Borra la jerarquia |
| Leyenda flotando dentro del area | Choca con nodos |
| Etiqueta de flecha sin rectangulo de mascara | La linea sangra a traves del texto |
| Texto vertical con `writing-mode` | Ilegible |
| 3 tarjetas resumen iguales por defecto | Grilla generica, varie anchos |
| Sombra en cualquier elemento | Afuera sombras. Adentro bordes |
| `rounded-2xl` en cajas | Radio maximo 6 a 10px o ninguno |
| Acento en cada nodo importante | El acento es 1 a 2 focos editoriales, no semaforo |
| Reproducir el layout automatico de Mermaid | Importa espaciado y ruteo genericos en vez de un layout editorial |
| Diagonal entre nodos fuera de eje | Falla automatica, use codo ortogonal con arco |

