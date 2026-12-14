# Formulas con parametros justificados

Ejemplo completo de formula con las 4 partes obligatorias (formula, valor de cada parametro, fuente, calculo) y su extension a VAN, TIR, PRI y KPI. `SKILL.md` da la regla; esta referencia muestra el patron aplicado.

## 6. Formulas con parametros justificados (prohibido numero sin origen)

Toda cifra, formula o tasa lleva sus 4 partes: formula, valor de cada parametro, fuente de cada parametro, calculo aplicado:

```
Ke = Rf + beta x (Rm - Rf) + Ps
Rf = 5.5%: bonos Banco Central Chile BCP-10 primer trimestre 2026.
beta = 1.5: startups IoT mayor volatilidad que mercado, inferior a software puro.
(Rm - Rf) = 7.0%: prima mercado Chile, Fernandez (2022).
Ps = 3.0%: iliquidez y riesgo startup sin historial.
Calculo: Ke = 5.5% + 1.5 x 7.0% + 3.0% = 18.0%
WACC = Ke x (E/V) + Kd x (1-t) x (D/V) = 11.13% + 3.44% = 14.56% aprox 14.6%
```

Igual para VAN (tasa, horizonte, flujos), TIR (comparada con tasa), PRI (descontado, en anos), KPI (definicion, formula, fuente, meta, plazo, frecuencia, responsable, denominador congelado, que pasa si denominador cero). Metas no medidas se marcan como objetivo por validar, nunca como resultado.

