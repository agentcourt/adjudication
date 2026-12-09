# Juries

ADC draws juror candidates from a JSONL pool of model request specifications and persona files.  The [Model Pool pipeline](../../model-pool/README.md) evaluates provider endpoints, clusters sampled responses, and writes pool records.  The shared pool is `common/data/personas/pool.jsonl`.  `adc case`, `adc scenario`, and `adc run` accept a replacement file through `--juror-personas`.

[ARCP Rule 47](ARCP.md#rule-47-selecting-jurors) governs questionnaires, lawyer questions, for-cause challenges, peremptory strikes, and empanelment.  Court policy sets the corresponding limits.  The [practice guide](practice.md) describes lawyer and juror work during selection.

`adc run` starts a fresh Pi process for each juror opportunity.  The process receives its selected persona, current prompt, and access to the role-visible record through MCP.  An exit or output-limit failure during an active opportunity reaches the case process through the Role API.  The engine applies replacement or dismissal rules, including an adjusted concurrence threshold when a deliberating juror fails.  The [manual](../manual.md#jury-configuration) describes jury size and verdict settings.

The pool files are dated selections of provider endpoints.  Endpoint availability and model behavior can change after selection.  The [sampling runbook](../../model-pool/docs/sampling-runbook.md) describes how to produce a new pool, and the [experiment journal](voir-dire-journal.md) records the scope and limits of earlier juror probes.
