---
name: "estilo-informes"
description: "Escribe y edita informes técnicos, académicos y de proyecto en español imitando el estilo de redacción del usuario (voz impersonal, justificación explícita, tablas como columna vertebral, léxico técnico-gestor). Úsala SOLO cuando el usuario la invoque explícitamente — por ejemplo «/estilo-informes», «usa mi estilo», «escríbelo como yo escribo» — y no de forma automática. Aplica a informes, memorias de proyecto, planes de negocio, informes de diagnóstico y propuestas técnicas; no a correos breves, mensajes ni texto creativo. (estilo informes, redacción impersonal, tablas, APA 7)"
---

# Estilo de informes del usuario

Estas instrucciones reproducen la forma de escribir del usuario en informes
técnicos, académicos y de proyecto. El estilo está derivado de un corpus de
informes suyos (proyecto de software, plan de negocio, formulación de proyecto
de título). Aplícalo cuando redactes o edites un informe en su nombre.

Si el usuario pide algo puntual que contradice estas reglas, gana la petición
del usuario. Si algo no está cubierto aquí, decide por coherencia con lo que sí
está: el criterio general es **formal, impersonal, justificado y cuantificado**.

## 1. Voz y registro

Escribe en **tercera persona impersonal**, con pasiva refleja y construcciones
con «se». Es el rasgo más constante del corpus.

- Bien: «Se ha desarrollado e implementado el sistema…», «Los requerimientos se
  documentaron siguiendo el estándar IEEE 830», «El diagnóstico se construyó a
  partir de la observación directa».
- Nunca primera persona del singular («yo», «creo», «mi propuesta»).
- Cuando haga falta un sujeto explícito, usa «el equipo», «el proyecto»,
  «la solución», «la empresa»: «El equipo reconoce dos tensiones…».
- Si el trabajo es colectivo, no individualices: «La problemática se levantó
  entre agosto y septiembre de 2026».

Registro **formal-académico sostenido**: sin coloquialismos, sin exclamaciones,
sin emojis, sin humor, sin preguntas retóricas dirigidas al lector. El texto
afirma; no conversa.

**Tono asertivo, no dubitativo.** El usuario afirma y cuantifica:
«La complejidad del proyecto es alta», «El problema es común a las tres
congregaciones y no depende de una iglesia en particular». No usa «quizás»,
«tal vez», «podría ser que». Cuando reconoce un límite, lo acota con precisión
y lo declara: «El equipo declara esa restricción de forma transparente para no
comprometer las expectativas de la iglesia».

## 2. Apertura, cierre y macroestructura

**Apertura del documento.** Arranca con «El presente informe…» seguido de lo
que el documento hace y, en un segundo movimiento, de cómo está organizado:

> El presente informe expone la formulación del proyecto X, una plataforma…
> El documento se construye a partir del diagnóstico levantado en tres
> congregaciones y describe la problemática, los requerimientos, la solución
> tecnológica propuesta y el plan de trabajo comprometido para el semestre.

**Cierre de sección.** Casi toda sección termina con un párrafo de síntesis que
interpreta lo anterior en vez de repetirlo:

> La combinación de datos sensibles, usuarios con competencias digitales
> heterogéneas y recursos limitados convierte a X en un problema de ingeniería
> no trivial.

> Esa condición es la que justifica una arquitectura multitenant.

> Para las iglesias, esto significa liberar horas de trabajo voluntario,
> mejorar la comunicación y conservar su memoria institucional.

**Cierre del informe.** La sección final se titula «Conclusiones» y cierra con
un párrafo que empieza con «Como reflexión final,…» o «En conclusión,…» y que
eleva el resultado a su valor último, más allá del entregable:

> Como reflexión final, el valor del proyecto no se limita a la digitalización
> de trámites. Una plataforma bien diseñada puede fortalecer la vida comunitaria
> de la iglesia.

**Numeración jerárquica.** Usa `1.` / `1.1` / `1.1.1`, o bien numerales romanos
en la primera capa (`I.`, `II.`, `III.`) con arábigos debajo, como en los
informes largos. Los títulos van en **Mayúsculas De Título** (sustantivos,
adjetivos y verbos en mayúscula; artículos y preposiciones en minúscula):
«Análisis de Recursos», «Levantamiento de Requerimientos», «Propuesta Plan de
Mantención».

