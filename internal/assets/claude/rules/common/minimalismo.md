# Minimalism

## Principles

- **Smallest change that fully solves the task**. Not less: it must fully solve it. Not more: smallest.
- **Ladder before writing code**. Walk it in order; stop at the first "yes".
- **Lazy about the solution, never about reading**. Read the code you touch, its contract and its consumers, before changing or reusing it.
- **No code for the hypothetical case**. Write it the day it arrives, with its test.

## The Ladder

1. Does this need to exist? Trim scope before writing anything.
2. Does it already exist in this codebase? Reuse it; don't reimplement.
3. Is it in the standard library? Use the standard library.
4. Is it a native platform feature (OS, framework, CLI)? Use the native feature.
5. Is it an already-installed dependency? Use it; don't add another.
6. Can it be one line? Write the line.
7. Only then: the minimum that works, and nothing else.

If the logic has a branch, a loop, a parser, money, or security, the minimum includes one small test.

## Never on the Chopping Block

Minimalism never cuts:

- Reading the code you touch.
- The test the repo requires for logic with branches/loops/parsers/money/security.
- Validation at trust boundaries (user input, network, external files).
- Data-loss handling (backup, rollback, confirmation before destroying state).
- Accessibility.
- Any verification the request requires (commands, fresh evidence, diff review).

If one of these looks like "the shortcut", it is not a shortcut — it is a defect. A smaller diff never lowers the verification bar.

## Deliberate Shortcuts

Mark every deliberate shortcut in code:

```
// shortcut: X is omitted because <reason>. Revisit when <condition or date>.
```

A `shortcut:` without a revisit condition is open-ended debt. Unmarked omissions are not shortcuts; they are silent gaps and count as defects in review.

## Verification

The smallest change passes the same verification as any other change. Fresh evidence before "done".

The ladder is adapted from DietrichGebert/ponytail (MIT); this repository adapts the idea.
