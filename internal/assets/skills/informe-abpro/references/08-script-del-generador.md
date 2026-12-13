## Script del generador

```python
#!/usr/bin/env python3
"""Rellena la plantilla institucional INACAP (guía ABPro) con el contenido de
un informe.

Uso:
    python3 gen.py contenido.json salida.docx [plantilla.docx]

Parte siempre de la plantilla original y sustituye unicamente el cuerpo y los
campos de portada (titulo, subtitulo y datos), de modo que el membrete
institucional, los estilos, la numeracion automatica (I., II., ...), el pie y
el indice se conservan intactos.

El numero y los titulos de las secciones los fija el JSON: la plantilla no
impone ninguna estructura. Aplica APA 7 en citas, referencias, tablas,
margenes y paginacion; las referencias van con interlineado doble y sangria
francesa, como pide la plantilla, y el numero de pagina se conserva en el pie
(abajo a la derecha) tal como lo trae el diseno institucional.

Esquema del JSON de contenido
-----------------------------
{
  "apa": true,                 // margenes y ajustes APA; false = tal cual plantilla
  "sin_numeracion": false,     // true = titulos de seccion sin I., II., ...
  "pagina_arriba": false,      // true = numero de pagina al encabezado (APA estricto)
  "ref_doble": true,           // referencias a doble espacio (false = simple)
  "portada": {
    "titulo":      "Nombre del trabajo",
    "subtitulo":   "Evaluacion N 1 - ...",   // si falta, se borra el placeholder
    "asignatura":  "E-Commerce",
    "seccion":     "ATEP01",
    "academico":   "Nombre del academico guia",
    "integrantes": ["Nombre 1", "Nombre 2"],
    "fecha":       "Septiembre de 2026",
    "pie":         "Area - Carrera"
  },
  "secciones": [
    {"titulo": "Resumen Ejecutivo",
     "bloques": [
       {"tipo": "parrafo",    "texto": "Admite **negrita** y *cursiva*."},
       {"tipo": "bullets",    "items": ["Uno", "Dos"]},
       {"tipo": "numeros",    "items": ["Primero", "Segundo"]},
       {"tipo": "sub",        "titulo": "Subseccion",     "bloques": [...]},
       {"tipo": "subsub",     "titulo": "Sub-subseccion", "bloques": [...]},
       {"tipo": "subsubsub",  "titulo": "Nivel 4",        "bloques": [...]},
       {"tipo": "referencia", "texto": "Autor, A. (2024). *Titulo*. Fuente."},
       {"tipo": "imagen",     "ruta": "figura1.png", "ancho_cm": 14,
        "titulo": "Flujo del proceso"},
       {"tipo": "tabla", "rotulo": "Tabla 1.", "titulo": "Titulo de la tabla",
        "columnas": ["A", "B"], "filas": [["1", "2"]],
        "nota": "Elaboracion propia.", "ancho": [4000, 5026]}
     ]}
  ]
}

La numeracion de secciones (I., II., ...) viene del estilo Titulo1 de la
plantilla y es automatica. Las subsecciones (2.1, 2.1.1) se numeran con un
abstractNum por seccion cuyo contador de nivel 0 arranca en el numero de
seccion. No escribas las numeraciones en el titulo.
"""

import json
import re
import shutil
import struct
import subprocess
import sys
import tempfile
import zipfile
from pathlib import Path

# ------------------------------------------------------------------ basicos


def esc(t):
    return t.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;")


def roman(n):
    vals = ((10, "X"), (9, "IX"), (5, "V"), (4, "IV"), (1, "I"))
    out = ""
    for v, s in vals:
        while n >= v:
            out += s
            n -= v
    return out


def runs(texto, rpr_extra=""):
    """Texto con **negrita** y *cursiva* -> runs de Word."""
    out = []
    for tok in re.split(r"(\*\*[^*]+\*\*|\*[^*]+\*)", texto):
        if not tok:
            continue
        if tok.startswith("**") and tok.endswith("**"):
            cuerpo, extra = tok[2:-2], "<w:b/><w:bCs/>"
        elif tok.startswith("*") and tok.endswith("*"):
            cuerpo, extra = tok[1:-1], "<w:i/><w:iCs/>"
        else:
            cuerpo, extra = tok, ""
        out.append(f'<w:r><w:rPr>{extra}{rpr_extra}</w:rPr>'
                   f'<w:t xml:space="preserve">{esc(cuerpo)}</w:t></w:r>')
    return "".join(out)


def parrafos(doc):
    return re.findall(r"<w:p[ >].*?</w:p>", doc, re.S)


def es_para_completo(p):
    """Descarta los 'parrafos' que en realidad son el comienzo de un parrafo
    con cuadro de texto incrustado: la regex no puede anidar y un match
    truncado corrompería el documento al reemplazarlo."""
    if "<w:txbxContent" in p and "</w:txbxContent>" not in p:
        return False
    return "<w:tbl>" not in p


def texto_parrafo(p):
    return "".join(re.findall(r"<w:t[^>]*>([^<]*)</w:t>", p))


# ------------------------------------------------------------------ estilos

RPR_B = ('<w:rPr><w:b/><w:bCs/><w:color w:val="404040" w:themeColor="text1"'
         ' w:themeTint="BF"/><w:lang w:eastAsia="es-CL"/></w:rPr>')
RPR_N = ('<w:rPr><w:color w:val="404040" w:themeColor="text1"'
         ' w:themeTint="BF"/><w:lang w:eastAsia="es-CL"/></w:rPr>')


class Plantilla:
    """Genera los bloques con los estilos de la plantilla ABPro.

    La plantilla nueva no trae parrafos de ejemplo para subsecciones ni
    referencias, asi que en vez de clonar prototipos se sintetizan parrafos
    que referencian los estilos por su id (Subtitulo1, Subtitulo2,
    Prrafodelista, PARRAFO, BIBLIOGRAFA1, TDC1..TDC3)."""

    def __init__(self, ancho_util, sin_num=False):
        self.ancho_util = ancho_util
        self.sin_num = sin_num

    # -------------------------------------------------------------- titulos
    def titulo(self, t):
        num = ('<w:numPr><w:ilvl w:val="0"/><w:numId w:val="0"/></w:numPr>'
               if self.sin_num else "")
        return f'<w:p><w:pPr><w:pStyle w:val="Ttulo1"/>{num}</w:pPr>{runs(t)}</w:p>'

    def _seccion_parrafo(self, estilo, t, nid, nivel, sangria):
        num = (f'<w:numPr><w:ilvl w:val="{nivel}"/>'
               f'<w:numId w:val="{nid}"/></w:numPr>') if nid else ""
        # pestaña en el borde del texto: sin ella, el tabulador tras el número
        # se iría al primer tope por defecto y el título quedaría desplazado
        tabs = f'<w:tabs><w:tab w:val="left" w:pos="{sangria[0]}"/></w:tabs>'
        return (f'<w:p><w:pPr><w:pStyle w:val="{estilo}"/>{num}{tabs}'
                f'<w:ind w:left="{sangria[0]}" w:hanging="{sangria[1]}"/></w:pPr>'
                f'{runs(t)}</w:p>')

    def sub(self, t, nid):
        return self._seccion_parrafo("Subtitulo1", t, nid, 1, ("1080", "720"))

    def subsub(self, t, nid):
        return self._seccion_parrafo("Subtitulo2", t, nid, 2, ("1620", "900"))

    def subsubsub(self, t, nid):
        return self._seccion_parrafo("Prrafodelista", t, nid, 3, ("2160", "1080"))

    # -------------------------------------------------------------- cuerpo
    def parrafo(self, t):
        return f'<w:p><w:pPr><w:pStyle w:val="PARRAFO"/></w:pPr>{runs(t)}</w:p>'

    def parrafo_centrado(self, t):
        return (f'<w:p><w:pPr><w:pStyle w:val="PARRAFO"/>'
                f'<w:jc w:val="center"/></w:pPr>{runs(t)}</w:p>')

    def bullet(self, t, nid, nivel=0):
        return (f'<w:p><w:pPr><w:pStyle w:val="PARRAFO"/>'
                f'<w:numPr><w:ilvl w:val="{nivel}"/><w:numId w:val="{nid}"/></w:numPr>'
                f'<w:tabs><w:tab w:val="left" w:pos="720"/></w:tabs>'
                f'<w:spacing w:after="120"/><w:jc w:val="left"/></w:pPr>'
                f'{runs(t)}</w:p>')

    def numerado(self, t, nid):
        return (f'<w:p><w:pPr><w:pStyle w:val="PARRAFO"/>'
                f'<w:numPr><w:ilvl w:val="0"/><w:numId w:val="{nid}"/></w:numPr>'
                f'<w:tabs><w:tab w:val="left" w:pos="720"/></w:tabs>'
                f'<w:spacing w:after="120"/><w:jc w:val="left"/></w:pPr>'
                f'{runs(t)}</w:p>')

    def referencia(self, t, apa=True, doble=True):
        ind = '<w:ind w:left="720" w:hanging="720"/>' if apa else ""
        linea = "480" if doble else "240"
        return (f'<w:p><w:pPr><w:pStyle w:val="BIBLIOGRAFA1"/>'
                f'<w:spacing w:after="0" w:line="{linea}" w:lineRule="auto"/>'
                f'{ind}</w:pPr>{runs(t)}</w:p>')

    # -------------------------------------------------------------- imagen
    def imagen(self, ruta, ctx, ancho_cm=14.0, titulo=None):
        ctx["fig"] += 1
        k = ctx["fig"]
        ruta = Path(ruta)
        if not ruta.is_file():
            raise SystemExit(f"No encuentro la imagen: {ruta}")
        datos = ruta.read_bytes()
        if ruta.suffix.lower() != ".png" or datos[:8] != b"\x89PNG\r\n\x1a\n":
            raise ValueError(f"la imagen debe ser PNG: {ruta}")
        wpx, hpx = struct.unpack(">II", datos[16:24])
        cx = int(float(ancho_cm) * 360000)
        cy = int(cx * hpx / wpx)
        destino = f"figura{k}.png"
        rid = f"rIdFig{k}"
        ctx["media"].append((destino, datos))
        ctx["rels"].append((rid, destino))
        did = 900 + k
        dib = (
            '<w:r><w:drawing>'
            '<wp:inline xmlns:wp="http://schemas.openxmlformats.org/drawingml/'
            '2006/wordprocessingDrawing" distT="0" distB="0" distL="0" distR="0">'
            f'<wp:extent cx="{cx}" cy="{cy}"/><wp:effectExtent l="0" t="0" r="0" b="0"/>'
            f'<wp:docPr id="{did}" name="Figura {k}"/>'
            '<wp:cNvGraphicFramePr><a:graphicFrameLocks xmlns:a="http://schemas.'
            'openxmlformats.org/drawingml/2006/main" noChangeAspect="1"/>'
            '</wp:cNvGraphicFramePr>'
            '<a:graphic xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main">'
            '<a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture">'
            '<pic:pic xmlns:pic="http://schemas.openxmlformats.org/drawingml/'
            '2006/picture">'
            f'<pic:nvPicPr><pic:cNvPr id="{did}" name="{destino}"/><pic:cNvPicPr>'
            '<a:picLocks noChangeAspect="1"/></pic:cNvPicPr></pic:nvPicPr>'
            f'<pic:blipFill><a:blip r:embed="{rid}"/><a:stretch><a:fillRect/>'
            '</a:stretch></pic:blipFill>'
            f'<pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="{cx}" cy="{cy}"/>'
            '</a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr>'
            '</pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r>'
        )
        out = (f'<w:p><w:pPr><w:spacing w:after="120"/>'
               f'<w:jc w:val="center"/></w:pPr>{dib}</w:p>')
        if titulo:
            out += self.parrafo_centrado(f"**Figura {k}.** *{titulo}*")
        return out

    # -------------------------------------------------------------- tabla
    def tabla(self, rotulo, titulo, columnas, filas, nota, anchos=None):
        n = len(columnas)
        ancho = self.ancho_util
        anchos = [float(w) for w in (anchos or [ancho / n] * n)]
        if sum(anchos) > ancho:
            anchos = [w * ancho / sum(anchos) for w in anchos]
        anchos = [int(round(w)) for w in anchos]
        anchos[-1] += ancho - sum(anchos)
        borde = "<w:tblBorders>" + "".join(
            f'<w:{l} w:val="single" w:sz="4" w:space="0" w:color="BFBFBF"/>'
            for l in ("top", "left", "bottom", "right", "insideH", "insideV")
        ) + "</w:tblBorders>"

        def celda(txt, w, negrita=False, fill=None):
            sh = f'<w:shd w:val="clear" w:color="auto" w:fill="{fill}"/>' if fill else ""
            b = "<w:b/><w:bCs/>" if negrita else ""
            return (
                f'<w:tc><w:tcPr><w:tcW w:w="{w}" w:type="dxa"/>{sh}'
                f'<w:vAlign w:val="center"/></w:tcPr>'
                f'<w:p><w:pPr><w:spacing w:before="40" w:after="40"/>'
                f'<w:jc w:val="left"/><w:rPr>{b}<w:sz w:val="20"/>'
                f'<w:szCs w:val="20"/></w:rPr></w:pPr>'
                f'<w:r><w:rPr>{b}<w:sz w:val="20"/><w:szCs w:val="20"/></w:rPr>'
                f'<w:t xml:space="preserve">{esc(str(txt))}</w:t></w:r></w:p></w:tc>'
            )

        grid = "".join(f'<w:gridCol w:w="{w}"/>' for w in anchos)
        cab = "".join(celda(c, w, True, "F2F2F2") for c, w in zip(columnas, anchos))
        cuerpo = ""
        for i, f in enumerate(filas):
            fill = "FAFAFA" if i % 2 else None
            cuerpo += "<w:tr>" + "".join(
                celda(c, w, False, fill) for c, w in zip(f, anchos)) + "</w:tr>"
        tbl = (
            f'<w:tbl><w:tblPr><w:tblStyle w:val="Tablanormal"/>'
            f'<w:tblW w:w="{ancho}" w:type="dxa"/>{borde}'
            f'<w:tblLayout w:type="fixed"/>'
            f'<w:tblCellMar><w:left w:w="80" w:type="dxa"/>'
            f'<w:right w:w="80" w:type="dxa"/></w:tblCellMar></w:tblPr>'
            f"<w:tblGrid>{grid}</w:tblGrid>"
            f"<w:tr><w:trPr><w:tblHeader/></w:trPr>{cab}</w:tr>{cuerpo}</w:tbl>"
        )
        # APA 7 pide la palabra «Nota.» en cursiva y el resto en redonda
        return (self.parrafo(f"**{rotulo}**")
                + self.parrafo(f"*{titulo}*")
                + tbl
                + self.parrafo(f"*Nota.* {nota}"))

    # -------------------------------------------------------------- indice
    def toc_linea(self, estilo, numero, titulo, pagina):
        def r(t):
            return ('<w:r><w:rPr><w:noProof/><w:color w:val="404040"'
                    ' w:themeColor="text1" w:themeTint="BF"/></w:rPr>'
                    f'<w:t xml:space="preserve">{esc(t)}</w:t></w:r>')
        return (f'<w:p><w:pPr><w:pStyle w:val="{estilo}"/></w:pPr>'
                + r(numero) + '<w:r><w:tab/></w:r>'
                + r(titulo) + '<w:r><w:tab/></w:r>'
                + r(str(pagina)) + "</w:p>")


# ------------------------------------------------------------------ cuerpo


def recolectar(secciones):
    """Entradas del indice en orden, con su numero jerarquico (I., 2.1, 2.1.1)."""
    ent = []
    NIVEL = {"sub": 1, "subsub": 2, "subsubsub": 3}

    for i, s in enumerate(secciones, start=1):
        ent.append((0, f"{roman(i)}.", s["titulo"]))

        def rec(bloques, camino):
            cont = {}
            for b in bloques:
                nivel = NIVEL.get(b["tipo"])
                if nivel is None:
                    continue
                cont[nivel] = cont.get(nivel, 0) + 1
                for k in [k for k in cont if k > nivel]:
                    del cont[k]
                nuevo = camino[: nivel - 1] + [str(cont[nivel])]
                ent.append((nivel, f"{i}." + ".".join(nuevo), b["titulo"]))
                rec(b.get("bloques", []), nuevo)

        rec(s.get("bloques", []), [])
    return ent


def cuenta_numeros(bloques):
    n = 0
    for b in bloques:
        if b["tipo"] == "numeros":
            n += 1
        for l in ("sub", "subsub", "subsubsub"):
            if b["tipo"] == l:
                n += cuenta_numeros(b.get("bloques", []))
    return n


def emitir(bloques, P, nid, ctx):
    out = []
    for b in bloques:
        t = b["tipo"]
        if t == "parrafo":
            out.append(P.parrafo(b["texto"]))
        elif t == "bullets":
            out += [P.bullet(i, ctx["bullet_nid"]) for i in b["items"]]
        elif t == "numeros":
            nid_lista = ctx["nums_lista"][ctx["nums_i"]]
            ctx["nums_i"] += 1
            out += [P.numerado(i, nid_lista) for i in b["items"]]
        elif t == "referencia":
            out.append(P.referencia(b["texto"], ctx["apa"], ctx["ref_doble"]))
        elif t == "sub":
            out.append(P.sub(b["titulo"], nid))
            out.append(emitir(b.get("bloques", []), P, nid, ctx))
        elif t == "subsub":
            out.append(P.subsub(b["titulo"], nid))
            out.append(emitir(b.get("bloques", []), P, nid, ctx))
        elif t == "subsubsub":
            out.append(P.subsubsub(b["titulo"], nid))
            out.append(emitir(b.get("bloques", []), P, nid, ctx))
        elif t == "imagen":
            out.append(P.imagen(b["ruta"], ctx, b.get("ancho_cm", 14),
                                b.get("titulo")))
        elif t == "tabla":
            out.append(P.tabla(b["rotulo"], b["titulo"], b["columnas"],
                               b["filas"], b.get("nota", "Elaboración propia."),
                               b.get("ancho")))
        else:
            raise ValueError(f"tipo de bloque desconocido: {t}")
    return "".join(out)


# --------------------------------------------------------------- numeracion

ABSTRACT_SECCION = """<w:abstractNum w:abstractNumId="{aid}">
<w:nsid w:val="{hex}"/><w:multiLevelType w:val="multilevel"/>
<w:tmpl w:val="{hex}"/>
<w:lvl w:ilvl="0"><w:start w:val="{n}"/><w:numFmt w:val="decimal"/><w:lvlText w:val="%1."/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="360" w:hanging="360"/></w:pPr></w:lvl>
<w:lvl w:ilvl="1"><w:start w:val="1"/><w:numFmt w:val="decimal"/><w:lvlText w:val="%1.%2."/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="1080" w:hanging="720"/></w:pPr></w:lvl>
<w:lvl w:ilvl="2"><w:start w:val="1"/><w:numFmt w:val="decimal"/><w:lvlText w:val="%1.%2.%3."/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="1620" w:hanging="900"/></w:pPr></w:lvl>
<w:lvl w:ilvl="3"><w:start w:val="1"/><w:numFmt w:val="decimal"/><w:lvlText w:val="%1.%2.%3.%4."/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="2160" w:hanging="1080"/></w:pPr></w:lvl>
</w:abstractNum>"""

ABSTRACT_BULLET = """<w:abstractNum w:abstractNumId="{aid}">
<w:nsid w:val="{hex}"/><w:multiLevelType w:val="hybridMultilevel"/>
<w:tmpl w:val="{hex}"/>
<w:lvl w:ilvl="0"><w:start w:val="1"/><w:numFmt w:val="bullet"/><w:lvlText w:val="&#xF0B7;"/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="720" w:hanging="360"/></w:pPr><w:rPr><w:rFonts w:ascii="Symbol" w:hAnsi="Symbol" w:hint="default"/></w:rPr></w:lvl>
<w:lvl w:ilvl="1"><w:start w:val="1"/><w:numFmt w:val="bullet"/><w:lvlText w:val="o"/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="1080" w:hanging="360"/></w:pPr><w:rPr><w:rFonts w:ascii="Courier New" w:hAnsi="Courier New" w:hint="default"/></w:rPr></w:lvl>
<w:lvl w:ilvl="2"><w:start w:val="1"/><w:numFmt w:val="bullet"/><w:lvlText w:val="&#xF0A7;"/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="1440" w:hanging="360"/></w:pPr><w:rPr><w:rFonts w:ascii="Wingdings" w:hAnsi="Wingdings" w:hint="default"/></w:rPr></w:lvl>
</w:abstractNum>"""

ABSTRACT_NUMEROS = """<w:abstractNum w:abstractNumId="{aid}">
<w:nsid w:val="{hex}"/><w:multiLevelType w:val="hybridMultilevel"/>
<w:tmpl w:val="{hex}"/>
<w:lvl w:ilvl="0"><w:start w:val="1"/><w:numFmt w:val="decimal"/><w:lvlText w:val="%1."/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="720" w:hanging="360"/></w:pPr></w:lvl>
<w:lvl w:ilvl="1"><w:start w:val="1"/><w:numFmt w:val="decimal"/><w:lvlText w:val="%1.%2."/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="1080" w:hanging="360"/></w:pPr></w:lvl>
</w:abstractNum>"""


def patch_numbering(xml, n_secciones, n_listas):
    """Un abstractNum + num por seccion (contador de nivel 0 = numero de
    seccion: de ahi salen el 2.1, el 5.1.1, etc.), mas los abstractNum de
    vinetas y listas numeradas. La seccion 1 tambien lleva el suyo, o sus
    subsecciones no podrian decir 1.1."""
    base_ab = max(int(x) for x in re.findall(r'<w:abstractNum w:abstractNumId="(\d+)"', xml)) + 1
    base_num = max(int(x) for x in re.findall(r'<w:num w:numId="(\d+)"', xml)) + 1
    nuevos_ab, nuevos_num, mapa = [], [], {}
    for i in range(1, n_secciones + 1):
        aid = base_ab + i - 1
        nid = base_num + i - 1
        nuevos_ab.append(ABSTRACT_SECCION.format(aid=aid, n=i, hex=f"{aid:08X}"))
        nuevos_num.append(f'<w:num w:numId="{nid}"><w:abstractNumId w:val="{aid}"/></w:num>')
        mapa[i] = nid
    ab_bullet = base_ab + n_secciones
    nid_bullet = base_num + n_secciones
    nuevos_ab.append(ABSTRACT_BULLET.format(aid=ab_bullet, hex=f"{ab_bullet:08X}"))
    nuevos_num.append(f'<w:num w:numId="{nid_bullet}"><w:abstractNumId w:val="{ab_bullet}"/></w:num>')
    ab_nums = ab_bullet + 1
    nuevos_ab.append(ABSTRACT_NUMEROS.format(aid=ab_nums, hex=f"{ab_nums:08X}"))
    listas = []
    for k in range(n_listas):
        nid = nid_bullet + 1 + k
        listas.append(nid)
        nuevos_num.append(
            f'<w:num w:numId="{nid}"><w:abstractNumId w:val="{ab_nums}"/>'
            f'<w:lvlOverride w:ilvl="0"><w:startOverride w:val="1"/>'
            f'</w:lvlOverride></w:num>')
    xml = xml.replace("</w:abstractNum>", "</w:abstractNum>" + "".join(nuevos_ab), 1)
    # las entradas <w:num> llevan atributos extra (w16cid:durableId): hay que
    # aceptar cualquier cosa antes del '>' de cierre
    xml = re.sub(r'(<w:num w:numId="\d+"[^>]*>.*?</w:num>)(?!.*<w:num w:numId=)',
                 lambda m: m.group(1) + "".join(nuevos_num), xml, count=1, flags=re.S)
    return xml, mapa, nid_bullet, listas


def patch_estilos(xml):
    """Arregla las pestanas de los estilos del indice y de las subsecciones.

    TDC1 queda con una pestana izquierda mas ancha (los numeros romanos largos
    como XIII. ya no caben en los 426 twips de fabrica) y TDC2/TDC3 la estrenan:
    sin pestana izquierda, el tabulador tras el numero salta al punto de pagina
    y la linea sale con puntos por medio.

    Subtitulo1 trae una pestana en 709 que choca con el salto tras el numero
    de la subseccion: el tabulador va al primer tope mayor que la etiqueta, y
    el estilo aporta el suyo a la lista del parrafo. Se mueve a 1080, que es
    donde arranca el texto de las subsecciones."""
    xml = xml.replace(
        '<w:tabs><w:tab w:val="left" w:pos="426"/>'
        '<w:tab w:val="right" w:leader="dot" w:pos="10490"/></w:tabs>',
        '<w:tabs><w:tab w:val="left" w:pos="560"/>'
        '<w:tab w:val="right" w:leader="dot" w:pos="10490"/></w:tabs>')
    xml = xml.replace(
        '<w:tabs><w:tab w:val="right" w:leader="dot" w:pos="10490"/></w:tabs>',
        '<w:tabs><w:tab w:val="left" w:pos="940"/>'
        '<w:tab w:val="right" w:leader="dot" w:pos="10490"/></w:tabs>')
    xml = re.sub(
        r'(<w:style w:type="paragraph" w:styleId="TDC3"[^>]*>.*?<w:pPr>)<w:spacing',
        r'\1<w:tabs><w:tab w:val="left" w:pos="1260"/>'
        r'<w:tab w:val="right" w:leader="dot" w:pos="10490"/></w:tabs><w:spacing',
        xml, count=1, flags=re.S)
    xml = xml.replace(
        '<w:tabs><w:tab w:val="left" w:pos="709"/></w:tabs>',
        '<w:tabs><w:tab w:val="left" w:pos="1080"/></w:tabs>')
    return xml


# ---------------------------------------------------------------- portada


def reemplazar_parrafo(doc, marcador, nuevo):
    """Sustituye el texto de los parrafos cuyo texto coincide con el marcador,
    conservando intacto el formato del parrafo. El texto del parrafo puede
    estar repartido en varios runs, asi que se reescribe el primero y se
    vacian los demas en una sola pasada. nuevo='' borra el texto (se usa para
    quitar el placeholder de subtitulo); nuevo=None no hace nada."""
    if nuevo is None:
        return doc
    for p in parrafos(doc):
        if not es_para_completo(p):
            continue
        if texto_parrafo(p).strip() != marcador.strip():
            continue
        visto = {"primero": True}

        def _sub(m):
            if visto["primero"]:
                visto["primero"] = False
                return f"{m.group(1)}{esc(nuevo)}{m.group(3)}"
            return f"{m.group(1)}{m.group(3)}"

        doc = doc.replace(p, re.sub(r"(<w:t[^>]*>)([^<]*)(</w:t>)", _sub, p), 1)
    return doc


def set_campo(doc, etiqueta, valor):
    """Sustituye un campo de portada: etiqueta en negrita y valor en redonda,
    como estan armados los campos en la plantilla."""
    base = etiqueta.rstrip(":")
    etiqueta = etiqueta if etiqueta.endswith(":") else etiqueta + ":"
    for p in parrafos(doc):
        if not es_para_completo(p):
            continue
        txt = texto_parrafo(p).strip()
        if not txt.startswith(base) or len(txt) > 80:
            continue
        head = p[: p.rindex("</w:pPr>") + 8] if "</w:pPr>" in p else "<w:p>"
        nuevos = (f'<w:r>{RPR_B}<w:t xml:space="preserve">{esc(etiqueta)} '
                  f'</w:t></w:r>'
                  f'<w:r>{RPR_N}<w:t xml:space="preserve">{esc(valor)}</w:t></w:r>')
        doc = doc.replace(p, head + nuevos + "</w:p>", 1)
    return doc


def aplicar_portada(doc, portada):
    # titulo y subtitulo viven en un cuadro de texto flotante
    if portada.get("titulo"):
        doc = reemplazar_parrafo(doc, "TITULO A IMPLEMENTAR", portada["titulo"])
    doc = reemplazar_parrafo(doc, "SUBTITULO", portada.get("subtitulo") or "")
    for etiqueta, clave in (
            ("Asignatura:", "asignatura"),
            ("Sección:", "seccion"),
            ("Académico guía:", "academico"),
            ("Integrantes del equipo:", "integrantes"),
            ("Fecha de entrega:", "fecha")):
        valor = portada.get(clave)
        if valor is None:
            continue
        if clave == "integrantes":
            valor = ", ".join(valor)
        if valor:
            doc = set_campo(doc, etiqueta, valor)
    return doc


INSTRUCCIONES = (
    "Una vez finalizado el informe, actualiza esta tabla de contenidos",
    "Una vez finalizado el informe, elimina las instrucciones",
    "Recuerda completar el pie de página",
)


def quitar_instrucciones(doc):
    """Elimina los parrafos de ayuda de la plantilla (los que el propio
    documento pide borrar antes de entregar)."""
    for p in parrafos(doc):
        if not es_para_completo(p):
            continue
        txt = texto_parrafo(p).strip()
        if any(txt.startswith(i) for i in INSTRUCCIONES):
            doc = doc.replace(p, "", 1)
    return doc


# ------------------------------------------------------------------ indice

TOC_INI = ('<w:r><w:fldChar w:fldCharType="begin" w:dirty="true"/></w:r>'
           '<w:r><w:instrText xml:space="preserve"> TOC \\h \\z \\t '
           '"Título1;1;Subtitulo1;2;Subtitulo2;3" </w:instrText></w:r>'
           '<w:r><w:fldChar w:fldCharType="separate"/></w:r>')
TOC_FIN = '<w:r><w:fldChar w:fldCharType="end"/></w:r>'


def reemplazar_indice(doc, entradas, paginas, P, sin_num):
    """Sustituye el contenido cacheado del campo TOC por las secciones reales.
    El campo queda marcado como 'dirty', asi que Word recalcula las paginas al
    abrir el documento."""
    paras = parrafos(doc)
    ini = fin = None
    for i, p in enumerate(paras):
        if "TOC \\h \\z" in p:
            ini = i
            break
    if ini is None:
        return doc
    # el campo TOC contiene campos PAGEREF anidados, uno por entrada: hay que
    # contar la profundidad en vez de parar en el primer 'end'
    prof = 0
    for i in range(ini, len(paras)):
        prof += paras[i].count('w:fldCharType="begin"')
        prof -= paras[i].count('w:fldCharType="end"')
        if prof <= 0:
            fin = i
            break
    if fin is None:
        return doc
    lineas = []
    for nivel, numero, titulo in entradas:
        estilo = {0: "TDC1", 1: "TDC2", 2: "TDC3", 3: "TDC3"}[min(nivel, 3)]
        num = "" if (nivel == 0 and sin_num) else numero
        lineas.append(P.toc_linea(estilo, num, titulo, paginas.get(titulo, 1)))
    # el inicio del campo va dentro del primer parrafo, tras el pPr
    lineas[0] = lineas[0].replace("</w:pPr>", "</w:pPr>" + TOC_INI, 1)
    lineas[-1] = lineas[-1].replace("</w:p>", TOC_FIN + "</w:p>", 1)
    return doc.replace("".join(paras[ini:fin + 1]), "".join(lineas), 1)


# ------------------------------------------------------------------ APA 7

# Numero de pagina en el encabezado (solo con pagina_arriba): la plantilla ya
# lo trae abajo a la derecha, pero si el encargo exige APA estricto se sube.
# La sangria derecha lo deja antes del logo institucional, anclado arriba.
PAGINA_HDR = (
    '<w:p><w:pPr><w:pStyle w:val="Encabezado"/>'
    '<w:ind w:right="2600"/><w:jc w:val="right"/>'
    '<w:rPr><w:sz w:val="20"/><w:szCs w:val="20"/></w:rPr></w:pPr>'
    '<w:r><w:rPr><w:sz w:val="20"/><w:szCs w:val="20"/></w:rPr>'
    '<w:fldChar w:fldCharType="begin"/></w:r>'
    '<w:r><w:rPr><w:sz w:val="20"/><w:szCs w:val="20"/></w:rPr>'
    '<w:instrText xml:space="preserve"> PAGE \\* MERGEFORMAT </w:instrText></w:r>'
    '<w:r><w:rPr><w:sz w:val="20"/><w:szCs w:val="20"/></w:rPr>'
    '<w:fldChar w:fldCharType="separate"/></w:r>'
    '<w:r><w:rPr><w:sz w:val="20"/><w:szCs w:val="20"/></w:rPr>'
    '<w:t>1</w:t></w:r>'
    '<w:r><w:rPr><w:sz w:val="20"/><w:szCs w:val="20"/></w:rPr>'
    '<w:fldChar w:fldCharType="end"/></w:r></w:p>'
)

PAGE_MAR = ('<w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440"'
            ' w:header="448" w:footer="544" w:gutter="0"/>')


def aplicar_apa(document_xml):
    """APA 7 en lo que no rompe la plantilla institucional: margenes de una
    pulgada (la plantilla trae 2,50 cm). La portada, los titulos, el
    interlineado y el numero de pagina del pie se dejan como los trae la
    plantilla."""
    return re.sub(r"<w:pgMar [^>]*/>", PAGE_MAR, document_xml, count=1)


def mover_numero_arriba(tmp):
    """Pasa el numero de pagina del pie al encabezado (APA estricto). El pie
    conserva la barra roja institucional."""
    h = tmp / "word" / "header1.xml"
    if h.exists():
        x = h.read_text(encoding="utf-8")
        if 'w:fldCharType="begin"' not in x:
            h.write_text(x.replace("</w:hdr>", PAGINA_HDR + "</w:hdr>"),
                         encoding="utf-8")
    f = tmp / "word" / "footer1.xml"
    if f.exists():
        x = f.read_text(encoding="utf-8")
        x = re.sub(r"<w:sdt\b.*?</w:sdt>", "", x, count=1, flags=re.S)
        f.write_text(x, encoding="utf-8")


# ------------------------------------------------------------------ driver


def ancho_plantilla(doc, apa):
    """Ancho util de la caja de texto: 9360 twips con margenes APA."""
    if apa:
        return 9360
    m = re.search(r"<w:pgSz w:w=\"(\d+)\"", doc)
    pgw = int(m.group(1)) if m else 12240
    mr = re.search(r"w:right=\"(\d+)\"", doc[doc.index("<w:pgMar"):doc.index("<w:pgMar") + 300])
    ml = re.search(r"w:left=\"(\d+)\"", doc[doc.index("<w:pgMar"):doc.index("<w:pgMar") + 300])
    der = int(mr.group(1)) if mr else 1418
    izq = int(ml.group(1)) if ml else 1418
    return pgw - izq - der


def construir(contenido, plantilla, salida, paginas=None):
    paginas = paginas or {}
    tmp = Path(tempfile.gettempdir()) / "_abpro"
    if tmp.exists():
        shutil.rmtree(tmp)
    tmp.mkdir(parents=True)
    with zipfile.ZipFile(plantilla) as z:
        nombres = z.namelist()
        z.extractall(tmp)

    doc = (tmp / "word/document.xml").read_text(encoding="utf-8")
    num = (tmp / "word/numbering.xml").read_text(encoding="utf-8")

    apa = contenido.get("apa", True)
    secciones = contenido["secciones"]
    n_numeros = sum(cuenta_numeros(s.get("bloques", [])) for s in secciones)
    num, mapa, bullet_nid, nums_lista = patch_numbering(num, len(secciones), n_numeros)
    (tmp / "word/numbering.xml").write_text(num, encoding="utf-8")

    est = tmp / "word" / "styles.xml"
    est.write_text(patch_estilos(est.read_text(encoding="utf-8")), encoding="utf-8")

    P = Plantilla(ancho_plantilla(doc, apa),
                  sin_num=bool(contenido.get("sin_numeracion")))
    ctx = {"fig": 0, "media": [], "rels": [],
           "bullet_nid": bullet_nid, "nums_lista": nums_lista, "nums_i": 0,
           "apa": apa, "ref_doble": contenido.get("ref_doble", True)}

    doc = aplicar_portada(doc, contenido.get("portada", {}))
    doc = quitar_instrucciones(doc)
    doc = reemplazar_indice(doc, recolectar(secciones), paginas, P,
                            bool(contenido.get("sin_numeracion")))

    # pie de pagina: la plantilla pide poner el area academica y la carrera
    pie = contenido.get("portada", {}).get("pie")
    if pie:
        f1 = tmp / "word" / "footer1.xml"
        x = f1.read_text(encoding="utf-8")
        x = reemplazar_parrafo(x, "Desarrollo del Proyecto de Título", pie)
        f1.write_text(x, encoding="utf-8")

    # cuerpo: sustituye todo desde el primer titulo de seccion de ejemplo
    m = re.search(r'<w:pStyle w:val="Ttulo1"\s*/>', doc)
    pos = m.start()
    ini = max(doc.rfind("<w:p ", 0, pos), doc.rfind("<w:p>", 0, pos))
    fin = doc.rindex("</w:p>") + len("</w:p>")
    cola = doc[fin:]

    cuerpo = []
    for idx, s in enumerate(secciones, start=1):
        cuerpo.append(P.titulo(s["titulo"]))
        cuerpo.append(emitir(s.get("bloques", []), P, mapa.get(idx), ctx))
    doc = doc[:ini] + "".join(cuerpo) + cola

    # APA 7 en margenes y, opcionalmente, numero de pagina arriba
    if apa:
        doc = aplicar_apa(doc)
    (tmp / "word/document.xml").write_text(doc, encoding="utf-8")

    if contenido.get("pagina_arriba"):
        mover_numero_arriba(tmp)

    # figuras: relaciones y archivos de medios
    if ctx["rels"]:
        rels = tmp / "word" / "_rels" / "document.xml.rels"
        rx = rels.read_text(encoding="utf-8")
        extra = "".join(
            f'<Relationship Id="{rid}" Type="http://schemas.openxmlformats.org/'
            f'officeDocument/2006/relationships/image" Target="media/{nombre}"/>'
            for rid, nombre in ctx["rels"])
        rx = rx.replace("</Relationships>", extra + "</Relationships>")
        rels.write_text(rx, encoding="utf-8")
        for nombre, datos in ctx["media"]:
            (tmp / "word" / "media" / nombre).write_bytes(datos)

    salida = Path(salida)
    with zipfile.ZipFile(salida, "w", zipfile.ZIP_DEFLATED) as z:
        for n in nombres:
            if n.startswith("[trash]") or n.endswith(".dat"):
                continue  # residuo de plantillas antiguas; con el, no valida
            f = tmp / n
            if f.exists():
                z.write(f, n)
        for nombre, _ in ctx["media"]:
            z.write(tmp / "word" / "media" / nombre, f"word/media/{nombre}")
    return salida


def paginas_reales(pdf, entradas):
    """Pagina en que aparece cada titulo, saltando las paginas del indice."""
    try:
        txt = subprocess.run(["pdftotext", "-layout", "-enc", "UTF-8", str(pdf), "-"],
                             capture_output=True, text=True).stdout
    except FileNotFoundError:
        return {}
    pags = txt.split("\f")
    es_indice = [len(re.findall(r"\.{4,}", p)) >= 5 for p in pags]

    def normaliza(s):
        s = re.sub(r"\s+", " ", s.strip().lower())
        # quita el numero que antepone Word: "vi.", "5.3.", "2.1.1.1."
        s = re.sub(r"^(?:[ivxl]+\.|\d+(?:\.\d+)*\.?)\s*", "", s)
        return s.rstrip(".:")

    out = {}
    cursor = 0  # los titulos aparecen en orden: no se retrocede nunca
    for _, _, titulo in entradas:
        objetivo = normaliza(titulo)
        if not objetivo:
            continue
        for i in range(cursor, len(pags)):
            if es_indice[i]:
                continue
            if any(normaliza(l) == objetivo for l in pags[i].splitlines()):
                out[titulo] = i + 1
                cursor = i
                break
    return out


def buscar_plantilla(pista=None):
    """Localiza la plantilla: primero la ruta indicada, luego el directorio
    actual y el de adjuntos. Solo acepta nombres que suenen a plantilla
    (plantilla, TIHI84, ABPro): jamas un .docx generado."""
    import glob
    candidatos = []
    if pista:
        candidatos.append(pista)
    candidatos += [c for c in glob.glob("*.docx")
                   if any(k in Path(c).name.lower()
                          for k in ("plantilla", "tihi84", "abpro"))]
    candidatos += glob.glob("**/*lantilla*.docx")
    candidatos += glob.glob("/sessions/*/mnt/uploads/*lantilla*.docx")
    candidatos += glob.glob("/sessions/*/mnt/uploads/*TIHI84*.docx")
    for c in candidatos:
        if Path(c).is_file():
            return Path(c)
    raise SystemExit(
        "No encuentro la plantilla. Pasa la ruta como tercer argumento:\n"
        "    python3 gen.py contenido.json salida.docx /ruta/LA_PLANTILLA.docx")


def cmd_soffice():
    """Devuelve el comando para convertir a PDF con LibreOffice."""
    import glob
    candidatos = [
        *glob.glob("/sessions/*/mnt/.claude/skills/docx/scripts/office/soffice.py"),
        str(Path.home() / ".claude/skills/docx/scripts/office/soffice.py"),
        str(Path.cwd() / "skills/docx/scripts/office/soffice.py"),
    ]
    for c in candidatos:
        if Path(c).is_file():
            return ["python3", c, "--headless", "--convert-to", "pdf"]
    return ["soffice", "--headless", "--convert-to", "pdf"]


def render(docx, destino_nombre):
    """Convierte a PDF en un directorio nuevo. LibreOffice no sobrescribe un
    PDF existente, asi que cada pasada usa su propio directorio; de lo
    contrario se leeria un render viejo y las paginas saldrian corridas."""
    out = Path(tempfile.gettempdir()) / "renders" / destino_nombre
    out.mkdir(parents=True, exist_ok=True)
    for viejo in out.glob("*.pdf"):
        viejo.unlink()
    try:
        res = subprocess.run(cmd_soffice() + [str(docx), "--outdir", str(out)],
                             capture_output=True)
    except FileNotFoundError:
        return None
    if res.returncode != 0:
        return None
    pdfs = list(out.glob("*.pdf"))
    return pdfs[0] if pdfs else None


def main():
    datos = json.loads(Path(sys.argv[1]).read_text(encoding="utf-8"))
    salida = Path(sys.argv[2]).resolve()
    plantilla = buscar_plantilla(sys.argv[3] if len(sys.argv) > 3 else None)
    print("plantilla:", plantilla)
    entradas = recolectar(datos["secciones"])
    print(f"secciones: {len(datos['secciones'])}, titulos en el indice: {len(entradas)}")
    paginas = {}
    for intento in range(3):
        construir(datos, plantilla, salida, paginas)
        pdf = render(salida, f"pasada{intento + 1}")
        if pdf is None:
            print("  (sin render; Word calculara las paginas del indice)")
            break
        nuevas = paginas_reales(pdf, entradas)
        print(f"  pasada {intento + 1}: {len(nuevas)}/{len(entradas)} titulos "
              f"-> paginas {sorted(set(nuevas.values()))}")
        if nuevas == paginas or not nuevas:
            break
        paginas = nuevas
    print("OK ->", salida)


if __name__ == "__main__":
    main()
```

