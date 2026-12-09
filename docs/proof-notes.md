# Proof Work Status

This note describes the checked-in proof targets, runtime replay verification, and remaining proof work.

## Proof Coverage

AAR's proof root imports all 38 proof modules.  The [source inventory](../arb/docs/proofstats.md) contains 667 theorem and lemma declarations across 21,338 lines.  ADC's `Proofs` build compiles all 54 of its proof files through the module glob `Proofs.*`, and its [source inventory](../adc/docs/proofstats.md) counts the same files.  AARD imports all eight proof files.

The engine proof sources contain no `sorry`, `axiom`, or `unsafe` declarations.  Concrete examples in the adjudication engines use `native_decide`.  VMCP's proof tree uses kernel-checked proofs without `native_decide`.

| Area | Anchor theorem or file | Status |
| --- | --- | --- |
| Reachability | `Reachable`, `StepReachableFrom` | Executions are modeled as successful initialization followed by successful public steps. |
| Phase order and parity | `reachable_phaseShape`, `reachable_proceduralParity` | Merits filings preserve the required order and side-to-side parity. |
| Case frame | `initialized_run_preserves_caseFrame` | Proposition, policy, and council identity are fixed across a run. |
| Material limits and provenance | `reachable_materialLimitsRespected`, `reachable_recordProvenance`, `stepReachableFrom_materialsExtend` | Admitted materials respect caps, have allowed origins, and grow by suffix. |
| Outcome soundness | `reachable_closed_demonstrated_sound`, `reachable_closed_not_demonstrated_sound`, `reachable_closed_no_majority_sound` | Closed outcomes follow from current-round votes, the threshold, and executable closure conditions. |
| Liveness and realisability | `reachable_active_has_nextOpportunity`, `reachable_active_has_successful_step` | Reachable live states expose an opportunity and admit at least one successful public action. |
| Maximal paths | `initializedStepPathMaximal_terminal_accounted` | A maximal successful path from initialization ends closed with an enumerated resolution or failed with an accounted party-opportunity failure. |
| Opportunity agreement | `reachable_actor_step_matches_nextOpportunity` | Accepted actor-facing actions match the advertised role and allowed-tool list. |
| Replay certificates | `checkReplayCertificate_terminal_facts` | Accepted terminal replay certificates expose exact replay, reachability, bounded length, decision-summary replay, and closed or failed terminal facts. |
| Failure resilience | `step_fail_opportunity_same_round_resilience` | Same-round opportunity failure preserves stored council votes and does not create a substantive result once no substantive outcome remains viable. |
| Decision rule | `DecisionRuleFacts`, `DecisionRuleCharacterization` | The executable threshold rule has permutation invariance, neutrality, quota monotonicity, and a count-level characterization. |
| Due process | `reachable_closed_merits_complete`, certificate due-process facts | Closed cases and accepted closed certificates carry the ordered mandatory merits filings and filing-count facts. |

## Certificate Work

A replay certificate packages the initialization, accepted actions or transitions, and claimed final state.  Runtime verifiers replay those transitions and compare final-state hashes.  A passing check establishes consistency with the engine rules.  Attested execution or independent participant records establish the record's provenance.

All three adjudication procedures carry the certificate path: runtime certificates, an explicit verifier command, service artifact exposure, and Lean replay facts.  ARB is the reference implementation because its proof package is the deepest.  Services list and fetch certificate artifacts; they do not run replay verification during case creation, listing, polling, or artifact reads.

| System | Runtime boundary | Proof boundary |
| --- | --- | --- |
| ARB | Writes `certificate.json`; `aar verify-certificate` replays against `state.json`. | Accepted terminal certificates expose exact replay, reachability, bounded length, closed outcome soundness, decision-rule facts, due-process facts, decision-summary replay, or failed-opportunity facts. |
| ADC | Writes `state.json` and `certificate.json`; `adc verify-certificate` checks final-state hashes and replays accepted transitions. | Accepted certificates expose exact replay, replay-start reachability, closed-terminal accounting, verdict facts, juror-failure verdict facts, juror-failure hung-jury facts, judgment facts, a combined outcome package, and concrete replayed examples. |
| AARD | Writes `state.json` and `certificate.json`; `aard verify-certificate` replays initialization and accepted actions. | Accepted terminal certificates expose exact replay, reachability, terminal accounting, closed answer-pair replay, failed-case failure-record replay, and checked closed and failed examples. |

## Remaining Direction

ARB failure proofs cover ordered accepted actions, current-round-voter protection, failure recording, and continuation after failure.  Step-commutation work remains deferred until the runtime or API specifies order independence.

| Area | Direction | Reason |
| --- | --- | --- |
| ARB council failure and removal | Defer a step-commutation theorem. | `ClosedCertificateFacts.closed_resolution_agrees_with_matched_case` covers the matched-state decision-rule claim.  Existing step theorems cover accepted failure recording, current-round-voter protection, vote preservation, seated-set shrinkage, and terminal outcome soundness.  A commutation theorem should wait until the runtime or API intentionally promises order independence. |

AARD covers the certificate report boundary for both terminal shapes.  ADC covers both the verdict and the hung-jury outcome that derive from a deliberating-juror timeout.  ARB closed certificates carry the decision-rule package and expose a matched-case closed-resolution theorem: when another case has the same current-round vote multiset, seated count, and deliberation round, the executable closed-resolution summary agrees for the same required-vote and max-round values.

The matched-case theorem supports a narrow operational statement about removals: after the removal effects have been matched at the decision-rule inputs, ordering artifacts do not change the closed-resolution summary.  A step-level theorem for action order would require a different claim and tighter hypotheses.  If ARB later promises order independence, the theorem should specify the accepted action pair, distinct member ids, no current-round vote for the removed member, the same final seated set, and the same final current-round vote multiset.

## Current Limits

The checked proof targets establish properties of the executable procedure and stored records.  Advocacy quality, council reasoning, and the truth of the proposition require evidence assessment beyond those theorems.  Review of advocacy and evidence quality depends on the run record.
