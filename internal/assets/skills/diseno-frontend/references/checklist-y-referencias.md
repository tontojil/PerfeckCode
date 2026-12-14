# Referencias oficiales y checklist de verificacion

Fuentes oficiales de referencia y checklist para validar el diseño antes de entregar. Abra al final, antes de declarar el trabajo listo.

## Referencias oficiales

- Material 3: https://m3.material.io/
- Apple HIG: https://developer.apple.com/design/
- WCAG: https://www.w3.org/WAI/
- Sistemas de diseno curados: https://github.com/alexpate/awesome-design-systems — lista curada de sistemas de diseno para referencia.

## Checklist de verificacion

- [ ] Plan de tokens con 4 a 6 hex, tipos y layout antes de codificar.
- [ ] Tipografia fluida con `clamp()`. Cuerpo minimo 16px.
- [ ] Espaciado en escala 4/8pt. Sin valores arbitrarios.
- [ ] Contraste 4.5:1 en texto y 3:1 en texto grande e interfaz, verificado.
- [ ] Foco visible con `:focus-visible` en enlaces, botones e inputs.
- [ ] `prefers-reduced-motion` implementado para animaciones y transiciones.
- [ ] Un elemento memorable. Resto disciplinado y sin decoracion extra.
- [ ] Copy especifico: errores con solucion, estados vacios con accion.
- [ ] Responsive en movil sin desplazamiento horizontal.