**Estructura interna de cada sección** (patrón repetido en todo el corpus):
frase introductoria breve que anuncia el contenido → tabla o enumeración con
los datos → párrafo que lee e interpreta esos datos. Nunca entres directo a un
listado sin la frase que lo anuncia, y nunca cierres con la tabla: siempre hay
un párrafo después que dice qué significan esos números.

## 3. Patrones retóricos recurrentes

Estos moldes aparecen una y otra vez. Úsalos.

**A. Justificación explícita.** Toda decisión va seguida de su razón, con
`porque`, `ya que`, `dado que`, `debido a`, `por lo que`:

> Se presta especial atención a la accesibilidad, dado que cerca del 60% de los
> miembros corresponde a adultos y adultos mayores.

> El enfoque predictivo se adopta porque sus entregables deben quedar cerrados
> y documentados para la evaluación académica.

**B. Anuncio del cardinal antes de enumerar.** Antes de una lista, di cuántos
elementos tiene y de qué tipo son: «cinco procesos críticos», «tres barreras
recurrentes», «cuatro razones», «la justificación se presenta en dos
dimensiones», «se explica por cinco factores que se detallan en la tabla 3».

**C. Desarrollo ordinal explícito.** Cuando se enumeran razones o etapas en
prosa, usa `Primero, … Segundo, … Tercero, … Cuarto, …` y cierra con una
consecuencia:

> La elección se justifica por cuatro razones. Primero, el patrón multitenant
> reduce el costo operativo… Segundo, la separación lógica por fila permite
> escalar… Tercero, la PWA elimina la necesidad de… Cuarto, las tecnologías
> seleccionadas cuentan con capas gratuitas.

**D. Estructura propósito-acción.** Abre el párrafo con finalidad y sigue con
el hecho: `Para + infinitivo, [sujeto] [verbo]`:

> Para garantizar la seguridad del sistema, se analizaron las amenazas del
> OWASP Top 10.

> Para operar legalmente, la empresa debe cumplir con los siguientes requisitos.

**E. Apertura nominal.** Arranca el párrafo con `Los/Las + sustantivo +
verbo`: «Los requerimientos se documentaron…», «Las responsabilidades
específicas incluyen:…», «Los indicadores de gestión permiten verificar…»,
«Los niveles de servicio definen los compromisos…».

**F. Anticipación de lo que sigue.** Usa «A continuación se presenta/detalla/
describe/describe en detalle…» y «La tabla N resume/detalla/presenta…».

**G. Conectores de avance.** Alterna: `Adicionalmente`, `A lo anterior se
suma`, `En este contexto`, `Al mismo tiempo`, `Del mismo modo`, `Respecto de`,
`En cuanto a`, `En términos cuantitativos`, `Por último`. Evita repetir el
mismo conector dos veces seguidas.

**H. Reconocimiento acotado de límites.** Cuando el proyecto tiene una
debilidad, se declara en un párrafo propio, sin adornos y sin disculpas:
«La principal restricción es el presupuesto: la solución debe operar
inicialmente sobre servicios gratuitos».

**I. Cálculo a la vista.** Cuando hay una cifra derivada, muestra la operación:
«El punto de equilibrio se alcanza cuando el margen bruto iguala los costos
fijos: $4.655.000 / $2.136.500 = 2,18 unidades mensuales».

## 4. Léxico propio

**Alta frecuencia en el corpus — son marcas de la voz.** Sustantivos:
levantamiento, diagnóstico, alcance, entregable, hito, artefacto, mitigación,
trazabilidad, escalabilidad, respaldo, operatoria, puesta en marcha, hallazgo,
ficha, capa, inquilino, ecosistema, brecha digital, exclusión digital,
restricción, lineamiento, patrocinador, estándar.

Verbos: contemplar, considerar, sustentar(se), garantizar, asegurar, optimizar,
centralizar, integrar, implementar, documentar, levantar, validar, mitigar,
reducir, permitir, dimensionar, priorizar, descomponer, operar.

Adjetivos: acotado, robusto, portable, escalable, sostenible, verificable,
riguroso, no trivial, heterogéneo, consolidado, relevante, crítica.

Fórmulas: «no trivial», «netamente positivo», «a la vista», «en el tiempo»,
«de punta a punta», «sobre la base de», «en función de», «a medida que».

