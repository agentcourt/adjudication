# Proof Development

Proof work starts with a procedural property, its assumptions, and the implemented boundary it constrains.  [ARCP](ARCP.md), the engine, and the [proof status](../../docs/proof-notes.md) supply the current context.  State the claim in prose before formalizing it, including whether it covers arbitrary reachable states or one concrete example.

## Proof Plan

A theorem docstring records the statement's meaning, the required invariants, and the intended argument.  Identify supporting lemmas and the induction or case split.  Keep reusable facts in named lemmas.  Revise the prose when the proved statement changes.

Changes to the engine or rules require discussion before implementation.  A proof failure can expose an incorrect claim, a changed API, or an implementation defect.  Diagnose which condition applies before editing another layer.  Retaining a `sorry` requires approval.

## Development Record

Record rationale, obstacles, failed approaches, and deferred questions in `devnotes.md`.  Source comments explain the theorem and proof.  The journal records the work needed to reach them.

The [Lean Proving Guide](provingguide.md) describes the installed tools, tactics, build targets, and catalog maintenance.  [Proving Notes](proving.md) identifies the maintained ADC root and deferred opportunity-id work.
