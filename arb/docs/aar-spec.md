# AAR Process And HTTP Specification

## Scope

This specification defines the external behavior used to test AAR.  Tests start AAR processes, observe their exit status and standard streams, and call HTTP endpoints.  Tests do not call Lean directly, import Go packages, inspect in-memory state, or rely on agent behavior.  This specification covers `aar case`, the Lawyer API, and the Council API.

## Process Model

`aar case` runs one case from start to terminal state.  It accepts command-line flags that identify the complaint, case id, run id, output directory, private case API address, and council backend.  During startup it starts one private case API listener that serves health, lawyer, and council role paths.

When the private case API starts, `aar case` writes a diagnostic line with this exact prefix: `caseapi listening on `.  The suffix is the private base URL, without a role path.  Direct process tests may use that line to call the child role APIs.

`aar case` writes a JSON summary line to standard output when the case reaches a terminal state.  A normal arbitration result uses `status: "ok"`.  A procedural case failure, such as a lawyer missed deadline or exhausted attempt budget, uses `status: "failed"` and still exits `0`.

A nonzero `aar case` exit status reports process or runtime failure.  Examples include invalid command-line input, unreadable complaint files, failure to start a required HTTP listener, engine execution failure, storage failure, or invalid internal state.  Participant failure should not produce a nonzero process exit.

## Common HTTP Rules

All role API responses are JSON unless the endpoint serves an artifact file.  JSON responses use an `ok` field.  HTTP status describes request handling, while `ok` describes the AAR operation in the body.

All error responses include an `error` object.  That object has a machine-readable `code` and a human-readable `message`.  Request-level errors use ordinary HTTP status codes such as `400`, `401`, `404`, `405`, `410`, `413`, or `502`.

Procedural tool rejection usually returns HTTP `200` with `ok: false`.  The server understood the request and rejected the attempted role action.  These errors include stale opportunity ids, wrong active role, missing opportunity id, invalid tool arguments, exhausted attempts, and turn timeout.

## Lawyer HTTP API

The Lawyer API is available at `/lawyerapi/v1` on the private `aar case` listener.  The lawyer roles are `plaintiff` and `defendant`.  The `observer` role is read-only.

`GET /lawyerapi/v1/get?case_id={case_id}&role_id={role_id}` returns role status, prompt, tools, limits, and turn state.  `GET /lawyerapi/v1/wait?case_id={case_id}&role_id={role_id}` waits for a state change or timeout and returns the same response shape plus a `wait` object.  `GET /lawyerapi/v1/status?case_id={case_id}&role_id={role_id}` returns compact case status.  `GET /lawyerapi/v1/result?case_id={case_id}&role_id={role_id}` returns the final result or pending status.

`POST /lawyerapi/v1/do` executes one tool call.  The JSON body must include `case_id`, `role_id`, `tool`, and `arguments`.  Mutating lawyer calls must also include the active `opportunity_id`; the value must match `turn.opportunity_id` from the current ready response.

A ready lawyer turn returns `status: "ready"`, a non-empty `prompt`, a non-null `turn`, `limits`, and the tools available to that role.  A waiting lawyer returns `status: "waiting"` and no mutating tools.  A terminal successful case returns `status: "done"`, and a terminal failed case returns `status: "failed"`.

The active `turn` object contains the current role, phase, opportunity id, turn number, deadline, live remaining milliseconds, maximum attempts, remaining attempts, and completion flag.  Every ready-turn response must include the current attempt count and deadline state.  Tests should treat `turn.opportunity_id` as the only valid id for mutating calls.

Invalid mutating lawyer calls that count against the attempt budget reduce `attempts_remaining`.  Before exhaustion, the response has HTTP `200`, `ok: false`, an error object, and updated turn state.  When attempts reach zero, AAR records a procedural opportunity failure and the case becomes `status: "failed"`.

If a lawyer turn deadline expires, AAR records a procedural opportunity failure.  The case becomes `status: "failed"`, and `aar case` exits `0` after writing a stdout summary with `status: "failed"`.  Direct `aar case` clients should read terminal failure from stdout and `run.json` after process exit.

The observer can call read-only tools through `POST /do`, including `case_status`.  The observer must not mutate case state.

## Council HTTP API

The Council API is available only when a case starts with `council_backend: "councilapi"` or `--council-backend councilapi`.  The API is available at `/councilapi/v1` on the private `aar case` listener.  Calls require `case_id` and `member_id`.

`GET /councilapi/v1/get?case_id={case_id}&member_id={member_id}` returns council-member status, prompt, tools, limits, and turn state.  `GET /councilapi/v1/wait?case_id={case_id}&member_id={member_id}` waits for a state change or timeout and returns the same response shape plus a `wait` object.  `POST /councilapi/v1/do` executes one council-member tool call.  `POST /councilapi/v1/fail` records that the assigned council agent process exited before completing the active council opportunity.