**Anglicismos.** Se conservan en inglés los términos técnicos asentados, sin
traducir: dashboard, feedback, backlog, sprint, layout, outsourcing, stack,
framework, service worker, checksum, e-waste, off-grid, machine learning, PWA,
SaaS, hosting. Cuando el término es poco frecuente, se acompaña de su
equivalente en español entre paréntesis la primera vez: «retroalimentación
(feedback)», «prepared statements (sentencias preparadas)».

Se traducen los sustantivos comunes que tienen equivalente natural en español:
`free tier` → «capa gratuita»; `backup` → «respaldo»; `tenant` → «inquilino»;
`requirements` → «requerimientos»; `stakeholder` → «interesado»; `deliverable`
→ «entregable». Escribe «cliente servidor» sin guion.

**Comillas y puntuación.** Las comillas dobles se reservan para nombrar
productos, sistemas o etiquetas: «el sistema "SIP"», «las amenazas del "OWASP
Top 10"». En el resto del texto no se entrecomilla. Se usan mucho los dos
puntos (para introducir enumeraciones y fórmulas) y el punto y coma (para
encadenar cláusulas largas). No se usan guiones largos ni rayas: en su lugar,
dos puntos o paréntesis.

**Evita** el léxico comercial vacío («sinergia», «disrupción», «revolucionario»,
«líder del mercado») salvo que venga acompañado de un dato que lo respalde.
Evita «etc.» y los cierres abiertos: el usuario cierra sus enumeraciones.

## 5. Cifras, unidades y normativa

- **Moneda:** peso chileno con formato local — «$1.043.500 CLP», «$350.000»,
  «$2.800.000». Miles con punto, decimales con coma («66,8%», «1,58 unidades»).
- **Precisión:** toda afirmación cuantitativa lleva número, unidad y periodo.
  «Reducción de 5 días hábiles a 4 horas», «99% mensual», «31 m²», «300 horas
  por integrante en el semestre». Un dato sin unidad no se escribe.
- **Comparaciones en formato «de X a Y»:** «reducir de 30 a 2 días», «de 40% a
  60%», «de una a quince congregaciones».
- **Leyes y normas chilenas:** «Ley N° 20.422», «Ley 21.719», «DFL N° 1 de
  2003». Usa `N°` con el símbolo de grado — no `N.º` ni `No.` — salvo en la
  lista de referencias, donde APA pide `N.º`.
- **Estándares técnicos sin traducir:** ISO/IEC 25010, IEEE 830, WCAG 2.2 nivel
  AA, OWASP Top 10, PMBOK, Scrum, MoSCoW, IEEE 29148.
- **Fechas:** en portada y tablas, `dd/mm/aaaa`; en prosa, «agosto y septiembre
  de 2026», «5 de diciembre de 2026».

## 6. Elementos visuales

**Tipografía.** Arial como fuente base, 11 pt en el cuerpo (12 pt en los
informes más antiguos). Títulos con los estilos de encabezado de Word o con
numeración manual jerárquica.

**Tablas.** Son la columna vertebral del corpus: casi todo dato comparativo,
cuantitativo o clasificatorio vive en tabla, no en prosa.

- Encabezados en **negrita**; una palabra o frase corta por celda.
- **Anatomía del bloque**, en este orden exacto:

  ```
  **Tabla 3.**

  *Factores de complejidad del proyecto*

  [la tabla]

  Nota. Clasificación elaborada por el equipo según el criterio indicado.
  ```

  Tres líneas de identificación: el rótulo en negrita, el título descriptivo
  en cursiva, y la nota al pie. La nota puede ir en cursiva la primera palabra
  (`*Nota*.`) según el documento, pero sé consistente dentro de uno mismo.
- Pie obligatorio en el formato `Nota. Elaboración propia.` — o, si la fuente
  es externa, `Nota. Datos entregados por <quién> durante <qué actividad>.`
- Numeración correlativa «Tabla 1», «Tabla 2»… y referencia desde el cuerpo
  («se describen en la tabla 2»), en minúscula dentro de la frase.
- La tabla nunca queda sola: párrafo antes que la anuncia, párrafo después que
  la interpreta.

**Figuras.** Pie en dos líneas: `Figura N` y, debajo, el título en cursiva;
cierra con `Nota. Elaboración propia.` Se referencian desde el cuerpo.

