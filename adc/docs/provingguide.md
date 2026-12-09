# Lean Proving Guide

The engines use Lean `4.36.0`.  Their Lake files declare local libraries and executables with core Lean imports.  The tactic examples here use that dependency set.  Adding a package requires approval.

## Sources And Build

| Source | Use |
| --- | --- |
| Each engine's `lean-toolchain` and `lakefile.toml` | Pinned version, libraries, executable targets, and dependencies. |
| [Lean 4.36.0 source](https://github.com/leanprover/lean4/tree/v4.36.0/src/Lean/Elab/Tactic) | Tactic implementation for the pinned toolchain. |
| [Lean Tactic Reference](https://lean-lang.org/doc/reference/latest/Tactic-Proofs/Tactic-Reference/) | Tactic syntax and behavior in the latest documented release. |
| [Theorem Proving in Lean 4](https://lean-lang.org/theorem_proving_in_lean4/) | Term proofs, tactics, induction, and simplification. |
| [ADC Proving Notes](proving.md) | Maintained proof target and deferred opportunity-id work. |
| [Repository Proof Status](../../docs/proof-notes.md) | Replay and outcome proof boundaries across systems. |

From a system directory, `make prove` runs `lake build Proofs` in `engine/`.  AAR and AARD import every proof module through that root.  ADC's `Proofs` library uses the module glob `Proofs.*`, so the build compiles every file under `engine/Proofs/`.  [Proof statistics](proofstats.md) and the [theorem catalog](theorems.md) inventory the same files.

For a single module, run `lake build Proofs.MODULE` from `engine/`.  On hosts with `leanrunner`, pass the Lake command through that runner with the toolchain path matching `lean-toolchain`.

## Proof Construction

State the property and its assumptions before choosing tactics.  Distinguish a theorem over arbitrary reachable states from a checked concrete example.  Engine-facing properties should name the implemented initialization, step, opportunity, decision, or replay function they constrain.

| Goal | Tactics used in the proof trees |
| --- | --- |
| Definitional equality | `rfl`, `change`, `unfold` |
| Implication and universal quantification | `intro`, `exact`, `apply` |
| Conjunctions, existentials, and records | `constructor`, `refine`, `rcases`, `obtain` |
| Branches and recursive structure | `cases`, `induction`, `split` |
| Equalities and normalization | `rw`, `simp`, `simpa`, `simp_all`, `dsimp` |
| Local rewriting | `conv` |
| Natural and integer linear arithmetic | `omega` |
| Combined local reasoning | `grind` |
| Concrete decidable propositions | `decide`, `native_decide` |

Unfold the relevant engine branch, expose its conditions, and isolate reusable facts in named lemmas.  Keep simplification local with an explicit definition or lemma list when the global simp set changes too much.  Generalize dependent hypotheses before induction when the induction hypothesis needs to cover more states.

`decide` evaluates through the kernel.  `native_decide` uses compiled evaluation and adds that mechanism to the proof's trusted base.  The existing engines use both.  A concrete computation proves its stated sample, while a reachability theorem quantifies over the executions in its hypotheses.

Lean 4.36 compares terms at narrower transparency than the 4.27 toolchain these proofs were first written for.  `simpa ... using h` matches the simplified `h` against the goal at reducible transparency, and `simpa ... using! h` matches at default transparency, as the [Lean 4.36 `simpa` source](https://github.com/leanprover/lean4/blob/v4.36.0/src/Lean/Elab/Tactic/Simpa.lean) documents.  Definitional-equality checks also keep the ambient transparency for implicit arguments, under the `backward.isDefEq.respectTransparency` option in the [Lean 4.36 definitional-equality source](https://github.com/leanprover/lean4/blob/v4.36.0/src/Lean/Meta/ExprDefEq.lean).  A `simp` goal whose two sides differ only in a `Decidable` instance that mentions a definition such as `stateWithCase` stays open.  Unfold that definition before `simp`.

## Example

This example uses core Lean and proves a property of all natural numbers:

```lean
import Lean

example (n : Nat) (h : n < 5) : n + 1 <= 5 := by
  omega
```

For a procedural theorem, replace the arithmetic premise with assumptions on the engine function and state.  The [proof-writing notes](proofs.md) describe the expected statement, proof plan, and development record.

## Maintenance

The proof build establishes which modules compile against the current engine.  A source-file count records inventory.  Imported modules and declarations determine build coverage.

After adding or renaming a theorem, update `theorems.tsv` and run `python3 ../common/tools/gentheorems.py` from the system directory.  That script renders the table from the TSV.  Run `../common/tools/proofstats.sh` to regenerate declaration and file counts.  Keep rationale, failed approaches, and deferred decisions in `devnotes.md`.
