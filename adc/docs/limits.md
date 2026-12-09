# Local Rules Limits Guide

ADC stores procedural limits in the scenario's `policy` object.  The Lean `CourtPolicy` type supplies defaults, and judge actions can record case-specific overrides for supported keys.  Runtime deadlines, response-size limits, and invalid-attempt budgets are separate settings recorded in `runtime.json`.

## Implemented Procedural Limits

These defaults come from `CourtPolicy` in [the engine](../engine/Main.lean).  A scenario or command can supply other values.  `policyLimitValue` maps each override key to its policy field, and `enforceMeasuredLimit` rejects a measured value above the effective limit.

| Override key | Policy field | Default |
| --- | --- | ---: |
| `text.opening_chars_per_side` | `max_opening_chars` | 6,000 |
| `text.trial_theory_chars_per_side` | `max_trial_theory_chars` | 4,000 |
| `text.closing_chars_per_side` | `max_closing_chars` | 8,000 |
| `trial.exhibits_offered_per_side` | `max_exhibits_per_side` | 20 |
| `motions.dispositive_motions_per_side_pretrial` | `max_dispositive_motions_per_side_pretrial` | 2 |
| `discovery.interrogatories_per_set` | `max_interrogatories_per_set` | 5 |
| `discovery.interrogatory_sets_per_side` | `max_interrogatory_sets_per_side` | 2 |
| `discovery.rfp_requests_per_set` | `max_rfp_requests_per_set` | 40 |
| `discovery.rfp_sets_per_side` | `max_rfp_sets_per_side` | 2 |
| `discovery.rfa_requests_per_set` | `max_rfa_requests_per_set` | 40 |
| `discovery.rfa_sets_per_side` | `max_rfa_sets_per_side` | 2 |
| `discovery.response_deadline_days` | `max_discovery_response_deadline_days` | 30 |
| `text.rule12_summary_chars` | `max_rule12_summary_chars` | 5,000 |
| `text.rule56_summary_chars` | `max_rule56_summary_chars` | 10,000 |
| `text.rule56_reply_chars` | `max_rule56_reply_chars` | 4,000 |
| `reports.per_side_count` | `max_technical_reports_per_side` | 3 |
| `reports.summary_chars_per_report` | `max_technical_report_summary_chars` | 5,000 |

Opening, trial-theory, closing, motion, reply, and report-summary checks measure Lean string length.  Exhibit and report counts accumulate by side.  Discovery checks constrain set counts and request counts.  Response deadline checks compare recorded service and response dates when those dates are present.  These dates belong to the simulated proceeding.

Jury size, concurrence, voir dire questions, challenges, deliberation rounds, and support-tool calls have additional policy fields.  The [manual](../manual.md#jury-configuration) documents jury configuration, and `CourtPolicy` lists the complete schema.

## Overrides

The judge records an override with `enter_local_rule_override`.  Required payload fields are `limit_key`, `new_value`, `ordered_by`, and `reason`.  Optional fields are `override_id`, `scope_party`, `scope_phase`, and `expires_at`.  The engine supplies an id when needed, uses the case's `filed_on` as `ordered_at`, stores the record in `local_rule_overrides`, and adds a docket entry.

```json
{
  "limit_key": "trial.exhibits_offered_per_side",
  "new_value": 25,
  "ordered_by": "judge",
  "reason": "Additional exhibits permitted for the disputed transaction.",
  "scope_party": "plaintiff",
  "scope_phase": "plaintiff_case"
}
```

An override applies when it is active, its optional party and phase match, and its optional expiry is at least the date used by the check.  A matching party or phase adds one specificity point.  Higher specificity wins.  Equal specificity uses the later `ordered_at`, with a later list entry winning when dates are equal.  `effectiveLimitValue` falls back to the policy value when no override applies.

The enforcement lookup rejects an unknown key.  Override insertion stores the supplied key without validating it against `policyLimitValue`, so an unknown-key record has no effect on the supported checks.

## Rejections And Usage

A limit rejection carries `LOCAL_RULE_LIMIT_EXCEEDED` with `limit_key`, `actor`, `phase`, `attempted`, `allowed`, and `detail`.  The JSON boundary parses those fields into the error response.  `limit_usage` records counters for supported cumulative checks.

The governing actions and payloads come from the active opportunity.  An agent uses the returned error and remaining attempt budget to correct a rejected submission.

## Runtime Limits

The direct runner defaults to a 180-second model timeout, a 480-second external-opportunity timeout, a 128 KiB response limit, three invalid attempts, and a 4,096-token juror output cap.  `adc run` instead defaults lawyer and juror opportunities to 900 seconds each and imposes a 128 MiB process-output cap per Pi juror.  Command and service overrides are described in the [manual](../manual.md).

## Proposed Extensions

Rule 12 and Rule 56 opposition/reply windows, extension-request limits, per-file and total-production byte budgets, and duplicate-filing or duplicate-exhibit accounting remain proposed controls.  A nested policy schema with `hard` and `default` limit kinds also remains a proposal.  Implementing those controls requires agreement on units, date anchors, scope, override authority, and rejection behavior.