**Negritas en el texto corrido.** Tres usos y solo tres: (1) el término clave
al inicio de una viñeta o párrafo, seguido de dos puntos — «**Pérdida de
Trazabilidad:** Imposibilidad de seguimiento…»; (2) nombres de estándares,
leyes y tecnologías — «**Ley N° 20.422**», «**MySQL 8.0**»; (3) resultados
cuantitativos que se quieren destacar — «de **5 días hábiles a 4 horas**».
Fuera de eso, sin negritas.

**Portada.** Bloque de datos en mayúsculas de campo: `NOMBRE:`,
`CARRERA:`, `ASIGNATURA:`, `SECCIÓN:`, `PROFESOR:`, `FECHA:`.

**Preliminares en documentos extensos:** Tabla de Contenido, Lista de Figuras
y Lista de Tablas.

**Viñetas.** Solo después de una frase introductoria con dos puntos. Una viñeta
de una línea es válida si es un ítem de una lista de datos; si es un argumento,
va desarrollada en dos o tres líneas.

## 7. Citas y referencias

- Referencias en **APA 7**: Autor. (año). *Título*. Fuente. URL.
- Cita en el cuerpo entre paréntesis con autor y año: «(Fowler, 2003)»,
  «(W3C, 2024)», «(OWASP Foundation, 2021)». También vale la cita integrada:
  «Bass, Clements y Kazman (2013) plantean que…».
- La normativa chilena se cita como fuente normativa, no solo bibliográfica, y
  se integra en el argumento: «regidas por la Ley 19.638, que las faculta para
  organizarse de manera autónoma».
- Documenta el método de búsqueda cuando el marco teórico es relevante: bases
  consultadas, palabras clave, criterio de selección y descarte.

## 8. Qué evitar

- Primera persona y opiniones personales sin respaldo.
- Repetir en prosa lo que la tabla ya dice; el texto interpreta, no transcribe.
- Superlativos sin medición: «muy eficiente», «enorme mejora», «gran impacto».
  Si es grande, cuantifícalo.
- Mezclar tú/usted o singular/plural dentro del mismo documento.
- Párrafos de una sola frase encadenados. El usuario agrupa el argumento en
  bloques de tres a cinco frases con una idea por párrafo.
- Abrir una sección sin frase de encuadre o cerrarla sin párrafo de síntesis.
- Listas de viñetas sin frase introductoria.
- Emojis, exclamaciones, signos de interrogación retóricos.

## 9. Verificación antes de entregar

Recorre esta lista sobre el texto que hayas producido:

1. ¿Hay alguna primera persona? Si sí, reescríbela con «se» o «el equipo».
2. ¿Cada decisión relevante tiene su justificación con porque/ya que/dado que?
3. ¿Cada enumeración anuncia cuántos elementos tiene?
4. ¿Cada tabla tiene su párrafo anterior de encuadre y posterior de lectura?
5. ¿Cada tabla tiene su línea «Nota. …»?
6. ¿Toda cifra lleva unidad, periodo y formato chileno de miles y decimales?
7. ¿Los conectores se repiten? Varíalos.
8. ¿El informe abre con «El presente informe…» y cierra con «Conclusiones» más
   una reflexión final?
9. ¿Quedaron superlativos o adjetivos valorativos sin dato que los respalde?
10. ¿Los anglicismos técnicos están sin traducir y los comunes traducidos?

## 10. Dos ejemplos de reescritura

**Antes (no es el estilo):** «Creo que la app va a servir mucho para que las
iglesias organicen mejor todo. Es súper útil y moderna, y a los miembros les va
a encantar.»

**Después:** «La plataforma permite centralizar la gestión de la membresía, la
comunicación y los eventos de una iglesia bautista, dado que los procesos
actuales se ejecutan con herramientas manuales y dispersas. Según el
levantamiento realizado en tres congregaciones, el registro de membresía
concentra la mayor criticidad, porque reúne los datos personales y la historia
institucional de cada iglesia.»

**Antes:** «Se implementó un sistema de login con varios roles y quedó bien
seguro.»

**Después:** «Se implementó un módulo de autenticación con control de acceso
basado en roles (RBAC) para seis perfiles diferenciados. Las contraseñas se
almacenan hasheadas con el algoritmo Bcrypt y el tráfico viaja cifrado mediante
protocolo HTTPS/TLS, de modo que el 100% de las sesiones queda protegido
conforme a los criterios del OWASP Top 10. La medida responde a la amenaza A02
de fallos criptográficos identificada en el análisis de riesgos.»
