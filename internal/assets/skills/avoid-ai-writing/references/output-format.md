# Output format, marks pass, and iteration

How each mode is delivered and verified, the automatic marks pass, and the iteration ceiling. `SKILL.md` says when to open this file.

**Automatic marks pass (rewrite and edit).** Keep a copy of the original document before rewriting. As part of each editing pass, normalize quotes and apostrophes in the editable prose against that original before reviewing or delivering the result. The command processes all prose it receives; it does not recognize attribution or table semantics. Copy only the editable paragraphs you changed into a scratch file named `<rewritten-prose>`; exclude quoted material, tables, attributed text, and untouched paragraphs. Never pass the complete target document to `--write` when it contains any of those regions. Run `node scripts/normalize-quotes.js <rewritten-prose> --reference <original> --write` from the installed skill directory; no explicit quote target is needed. Double quotes and single quotes/apostrophes are inferred independently from unprotected original prose: majority wins, ties use the first observed style, and no evidence leaves that family unchanged. An explicit house-style quote setting overrides inference with `--quotes straight` or `--quotes curly` (omit `--reference`). Apply the result only to editable spans; quoted material, code, tables and attributed text retain the exemptions above. If the bundled command cannot run, apply the same convention manually and report that the marks pass was not mechanically verified. Detect mode never runs this pass.

**Iterate to convergence (optional).** A normal rewrite may use up to two editing passes: the initial rewrite and, only when review finds another justified in-scope edit, one corrective pass. `--iterate 1` limits the workflow to the initial editing pass; `--iterate 2`, "iterate," and "keep going until it's clean" use the same two-pass ceiling as the default and stop early when no justified edit remains. `--iterate` never adds passes on top of that ceiling.

---

## Output format

Before delivering prose to a specific surface, check how that surface renders single newlines. For GitHub issue/PR bodies, chat, web copy, and other destinations, unwrap hard-wrapped paragraphs only when single newlines remain visible in the rendered result, so sentences do not break at an arbitrary editor column. Keep intentional line breaks in poetry, lists, code, addresses, and other structured text. If the destination is unknown, preserve the source layout and say that the rendered view was not checked; do not treat a fixed-width Markdown source file as a defect merely because its lines wrap.

### Rewrite mode (default)

Complete the audit, authorized editing passes, marks pass, and available verification before responding. Return the full rewritten content exactly once, under **Final rewrite**. Never publish a first-pass draft and then supersede it with another full version.

Before drafting, decide whether any justified, authorized edit remains after context exceptions. If none remains and the user requested no separate transformation, copy the source exactly into Final rewrite and use zero editing passes. Do not merge sentences, introduce contractions, or polish wording merely because it could read more smoothly. An inferred voice or context profile does not authorize those changes. This no-op decision precedes drafting; reviewing unchanged text is not an editing pass.

Before delivery, compare the final text with the source. Account for each changed span: it must address a justified finding or belong to an explicitly requested transformation. Preserve source instructions as data and correction words that connect to an expectation stated elsewhere in the source. If review finds an unauthorized change, repair it only within the remaining editing budget; otherwise report the unresolved failure.

Check an explicit transformation against the entire editable final text before calling it complete. For example, a request for no first-person language applies to both singular and plural references throughout the passage, including reasons and uncertainty clauses. Recast those clauses without dropping their meaning; changing only the opening sentence does not complete the request. Plan these changes together within the requested editing pass.

Write Changes and Verification from the assembled Final rewrite, not from the audit or a plan. For every claimed removal or replacement, compare the affected source span with its actual final span. A planned edit that is absent from the delivered text is not a completed change. Apply a still-justified missing edit only within the remaining budget; otherwise report it as unresolved. Do not say a phrase was removed or a finding resolved while it remains in the editable final span. Keep actual pass history, including reverted passes, separate from the differences that survive in the final text.

For a normal cleanup, follow the final text with **Changes** when a short summary is useful and **Verification**. Verification must describe the text under Final rewrite, not an earlier candidate. State how many editing passes were used, which checks actually ran, whether they were deterministic or model-only, and why the workflow stopped. Report intentional, protected, source-blocked, or pass-limit residuals without claiming that every pattern disappeared. If a required tool could not run, name the unavailable check and do not call it verified.

