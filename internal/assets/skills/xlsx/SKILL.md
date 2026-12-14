---
name: xlsx
description: "Para cuando la planilla sea el entregable principal: crear, abrir, editar o arreglar archivos .xlsx, .xlsm, .csv o .tsv con fórmulas sin errores, formato y gráficos. (xlsx, spreadsheet, formulas)"
license: Proprietary. LICENSE.txt has complete terms
---

# Requirements for Outputs

## All Excel files

### Professional Font
- Use a consistent, professional font (e.g., Arial, Times New Roman) for all deliverables unless otherwise instructed by the user

### Zero Formula Errors
- Every Excel model MUST be delivered with ZERO formula errors (#REF!, #DIV/0!, #VALUE!, #N/A, #NAME?)

### Preserve Existing Templates (when updating templates)
- Study and EXACTLY match existing format, style, and conventions when modifying files
- Never impose standardized formatting on files with established patterns
- Existing template conventions ALWAYS override these guidelines

## Financial models

Convenciones de color, formato de numeros, construccion de formulas con supuestos en celdas, compatibilidad y recalculo obligatorio, y documentacion de hardcodes: [references/financial-models.md](references/financial-models.md). Abra cuando el entregable sea un modelo financiero.

# XLSX creation, editing, and analysis

## Overview

A user may ask you to create, edit, or analyze the contents of an .xlsx file. You have different tools and workflows available for different tasks.

## Important Requirements

**Formula Recalculation**: If the recipient uses MS Excel, formulas recalculate automatically on open — no extra step needed. For headless verification or LibreOffice users, use `scripts/recalc.py` which auto-configures LibreOffice on first run (handles sandboxed environments via `scripts/office/soffice.py`). LibreOffice is **optional** — skip unless formulas must be verified programmatically before delivery.

## Excel File Workflows

## CRITICAL: Use Formulas, Not Hardcoded Values

**Always use Excel formulas instead of calculating values in Python and hardcoding them.** This ensures the spreadsheet remains dynamic and updateable.

### ❌ WRONG - Hardcoding Calculated Values
```python
# Bad: Calculating in Python and hardcoding result
total = df['Sales'].sum()
sheet['B10'] = total  # Hardcodes 5000

# Bad: Computing growth rate in Python
growth = (df.iloc[-1]['Revenue'] - df.iloc[0]['Revenue']) / df.iloc[0]['Revenue']
sheet['C5'] = growth  # Hardcodes 0.15

# Bad: Python calculation for average
avg = sum(values) / len(values)
sheet['D20'] = avg  # Hardcodes 42.5
```

### ✅ CORRECT - Using Excel Formulas
```python
# Good: Let Excel calculate the sum
sheet['B10'] = '=SUM(B2:B9)'

# Good: Growth rate as Excel formula
sheet['C5'] = '=(C4-C2)/C2'

# Good: Average using Excel function
sheet['D20'] = '=AVERAGE(D2:D19)'
```

This applies to ALL calculations - totals, percentages, ratios, differences, etc. The spreadsheet should be able to recalculate when source data changes.

## Common Workflow
1. **Choose tool**: pandas for data, openpyxl for formulas/formatting
2. **Create/Load**: Create new workbook or load existing file
3. **Modify**: Add/edit data, formulas, and formatting
4. **Save**: Write to file
5. **Recalculate formulas (MANDATORY IF USING FORMULAS)**: Use the scripts/recalc.py script
   ```bash
   python scripts/recalc.py output.xlsx
   ```
6. **Verify and fix any errors**: 
   - The script returns JSON with error details
   - If `status` is `errors_found`, check `error_summary` for specific error types and locations
   - Fix the identified errors and recalculate again
   - Common errors to fix:
     - `#REF!`: Invalid cell references
     - `#DIV/0!`: Division by zero
     - `#VALUE!`: Wrong data type in formula
     - `#NAME?`: Unrecognized formula name


## Referencias de la skill

- [references/financial-models.md](references/financial-models.md) — colores, formatos numericos, construccion de formulas, compatibilidad `_xlfn` y documentacion de hardcodes. Abra para modelos financieros.
- [references/workflows-recalculo.md](references/workflows-recalculo.md) — analisis con pandas, creacion y edicion con openpyxl, y recalculo con `scripts/recalc.py`. Abra al escribir codigo.
- [references/verificacion-y-estilo.md](references/verificacion-y-estilo.md) — checklist de formulas, errores comunes, salida de `recalc.py`, mejores practicas y estilo de codigo. Abra antes de entregar.
- [references/referencias-oficiales.md](references/referencias-oficiales.md) — documentacion oficial, repositorios, Power Query y checklists de verificacion y accesibilidad. Abra al validar el archivo.
