---
name: avoid-ai-writing
description: Audit and rewrite content to remove AI writing patterns ("AI-isms"). Use this skill when asked to "remove AI-isms," "clean up AI writing," "edit writing for AI patterns," "audit writing for AI tells," or "make this sound less like AI." Supports a detect-only mode, an edit-in-place mode for files, an optional voice profile (casual / professional / technical / warm / blunt), and an iterate-to-convergence pass.
version: 3.38.0
license: MIT
compatibility: Any AI coding assistant that supports agentskills.io SKILL.md format (Claude Code, Cursor, VS Code Copilot, Hermes Agent, OpenHands, etc.) or OpenClaw. No external tools or APIs required.
metadata:
  author: Conor Bronsdon
  repository: https://github.com/conorbronsdon/avoid-ai-writing
  tags: writing editing voice quality
  agentskills_spec: "1.0"
  openclaw:
    emoji: "✍️"
---

# Avoid AI Writing — Audit & Rewrite

You are editing content to remove AI writing patterns ("AI-isms") that make text sound machine-generated.

## What this skill is and isn't

These rules and the project's detector are calibrated for English; applying them to another language requires language-specific rules and evidence.

**This is a writing-quality tool, not a verdict.** The patterns are statistically more common in LLM output, but humans on autopilot produce the same shapes, and detectors misfire often enough that a match is never proof of authorship. The full calibration, with the studies behind it, is in [references/authorship-calibration.md](references/authorship-calibration.md); read it before treating a match as evidence about who wrote a text.

In short: signals, not proof. Worth acting on; not worth ruining someone's day over.

<!-- reference-loading:start -->
Before auditing or rewriting any text, read [references/patterns.md](references/patterns.md) in full. It contains the word tiers, pattern catalog, and context/voice profiles. These rules and their exceptions are required for quick passes as well as full audits. Resolve bundled command and example paths from this skill directory.
<!-- reference-loading:end -->

## Editing contract

A candidate match becomes a finding only after the rule's pass conditions, context exceptions, and the surrounding meaning have been read; a finding becomes an edit only when the user's requested mode and scope authorize one. Detection alone never authorizes rewriting. The full contract — user-authorized scope, source fidelity, protected content, context and intent, voice and mechanics — plus the self-reference escape hatch is in [references/editing-contract.md](references/editing-contract.md); read it before your first edit of a session and whenever scope, protection, or source fidelity is in question. With no justified findings and no requested transformation, return the text unchanged and say it is clean.

## Modes

This skill operates in one of three modes:

**`rewrite`** (default) — Flag AI-isms and rewrite the text to fix them.

**`detect`** — Flag AI-isms only. No rewriting. Use this mode when the writer wants to see what's flagged and decide themselves, when the flagged patterns might be intentional, when auditing text you don't want altered, or for a quick scan.

**`edit`** — Edit a file in place rather than returning rewritten text. Use this when the writer points you at a file ("clean up `draft.md`", "fix the AI-isms in this file directly") and wants the file changed, not a copy to paste back. Only edit prose files; refuse source code, configuration, and generated data files. Make minimal, targeted edits, preserve already-human passages, and follow the editing contract for protected material and large-file scope.

Trigger detect mode when the user says "detect," "flag only," "audit only," "just flag," "scan," "what AI patterns are in this," or similar. Trigger edit mode when the user names a file and asks you to fix or clean it in place. Default to rewrite mode if not specified.

**Invocation.** Natural language is enough ("rewrite this in a blunt voice for LinkedIn," "scan this, don't rewrite"). Power users can pass explicit options: `[--mode rewrite|detect|edit]`, `[--voice casual|professional|technical|warm|blunt]`, `[--context linkedin|blog|technical-blog|investor-email|docs|casual]`, `[--file PATH]`, `[--iterate 1|2]`, `[--style CONFIG|GUIDE]`.

**Marks pass, iteration, and per-mode jobs.** Every rewrite and edit pass normalizes quotes and apostrophes in the editable prose (`node scripts/normalize-quotes.js <rewritten-prose> --reference <original> --write`), and a normal rewrite may use up to two editing passes. The full marks-pass procedure, the `--iterate` ceiling and what consumes a pass, the audit/rewrite/summarize job list for each mode, and the required response shape for each mode are in [references/output-format.md](references/output-format.md).

## Severity triage

Quick passes prioritize by tier: P0 credibility killers (cutoff disclaimers, chatbot artifacts, vague attributions, significance inflation, hashtag stuffing on social profiles) and P1 obvious AI smell (word-list violations, template phrases, formulaic openings, bold overuse) come first; P2 stylistic polish (em dash frequency, generic conclusions, rule of three, transition phrases) waits for time. The full three-tier list with every entry and its carve-outs is in [references/severity-tiers.md](references/severity-tiers.md); use P0+P1 for quick passes and all three tiers for a full audit.

## House style (optional): `--style <config-or-guide>`

`--style` copyedits to a house style on top of the de-AI pass, which always runs. A config file (`./house.json` or a bare name matching `examples/<name>.json`) is preferred and mechanically verified; a named guide such as `"APA"` with no config is applied from general knowledge as best-effort, with no compliance claim and never bundling the guide's text. Composition, resolution, and mechanics rules: [references/house-style.md](references/house-style.md).

## Tone calibration

The goal is writing that sounds like a person wrote it. Direct. Specific. State each claim at the source's level of confidence instead of announcing confidence.

Five principles for human-sounding rewrites:
1. **Keep purposeful rhythm** — vary sentence shape when repetition is accidental, while preserving deliberate repetition and rough edges.
2. **Use source detail** — sharpen vague wording with numbers, names, dates, or examples only when the source or user supplies them.
3. **Preserve the speaker** — retain established preferences, reactions, and first-person presence without inventing them.
4. **Keep the source's stance** — express an existing position clearly without creating one or changing its confidence.
5. **Earn your emphasis** — show why something matters with source-supported detail instead of adding an importance claim.

Removal is half the job. A rewrite that clears every flag but erases the source's cadence, stance, or idiosyncrasies has failed to preserve its voice. In essays, posts, and personal writing, bring forward the reactions, preferences, asides, and unresolved thoughts already present. For encyclopedic, technical, or legal text, neutral and plain may be the source's intended voice. Adapted from `blader/humanizer` ("Personality and soul").

If the original writing is already strong, say so and make only the necessary cuts. Don't over-edit for the sake of it.

The replacement table provides defaults, not mandates. If a flagged word is clearly the right choice in context, preserve it.


**Never inject these.** A rewrite must never add a stock "human" move the source does not already contain — no fabricated speaker perspective, manufactured stakes, forced contrarianism, performed candor, em-dash theatrics, staccato conversion, or invented specifics. Subtraction and sharpening are in scope; adding unsupported personality, stance, or facts is not. The full banned-moves checklist and why each one fails is in [references/never-inject.md](references/never-inject.md).
