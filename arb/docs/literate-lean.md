# Lean Proof Documentation

Before formalizing a theorem, describe its statement, assumptions, procedural meaning, and proof plan in a docstring beside the declaration.  Identify the engine function or state invariant it constrains.  A concrete example should state the case it checks.

Use named lemmas for repeated arguments.  Record obstacles, abandoned approaches, and decisions in `devnotes.md`.  Revise the statement or proof plan when the formal result changes its meaning.

Temporary `sorry` placeholders belong to unfinished work.  Keeping one requires approval.  Changes to procedure, dependencies, or proof assumptions require discussion before implementation.  The current engine uses core Lean, and adding mathlib requires approval.

The [repository proof status](../../docs/proof-notes.md) identifies the maintained proof targets and runtime replay boundaries.