`POST /councilapi/v1/do` must include `case_id`, `member_id`, `opportunity_id`, `tool`, and `arguments`.  The `opportunity_id` must match the active council opportunity for that member.  The server supplies the trusted member id to vote submission; a caller-provided member id inside `arguments` has no authority.

A ready council turn returns `status: "ready"`, a non-empty `prompt`, a non-null `turn`, `limits`, and tools.  A waiting member returns `status: "waiting"` and no tools.  A member who failed an opportunity returns `status: "failed"`, no tools, and a structured failure object.

The active council `turn` object contains `role_id: "council"`, member id, phase, opportunity id, turn number, deliberation round, deadline, live remaining milliseconds, maximum attempts, remaining attempts, and completion flag.  Tests should use the returned `turn.opportunity_id` for mutating calls.  Tests should not infer the active member from roster order alone.

Invalid mutating council calls that count against the attempt budget reduce `attempts_remaining`.  Before exhaustion, the response has HTTP `200`, `ok: false`, an error object, and updated turn state.  When attempts reach zero, AAR records a procedural opportunity failure for that member.

Council-member failure does not by itself fail the case.  AAR marks that member `status: "failed"` with failure reason, opportunity id, and message.  The case continues if the council rules allow another member or round to proceed; if the rules produce a terminal result, the final result reflects those rules.

If a council member misses a deadline, AAR records the same kind of member failure.  The failed member's API reports `status: "failed"` and no tools.  Other members can still wait and act if the case remains active.

If the process supervising a council agent sees that the agent exited while AAR still reports the same member and opportunity as ready, it should call `POST /councilapi/v1/fail` with `case_id`, `member_id`, `opportunity_id`, and a factual `message`.  The request may include `reason: "agent_exited"`; that value is also the default when `reason` is omitted.  If the supervisor terminates a council agent because stdout plus stderr exceeded the configured byte limit, it should call the same endpoint with `reason: "agent_output_limit_exceeded"` and details containing `output_bytes` and `output_limit_bytes`.  AAR records the member failure, marks the member failed, and advances the case under the council rules.  If the opportunity already completed before the process exit was observed, the supervisor should not report a member failure.

## Terminal Results

A successful terminal case result has `status: "done"` in role result responses and `status: "ok"` in the `aar case` stdout summary.  The stdout summary includes the resolution, vote counts, run id, and output directory.  The output directory contains `run.json` with the final phase, case status, council votes, vote tally, final reason, final state, and generated artifacts.

A procedural lawyer failure has `status: "failed"` in role responses and the `aar case` stdout summary.  The summary includes an `error` string and a structured `failure` object.  The final state contains `case.status: "failed"`.

A council-member failure appears inside case state and events.  If the case later closes with a normal arbitration result, role result responses and the `aar case` stdout summary report the final arbitration result, while final state and events preserve the failed member.  If existing council rules produce a terminal non-merits result, the final result reports that rule-governed outcome rather than a process error.

## Failure Object

The structured failure object for participant failure has type `opportunity_failed`.  It identifies the role, phase, opportunity id, reason, and message.  Council-member failure also identifies the member id and may include model or invalid-reason details.

Lawyer failure reasons include `deadline_expired` and `attempts_exhausted`.  Council-member failure reasons include `deadline_expired`, `attempts_exhausted`, `request_failed`, `agent_exited`, and `agent_output_limit_exceeded`.  The `message` field should name the role or member, opportunity, and reason in plain text.

The same failure fact should appear in every applicable external report.  For a direct lawyer failure, `aar case` stdout and `run.json` should agree.  For a council-member failure, the failed member API, observer status, final state, and event log should agree.

## Test Obligations

Tests for this specification should start real `aar` processes and communicate over HTTP.  A direct `aar case` test should read standard error until it finds the private case API base URL line, then append the role API path for role calls.

Tests should use short deadlines and small attempt budgets.  Attempt-exhaustion tests should prefer invalid tool calls over sleeps because they produce faster and more deterministic failures.  Deadline tests should use bounded waits and assert the terminal status after the deadline has actually expired.

Tests should assert exact external facts.  For a direct lawyer failure, assert process exit `0`, stdout summary `status: "failed"`, `run.json`, events, and a matching structured failure object.  For a council-member failure, assert failed member status, continued or rule-governed case progression, event presence, and absence of process failure.

Tests should reserve nonzero process exit assertions for runtime faults.  A participant missing a deadline, submitting malformed calls, exhausting attempts, or failing a council vote request is part of case state.  Those facts belong in HTTP responses, stdout summaries, events, and artifacts.