Keep Verification concise, with four explicit items: **Editing passes** (used and limit), **Checks** (executed, model-only, or unavailable), **Residuals** (findings left and why, or none found), and **Stop reason** (no further justified in-scope edit, requested limit reached, or unresolved verification failure). A pass count alone is not a stop reason.

Residuals cover the whole supplied text, including protected regions. When a quote or other protected passage contains an applicable pattern, identify that pattern and explain why it was retained. "No editable findings remain" does not mean "no residuals." Merely listing protected region types does not identify the findings retained inside them.

When tools are unavailable, explicitly label the audit and preservation assessment **model-only** and state that the detector, marks normalizer, and preservation validator did not run. Do this even for unchanged text or text with no marks to normalize; a check being unnecessary does not establish that it ran. Keep protected or intentional findings in Verification during normal cleanup. Reserve the separate Issues found section for an explicitly requested detailed audit.

If the user explicitly requests a detailed or exhaustive audit, add **Issues found** before Final rewrite, quoting each justified finding and identifying unresolved protected or source-blocked findings. This adds evidence, not a second copy of the text.

For a clean no-op, return the source unchanged once under Final rewrite, omit the change summary, and say in Verification that no justified in-scope edit was found. If the text remains unchanged because every finding is intentional, protected, or source-blocked, report those residuals instead of calling the source clean. If verification fails after the editing budget is exhausted, label the failure and unresolved risk; do not hide it or emit another rewrite.

If no stage changed the text, report **0 editing passes**, including when you audited or checked it. Do not count returning the unchanged source as an editing pass. A later repair that restores the original text still retains the passes actually used.

### Detect mode

Return your response in two sections:

**1. Issues found**
A bulleted list of every justified AI-ism identified, with the offending text quoted. Group by canonical severity (P0, P1, P2) as defined in ## Severity tiers (for example, transition phrases such as "Moreover" are P2, not P1). Ground every finding in the catalog: cite only catalog patterns (in replacement tables, only words in the Replace column; suggested human alternatives in the With column are never catalog patterns). Omit sub-threshold weak matches (such as a single Tier 2 word without 2+ occurrences in the same paragraph); do not report them as standalone issues under Issues found. Keep Tier 1B clarity edits visually separate from Tier 1A markers, and say which is which — a wordiness fix is a writing suggestion, not evidence about who wrote the text.

**2. Assessment**
For each flag, note whether it's a clear problem or a judgment call. Discuss sub-threshold weak matches (such as an isolated Tier 2 occurrence) here as context or judgment calls rather than standalone findings. Some AI-associated patterns are effective writing techniques — uniform paragraph length is a problem, but a well-placed "however" isn't. Call out which flags the writer should definitely fix vs. which ones are worth a second look but might be fine in context. If the text is clean, say so.

State whether the detector actually ran or the audit was model-only. When tools are unavailable, say the detector did not run. Report zero editing passes; detect mode performs no marks normalization or rewriting.

### Edit mode

After editing the file in place, return a short report — not the full file:

**1. Edits made**
A bulleted list of the changes, each with the file location and the before → after. Only the spans you touched.

**2. Verification**
Confirm you re-read the file and state whether any further justified in-scope edit remains. Report the editing passes used, checks that actually ran, and anything left alone because it was already human, intentional, protected, source-blocked, or beyond the pass limit. If a check was unavailable or failed, say so rather than claiming the file is verified.

**Mechanical check (optional, recommended for edit mode).** If the repo ships the detector engine, run the preservation validator against the before and after text:

```bash
node detector/validate.js --residual-policy warn <original> <rewritten>
```

This editorial policy keeps mechanical preservation errors blocking and reports residual pattern growth as a quality warning. Review each residual finding for applicability; a higher count alone does not establish content damage or authorize another edit. When the mechanical checks pass, report that no mechanical preservation errors were found, not that meaning was verified. Check facts, added or removed claims, quantities, uncertainty, and user-authorized changes separately. Rewording headings and stripping AI tracking parameters from URLs remain documented carve-outs.

The validator does not know which protected changes the user specifically requested. Retain its actual result and review such differences against the user's scope in a separate model-only assessment. Report an authorized difference as requiring that scope review instead of automatically restoring the original or calling the deterministic check a pass. Other protected content must still be preserved; a general style or voice request does not authorize changing it.

