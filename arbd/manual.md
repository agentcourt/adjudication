# Agent Arbitration Degree Manual

## Overview

Agent Arbitration Degree, or AARD, runs an arbitration about one question and returns degree answers.  A complaint states the question, two lawyers build and argue the record, and a council answers with integers from 0 through 100 under the configured judgment standard.  The runtime keeps the case record, enforces turn order and limits, stores admitted evidence, records private lawyer work notes outside the record, and writes a final packet for later review.

AARD supports several operating modes.  `aard case` runs one case and exposes HTTP APIs for lawyers, observers, and optional council members.  `aard run` starts a complete local arbitration with Pi or OpenClaw lawyer containers, a local MCP server, and Pi council agents.  `aard mcp` exposes the case and role APIs through MCP for lawyers, observers, and council members that use MCP instead of direct HTTP.

All commands in this document assume the working directory is `arbd/` unless a command says otherwise.

## Operating Model

A case process owns the arbitration.  It owns the current phase, turn order, deadlines, attempt budgets, evidence registry, work-note log, council roster, and final output packet.  Lawyers, observers, and council members are clients of that process.  They read the case and act through HTTP or MCP tools, and they do not need filesystem mounts or private access to the case output directory.

`aard run` is the complete one-case command.  It embeds the case process in the same Go process, starts an MCP server for the case, starts local Pi or OpenClaw lawyer containers according to `--auto-lawyers`, `--plaintiff-lawyer-agent`, and `--defendant-lawyer-agent`, and starts Pi council agents when deliberation begins.  Its MCP server belongs to that run and exits when the run ends.

## Choosing A Command

| Goal | Command |
| --- | --- |
| Run one complete local case with local lawyers and Pi council agents. | `aard run ex1` or `aard run --complaint FILE`. |
| Run one complete case where one lawyer is an independently running OpenClaw. | `aard run --auto-lawyers defendant` for a remote plaintiff, or `aard run --auto-lawyers plaintiff` for a remote defendant. |
| Drive lawyers or council members by direct HTTP instead of local agents. | `aard case`. |
| Give an MCP client access to an existing case role API. | `aard mcp --caseapi-base URL`. |
| Normalize or check a complaint file. | `aard complain` and `aard validate`. |
| Build a deterministic case packet for attested complaint input. | `aard case-packet --complaint FILE --packet case.tar.gz --manifest case-packet.json`. |
| Replay-check a completed packet against its final state. | `aard verify-certificate --dir DIR`. |

## Core Concepts

An AARD case begins with a complaint.  The complaint contains one question, usually written under a `# Question` heading.  The plaintiff lawyer argues for a higher score when the record supports it, and the defendant lawyer tests that evidence, identifies gaps, develops contrary evidence when available, and argues for a lower score or a narrower supported range.

The record contains lawyer filings, admitted evidence, technical reports, and council answers.  Initial case files enter the record when the case starts.  Lawyers may also submit evidence during arguments, rebuttals, and surrebuttals.  Openings and closings may read evidence but may not submit new evidence.

The case proceeds through lawyer phases and then deliberation.  The lawyer phases are openings, arguments, rebuttals, surrebuttals, and closings.  The final council phase asks each council member to submit one integer answer from 0 through 100 and a concise rationale grounded in the admitted record.

The runtime distinguishes record evidence from work notes.  Evidence is part of the case record and may be cited by `evidence_id`.  Work notes are private operator-facing notes sent by lawyers through `send_work_notes`; they are stored in `work-notes.ndjson` and are not evidence, filings, or case events.

## Operator Guidance

Use AARD when the proceeding should answer one question with one or more scores from 0 through 100.  Keep the question narrow enough that lawyers can identify evidence, attack missing provenance, and argue an answer range within the configured filing limits.  Use AAR instead when the desired output is a binary demonstrated or not-demonstrated decision under an evidence standard.

Treat the output directory as the case record for one run.  Preserve `run.json`, `state.json`, `certificate.json`, `transcript.md`, `digest.md`, `events.ndjson`, `work-notes.ndjson`, `evidence-manifest.json`, and `evidence-store/` together.  Use `events.ndjson` to reconstruct process sequence, `transcript.md` to read the record, `digest.md` to check the answer set, `certificate.json` to replay-check accepted state transitions, and `work-notes.ndjson` to review lawyer planning that stayed outside the evidentiary record.

## Repository Layout

| Path | Meaning |
| --- | --- |
| `runtime/cmd/aard/` | Go command-line package for `aard`. |
| `runtime/proceeding/` | Case runner, Lawyer API, Council API, evidence storage, rendering, and policy logic. |
| `runtime/mcp/` | MCP server that forwards tool calls to the Lawyer and Council APIs. |
| `runtime/localrun/` | `aard run`: local orchestration for lawyers, MCP, and Pi council agents. |
| `engine/` | Lean degree-arbitration engine used by the Go runtime. |
| `prompts/` | Lawyer and council prompt files used by the case runner. |
| `agent-instructions/` | Templates given to lawyers and Pi council agents by `aard run`. |
| `examples/` | Example cases.  Each example has a `complaint.md` and may have supporting case files. |
| `pool.jsonl` | Local council pool used by `aard run` when present. |
| `personas/` | Persona files referenced by the council pool. |

## Build And Environment

Build from `arbd/`.  `make build` builds the Lean engine and the Go CLI into `.bin/`.  A direct Go build is useful when only the Go command changed, but a complete local run also needs the engine binary.

```bash
make build
```

The direct Go build is:

```bash
mkdir -p .bin
go build -o .bin/aard ./runtime/cmd/aard
```

The full Go test command is:

```bash
go test -count=1 ./runtime/...
```

The Lean proof build is:

```bash
cd engine
lake build Proofs
```

`aard run` uses Docker for OpenClaw lawyer containers and Podman for Pi lawyers and Pi council agents.  Lawyers default to Pi, and `--plaintiff-lawyer-agent` and `--defendant-lawyer-agent` select `openclaw` or `pi` for each side.  Both agents use `--lawyer-model`, default `gpt-6.2-sol`, and `--lawyer-thinking`, default `medium`.  The default OpenClaw image is `agentcourt-openclaw`, built from the [OpenClaw image](../common/openclaw-container/README.md) directory.  The default Pi image is `agentcourt-pi-sandbox`, unless `PI_CONTAINER_IMAGE` is set and `--pi-image` is omitted.  The default Pi MCP adapter path is `/opt/pi-extensions/pi-mcp-adapter/node_modules/pi-mcp-adapter`, which the shared Pi image builds from pinned `pi-mcp-adapter@7.0.1`. The runtime sets the adapter's `outputGuard.maxBytes` to 128 KiB, about 60,000 tokens at the 2.1 bytes per token measured for council MCP results, so one result fits in the 128,000-token context that Pi assumes for a model.  The adapter cuts a larger MCP result short and saves the full text to a file in the agent's home, and the lawyer and council instructions tell the agent to read that file.

A Pi lawyer runs Pi in JSON print mode, which ends the session and exits with status 0 when the model writes a reply without a tool call.  When a Pi lawyer exits with status 0 before deliberation or the end of the case, `aard run` reads the stop reason of the last assistant message in the lawyer's output.  If the model stopped normally, `aard run` starts Pi again with `--continue`, which resumes the session saved in the lawyer's home directory, and sends a fixed message that tells the lawyer to call `wait_for_opportunity`.  It continues a lawyer at most 3 times per case and writes each continuation's output to `logs/pi-lawyer-ROLE-continue-N.stdout`.  A stop for an error, an abort, or the output limit, a nonzero exit, or a fourth early exit fails the case.

Pi council agents require `OPENROUTER_API_KEY`.  `aard run` validates that the variable exists before starting.  Council model, provider, quantization, request settings, and persona come from the selected council pool.  AARD requires JSONL request-spec records; legacy model-string pool records are rejected.

Lawyers can use a Codex auth file or `OPENAI_API_KEY`.  The usual local path is Codex auth: `--lawyer-auth codex --codex-auth PATH`.  With `--lawyer-auth auto`, the default, AARD first looks for a Codex auth file with a ChatGPT access token and then falls back to `OPENAI_API_KEY`.  The default Codex auth path is `$CODEX_HOME/auth.json` when `CODEX_HOME` is set, otherwise `$HOME/.codex/auth.json`.  A local Pi lawyer with Codex auth needs an access token that stays valid for at least 24 hours, because Pi receives no refresh token.  `codex login` issues a new token.

`--lawyer-search` selects the web search tools of both lawyers.  `openai`, the default, gives a Pi lawyer OpenAI's hosted `web_search` tool through an extension from the Pi image that adds the tool to each model request.  An OpenClaw lawyer has no search tool in `openai` mode: the runner starts each turn with `openclaw agent --local`, which OpenClaw runs without Codex's native tools, hosted search included, and the lawyer can fetch pages, including search engine result pages, with `web_fetch`.  `brave` turns hosted search off and gives both agents Brave's MCP server with `brave_web_search` and `brave_news_search`.  `both` gives each agent both kinds of search.  `brave` and `both` require `BRAVE_API_KEY`, which the lawyer containers receive and the models can read.  Neither image contains a browser.

An environment file used by examples should export `OPENROUTER_API_KEY`.  It may also export `OPENAI_API_KEY` if lawyers will use API-key mode.  Codex auth mode reads `auth.json` from the path supplied by `--codex-auth`.

```bash
export OPENROUTER_API_KEY=REPLACE_WITH_KEY
```

The council pool is a JSONL file with request-spec records.  A local `pool.jsonl` in `arbd/` takes precedence when `--council-pool` is omitted.  If `--council-pool` is set, use an absolute path unless the intended pool lives under the shared common root.  Persona paths in pool records are resolved from the pool base directory.

## Complaint Files

A complaint is markdown.  If it contains a heading named `Question`, AARD uses that section as the question.  If no such heading exists, AARD treats the whole trimmed file as the question.

```markdown
# Question

How strongly does the case record support the claim that the defendant sent the signed confession?
```

Use `aard validate` before running a case if the complaint was written or transformed by another tool:

```bash
.bin/aard validate --complaint examples/ex1/complaint.md
```

On success, `aard validate` prints `ok`.  Use `aard complain` to normalize a situation file into canonical complaint form.  The command parses the input the same way as a complaint and writes a `# Question` complaint file.

```bash
.bin/aard complain \
  --situation work/my-case/situation.md \
  --out work/my-case/complaint.md
```

## Initial Evidence

When `aard case` or `aard run` starts without `--file`, the case runner scans the complaint directory for initial case files.  It skips the complaint file, a situation file, `README.md`, editor backup files ending in `~`, signing evidence, and directories.  Text-like files such as `.txt`, `.md`, `.pem`, and `.b64` are loaded as readable text evidence; other file types are stored as byte-bearing evidence.

Use `--file` to provide explicit initial evidence.  The flag may be repeated.  Supplying any `--file` value replaces automatic complaint-directory scanning, so list every initial evidence file that belongs in the starting packet.

```bash
.bin/aard case \
  --complaint work/my-case/complaint.md \
  --file work/my-case/source-a.pdf \
  --file 'work/my-case/captures/*.png' \
  --out-dir out/my-case
```

`aard case-packet` packages the same complaint and initial evidence selection into the attested-run input format.  It writes a deterministic `case.tar.gz` and a `case-packet.json` manifest, using the proceeding package's automatic scan and explicit-file validation.  The attested local driver calls this command before uploading packet objects to S3, so local and attested complaint input share one case-file implementation.

## Commands

| Command | Purpose |
| --- | --- |
| `aard complain` | Write a canonical complaint from a situation markdown file. |
| `aard validate` | Validate that a complaint parses. |
| `aard case-packet` | Build `case.tar.gz` and `case-packet.json` for attested complaint input. |
| `aard case` | Run one case and expose the private Lawyer and optional Council APIs. |
| `aard mcp` | Run an MCP server that forwards tools to a Case API base. |
| `aard run` | Run one complete local arbitration with local lawyers and Pi council agents. |
| `aard verify-certificate` | Replay-check `certificate.json` against `state.json` using the Lean engine. |

Use command help to see current flags:

```bash
.bin/aard help run
```

## `aard verify-certificate`

`aard verify-certificate` checks a completed packet's replay certificate.  The command reads `certificate.json`, replays the initialization request and accepted public actions through the configured Lean engine, and compares the replayed final state to the certificate's claimed final-state hash.  It also reads `state.json` from the same packet and requires that file to match the certificate hash.

A passing verification establishes that the recorded engine transitions produce the claimed final state.  The hashes check consistency among packet files.  Establishing who produced the record requires attested execution or independent participant records.

The certificate contains the engine-visible transition record.  `initialize_request` contains the exact initial state, degree question, and council roster sent to `initialize_case`.  `actions` contains the public actions the engine accepted, in order, with `action_type`, `actor_role`, and `payload`.  `claimed_final_state_sha256` is the SHA-256 hash of the compact JSON encoding of `claimed_final_state`.

Basic command:

```bash
.bin/aard verify-certificate --dir out/ex1-direct
```

Important flags:

| Flag | Meaning |
| --- | --- |
| `--dir` | Output packet directory containing `certificate.json` and `state.json`. |
| `--certificate` | Certificate path override. |
| `--state` | Final state path override. |
| `--engine` | Lean engine binary. |

Successful verification prints a JSON object with `status: "ok"`, the case id, the run id when present, the accepted action count, and the final-state hash.  A certificate hash mismatch, packet-state mismatch, rejected replay action, or replayed final-state mismatch exits with an error.  The command checks the engine-visible state transition sequence recorded in the certificate; it does not inspect lawyer work notes, logs, or evidence bytes.

## `aard case`

`aard case` runs one case and waits for lawyers and, when configured, council members to act through HTTP APIs.  It writes the private case API base URL to stderr in the form `caseapi listening on http://127.0.0.1:PORT`.  It writes one JSON summary to stdout after the case ends.  That summary reports success, answers, run id, output directory, or a failure message.

Basic command:

```bash
.bin/aard case \
  --complaint examples/ex1/complaint.md \
  --out-dir out/ex1-direct
```

Important flags:

| Flag | Meaning |
| --- | --- |
| `--complaint` | Complaint markdown file.  Required. |
| `--out-dir` | Output directory for the run packet.  Required. |
| `--file` | Initial evidence file or glob.  May repeat. |
| `--policy` | Policy JSON file.  Defaults to `./etc/policy.json` when present. |
| `--council-size` | Override `policy.council_size`. |
| `--judgment-standard` | Override `policy.judgment_standard`. |
| `--attorney-instructions` | Standing attorney instructions file. |
| `--prompt-dir` | Prompt directory override. |
| `--attorney-common-prompt` | Attorney common prompt file override. |
| `--attorney-arguments-prompt` | Attorney arguments prompt file override. |
| `--attorney-rebuttals-prompt` | Attorney rebuttals prompt file override. |
| `--common-root` | Shared `common/` tree for council pool and personas. |
| `--council-pool` | Council JSONL request-spec pool. |
| `--caseapi-addr` | Private Case API listen address.  Default: `127.0.0.1:0`. |
| `--council-backend` | `direct` or `councilapi`. |
| `--timeout-seconds` | Council LLM timeout override for direct council. |
| `--lawyer-timeout-seconds` | Lawyer turn timeout override. |
| `--max-response-bytes` | Parsed response byte limit override. |
| `--invalid-attempt-limit` | Invalid tool-call attempt limit override. |
| `--engine` | Lean engine binary. |
| `--run-id` | Run id override. |
| `--case-id` | Case id override.  Default: `arbd-1` for direct `aard case`. |

The default council backend is `direct`.  In direct mode, the case runner samples council members and calls their configured model endpoints.  In `councilapi` mode, the case runner exposes `/councilapi/v1` and waits for external council agents to connect, read the record, and submit answers.

The private Case API has a health endpoint at `/health`.  It returns HTTP `204` after the case process has bound the listener.  `aard run` uses that endpoint while waiting for case startup.

## Lawyer API

The Lawyer API is available at `/lawyerapi/v1` on a private `aard case` listener.  Lawyer roles are `plaintiff` and `defendant`; the `observer` role is read-only.  Every request includes `case_id`, and lawyer requests include `role_id`.

Use `GET /lawyerapi/v1/get` to read the current status.  If a turn is ready, the response includes a prompt, a `turn` object, available tool specs, limits, remaining time, attempts left, and an `opportunity_id`.  Use `GET /lawyerapi/v1/wait` to wait up to the requested timeout for a ready turn or state change.  Use `GET /lawyerapi/v1/status` for role status and `GET /lawyerapi/v1/result` for final result information.

Tool calls use `POST /lawyerapi/v1/do`.  Lawyer tool calls must include the current `opportunity_id` unless the tool is `case_status`.  A successful final filing consumes the opportunity and advances the case.  Tool-specific validation failures can count against the turn's invalid-attempt limit; identity errors, missing opportunity ids, and wrong-turn calls return errors without consuming a turn attempt.

Example read:

```bash
BASE=http://127.0.0.1:21345/lawyerapi/v1

curl -sS "$BASE/wait?case_id=arbd-1&role_id=plaintiff&timeout_ms=30000"
```

Example work notes:

```bash
curl -sS -X POST "$BASE/do" \
  -H 'content-type: application/json' \
  --data '{
    "case_id": "arbd-1",
    "role_id": "plaintiff",
    "opportunity_id": "arguments:plaintiff",
    "tool": "send_work_notes",
    "arguments": {
      "notes": "Plan: inspect the case files, identify decisive facts, submit any missing source material, then argue the supported score."
    }
  }'
```

Example final filing:

```bash
curl -sS -X POST "$BASE/do" \
  -H 'content-type: application/json' \
  --data '{
    "case_id": "arbd-1",
    "role_id": "plaintiff",
    "opportunity_id": "openings:plaintiff",
    "tool": "submit_decision",
    "arguments": {
      "kind": "tool",
      "tool_name": "record_opening_statement",
      "payload": {
        "text": "The score will turn on whether the signed confession can be tied to the defendant and how complete the surrounding provenance is.",
        "offered_evidence": [],
        "technical_reports": []
      }
    }
  }'
```

Lawyer tools include `case_status`, `get_case`, `send_work_notes`, `list_evidence`, `stat_evidence`, `read_evidence_range`, `submit_evidence`, `begin_evidence_upload`, `write_evidence_chunk`, `commit_evidence_upload`, and `submit_decision`.  Evidence submission and upload tools are available during arguments, rebuttals, and surrebuttals.  The legal filing actions passed through `submit_decision` are `record_opening_statement`, `submit_argument`, `submit_rebuttal`, `submit_surrebuttal`, `deliver_closing_statement`, and `pass_phase_opportunity` when that pass action is allowed.

Observer tools include `case_status`, `get_case`, `get_turn`, `list_events`, `list_evidence`, `stat_evidence`, and `read_evidence_range`.  These tools are read-only.  `get_turn` reports the current role, phase, deadline, and remaining attempts when a lawyer turn is active.

## Council API

The Council API is available when a case starts with `--council-backend councilapi`.  Calls go to `/councilapi/v1` and include `case_id` and `member_id`.  A council member uses `GET /councilapi/v1/wait` or `GET /councilapi/v1/get` to receive its deliberation opportunity, reads the record through evidence tools, and submits one answer through `POST /councilapi/v1/do`.

Council tools include `get_case`, `list_evidence`, `stat_evidence`, `read_evidence_range`, and `submit_council_answer`.  A council answer payload has integer `answer` and string `rationale`.  The answer must be a whole number from 0 through 100, and the rationale should explain the score from the admitted record.  After `submit_council_answer` succeeds, that council member is finished and should stop.

The `POST /councilapi/v1/fail` endpoint lets a supervising process report council-member failure for an active opportunity.  `aard run` uses this endpoint when a Pi council process exits before completing its opportunity or exceeds the configured output byte limit.  A council member failure dismisses that member and the case continues with the remaining seated members.

## MCP

`aard mcp` exposes AARD role APIs as MCP tools.  It needs one Case API base URL.  MCP sessions are bound by query parameters.  A lawyer session uses `/mcp?case_id=CASE_ID&role_id=plaintiff`, `/mcp?case_id=CASE_ID&role_id=defendant`, or `/mcp?case_id=CASE_ID&role_id=observer`.  A council session uses `/mcp?case_id=CASE_ID&member_id=C1`.

Start a standalone MCP server:

```bash
.bin/aard mcp \
  --caseapi-base http://127.0.0.1:21345 \
  --listen 127.0.0.1:19800
```

`aard mcp` prints `aard mcp listening on http://HOST:PORT/mcp` to stderr after binding the listener.  It also serves `/health`, which returns HTTP `204` when the MCP server is accepting requests.

Important flags:

| Flag | Meaning |
| --- | --- |
| `--caseapi-base` | Base URL for the Case API.  Required. |
| `--listen` | MCP listen address.  Default: `127.0.0.1:19800`. |
| `--bearer-token` | Optional bearer token required for MCP requests. |
| `--api-bearer-token` | Optional bearer token sent from MCP to the Case API. |
| `--session-ttl` | Idle session lifetime.  `0` disables expiry. |
| `--session-cleanup-interval` | Interval for deleting expired sessions. |
| `--allow-origin` | Allowed browser Origin.  May repeat. |

An MCP client creates a session by sending the JSON-RPC `initialize` request to `/mcp` with the case and role query parameters.  The server returns an `Mcp-Session-Id` response header.  Subsequent MCP JSON-RPC requests for that session must include that header, and `DELETE /mcp` with the same header deletes the session.  A client that loses its session can initialize a new one with the same case and role query parameters.

The bearer token grants access to the MCP server.  A token holder can initialize any valid role or council assignment accepted by the backing case API, using the URL query parameters.  The generated lawyer file supplies an assignment, while the token grants server-wide access.

The MCP tool set is stable during a session.  Tools that are not allowed for the current opportunity return an AARD error rather than changing the MCP tool list.  All MCP sessions expose `wait_for_opportunity` and `get_current_opportunity`.  Lawyer and observer sessions also expose role tools; council sessions expose council tools.

| Session | MCP tools |
| --- | --- |
| Plaintiff or defendant lawyer | `wait_for_opportunity`, `get_current_opportunity`, `case_status`, `get_case`, `get_case_result`, `send_work_notes`, evidence readers, evidence submission and upload tools, and `submit_decision`. |
| Observer | `wait_for_opportunity`, `get_current_opportunity`, `case_status`, `get_case`, `get_case_result`, `get_turn`, `list_events`, and evidence readers. |
| Council member | `wait_for_opportunity`, `get_current_opportunity`, `get_case`, evidence readers, and `submit_council_answer`. |

The first MCP tool call should be `wait_for_opportunity`.  If it returns `state: waiting`, call it again with `after_version`; if it returns `state: ready`, complete that opportunity; if it returns `done`, `failed`, or `error`, stop.  A council member should stop after an accepted `submit_council_answer` call.  MCP adds the active `opportunity_id` to forwarded mutating calls, so the client usually needs to copy the opportunity id only when using the HTTP APIs directly.

## `aard run`

`aard run` runs one full arbitration.  It starts the case runner, starts the local MCP server, starts lawyers according to `--auto-lawyers`, `--plaintiff-lawyer-agent`, and `--defendant-lawyer-agent`, starts Pi council members when they are ready to deliberate, and writes `local-run.json` in addition to the normal case packet.  It starts the case runner with the Council API backend so Pi council agents can deliberate through MCP instead of direct model calls inside the case runner.

Basic example:

```bash
set -a
. path/to/aard-env.sh
set +a

pool="../common/data/personas/pool.jsonl"

.bin/aard run \
  --lawyer-auth codex \
  --codex-auth "$HOME/.codex/auth.json" \
  --council-pool "$pool" \
  ex1
```

`aard run` accepts at most one example name.  When the example name is present, it uses `examples/EXAMPLE/complaint.md`, creates a case id like `arbd-ex1-YYYYMMDDHHMMSS`, and writes output under `out/EXAMPLE-PLAINTIFFAGENT-DEFENDANTAGENT-YYYYMMDDHHMMSS`, such as `out/ex1-pi-pi-YYYYMMDDHHMMSS`, unless `--out-dir` is set.  Without an example name, it requires an explicit complaint path and uses a generated case id like `arbd-YYYYMMDDHHMMSS`.

Important run flags:

| Flag | Meaning |
| --- | --- |
| `--complaint` | Complaint file.  Default for examples: `examples/EXAMPLE/complaint.md`. |
| `--file` | Explicit initial evidence file or glob.  May repeat. |
| `--out-dir` | Run output directory. |
| `--policy` | Policy JSON file. |
| `--council-size` | Override council size. |
| `--judgment-standard` | Override judgment standard. |
| `--common-root` | Shared `common/` tree. |
| `--council-pool` | Council JSONL request-spec pool. |
| `--caseapi-addr` | Private Case API address. |
| `--mcp-listen` | MCP listen address.  Default: `0.0.0.0:0`. |
| `--mcp-bearer-token` | MCP bearer token.  Default: generated. |
| `--council-timeout-seconds` | Council turn timeout.  Default: 900 seconds. |
| `--lawyer-timeout-seconds` | Lawyer turn timeout.  Default: 900 seconds. |
| `--max-response-bytes` | Runtime response size override. |
| `--invalid-attempt-limit` | Invalid attempt limit override. |
| `--engine` | Lean engine binary. |
| `--run-id` | Run id override. |
| `--case-id` | Case id override. |
| `--lawyer-instructions` | Lawyer instruction template. |
| `--remote-lawyer-skill` | Remote OpenClaw lawyer skill template. |
| `--council-instructions` | Pi council instruction template. |
| `--auto-lawyers` | `both`, `plaintiff`, or `defendant`.  Default: `both`. |
| `--plaintiff-lawyer-agent` | `openclaw` or `pi` for a locally started plaintiff lawyer.  Default: `pi`. |
| `--defendant-lawyer-agent` | `openclaw` or `pi` for a locally started defendant lawyer.  Default: `pi`. |
| `--lawyer-model` | Lawyer model.  Default: `gpt-6.2-sol`. |
| `--lawyer-thinking` | Lawyer thinking level.  Default: `medium`. |
| `--lawyer-auth` | `auto`, `codex`, or `api-key`.  Default: `auto`. |
| `--lawyer-search` | `openai`, `brave`, or `both`.  Default: `openai`.  `brave` and `both` require `BRAVE_API_KEY`. |
| `--codex-auth` | Codex `auth.json` path. |
| `--mcp-public-base-url` | Public MCP base URL for remote lawyers. |
| `--docker` | Docker command.  Default: `docker`. |
| `--podman` | Podman command.  Default: `podman`. |
| `--openclaw-image` | OpenClaw container image. |
| `--openclaw-timeout-seconds` | OpenClaw agent timeout.  Default: 3600 seconds. |
| `--openclaw-lawyer-start-delay-seconds` | Delay between plaintiff and defendant container starts when both sides use OpenClaw.  Default: 15 seconds. |
| `--openclaw-network` | Docker network for OpenClaw lawyers: `host` or empty. |
| `--pi-image` | Pi container image. |
| `--pi-mcp-adapter` | Pi MCP adapter path or package source. |
| `--council-output-limit-bytes` | Total stdout plus stderr limit per Pi council process.  Default: 128 MiB. |
| `--docker-mcp-host` | Host name Docker containers use to reach MCP.  Default: `host.docker.internal`. |
| `--podman-mcp-host` | Host name Podman containers use to reach MCP.  Default: `127.0.0.1`. |

The council output limit is enforced by the local `aard run` process while it monitors Pi stdout and stderr byte counts every five seconds.  A runaway council process can write more than the configured limit before the next monitor check kills it.  Pi stdout logs compact repeated accumulated `message_update` content fields when a new event contains the previous content as a prefix; the log line then keeps only the tail and adds `aard_log_filter.message: "earlier repeated message_update events dropped"`.

`aard run` writes one pid file per child process in the output directory.  It writes MCP logs under `logs/mcp.stderr`, lawyer and council process logs under `logs/`, final case artifacts in the output root, and `local-run.json` with run-level settings.  For each OpenClaw lawyer, `logs/openclaw-ROLE-trajectory/` holds the session transcript that `openclaw sessions export-trajectory` writes: `attempt-N` after an agent attempt ends, and `stop` when the runner stops a running container.  The transcript records tool calls and results, and it records no hosted web search, which runs inside Codex.  After completion, it prints one final JSON result to stdout.

## Lawyer Auth

A Pi lawyer in Codex auth mode receives `.pi/agent/auth.json` in its home directory, `pi-lawyer-ROLE/` under the run output directory.  The file holds an `openai-codex` entry with the access token, its expiry, and the account id from `auth.json`, and an empty refresh token, so the Pi process cannot refresh the token and invalidate the operator's Codex login.  `aard run` deletes that file and `mcp-adapter.json`, which holds the MCP bearer token, during cleanup.

For an OpenClaw lawyer, Codex auth mode copies only `auth.json` into a per-lawyer Codex home under the run output directory, mounts that directory into the OpenClaw container as `/aard-codex`, and sets `CODEX_HOME=/aard-codex`.  The container command unsets `OPENAI_API_KEY`, reads the staged access token, and imports it into OpenClaw with `openclaw models auth paste-token --provider openai --profile-id openai:codex`.  `aard run` removes those staged Codex homes during normal cleanup; an interrupted process can leave a staged copy behind and should be checked before preserving or sharing the run directory.

Use this command shape for local runs:

```bash
pool="../common/data/personas/pool.jsonl"

.bin/aard run \
  --lawyer-auth codex \
  --codex-auth "$HOME/.codex/auth.json" \
  --council-pool "$pool" \
  ex3
```

API-key mode is supported by the code.  It requires `OPENAI_API_KEY` and passes that variable into the lawyer container, where Pi uses its `openai` provider.  Use it when the deployment intentionally uses Platform API billing for lawyers.

## Secrets And Access

Treat Codex `auth.json`, any staged per-lawyer Codex home, Pi lawyer `auth.json` files, `mcp-adapter.json` files, `OPENAI_API_KEY`, `OPENROUTER_API_KEY`, MCP bearer tokens, and generated remote-lawyer skill files as secrets.  The generated remote-lawyer skill contains an MCP server JSON object with the MCP server bearer token and the assigned case and role parameters.  Give that file only to the OpenClaw instance assigned to that role.

Run packets can contain case evidence, filings, private lawyer work notes, and process logs.  They should be handled as case material.  The command examples use placeholder environment files and hostnames so the manual can be copied without exposing local credentials or machine names.

## Remote OpenClaw Lawyers

Remote lawyer mode lets an independently running OpenClaw act as one lawyer.  The local `aard run` process still owns the case, starts MCP, starts the other lawyer container, starts Pi council members, and writes final output.  The remote OpenClaw connects through MCP and works by repeatedly calling `wait_for_opportunity`.

Use `--auto-lawyers defendant` when the remote OpenClaw will be the plaintiff.  AARD then starts only the defendant lawyer locally and writes `openclaw-plaintiff-lawyer-skill.md` in the output directory.  Use `--auto-lawyers plaintiff` when the remote OpenClaw will be the defendant.  AARD then starts only the plaintiff lawyer locally and writes `openclaw-defendant-lawyer-skill.md`.

Remote runs need a public MCP base URL that the remote OpenClaw process can reach.  The MCP listener is where AARD accepts traffic; the public base URL is what the generated skill gives to the remote OpenClaw.  In VM, NAT, or forwarded-network cases, those addresses often differ.

```bash
out="out/ex1-remote-plaintiff-$(date -u +%Y%m%d%H%M%S)"
AARD_HOST=aard-host.example
pool="../common/data/personas/pool.jsonl"

.bin/aard run \
  --out-dir "$out" \
  --auto-lawyers defendant \
  --mcp-listen 0.0.0.0:8001 \
  --mcp-public-base-url "http://${AARD_HOST}:8001" \
  --lawyer-auth codex \
  --codex-auth "$HOME/.codex/auth.json" \
  --council-pool "$pool" \
  ex1
```

If the remote OpenClaw can reach only localhost, run a TCP forward on the remote machine and set `--mcp-public-base-url` to that local forwarded URL.  The forward target must be a host and port that can reach the AARD MCP listener.

```bash
FORWARD_HOST=aard-forward.example
socat TCP-LISTEN:9001,bind=127.0.0.1,fork,reuseaddr "TCP:${FORWARD_HOST}:8001"
```

With that remote-localhost forward, start `aard run` with `--mcp-public-base-url http://127.0.0.1:9001`.  A healthy MCP service returns HTTP `204` at `/health`:

```bash
curl -i http://127.0.0.1:9001/health
```

Give the generated skill file to the remote OpenClaw.  The file contains the case id, role id, MCP URL, bearer token, server JSON, and the exact work loop.  The remote OpenClaw should configure MCP, call `wait_for_opportunity`, act on ready turns, send work notes before filings, submit admissible evidence when allowed, and stop when `wait_for_opportunity` returns `done`, `failed`, or `error`.

## Output Packet

Every completed or failed case writes a run packet under its output directory.  The exact file set depends on how far the case progressed, but these are the main files:

| File | Contents |
| --- | --- |
| `complaint.md` | Canonical complaint. |
| `policy.json` | Effective policy values. |
| `runtime.json` | Effective runtime limits. |
| `run.json` | Final structured result. |
| `state.json` | Final case state. |
| `certificate.json` | Initialization request, accepted public actions, claimed final state, and final-state hash for replay checking. |
| `council.json` | Council roster, final council statuses, request specs, and failure details when applicable. |
| `digest.md` | Human-readable summary. |
| `transcript.md` | Human-readable transcript with filings and council answers. |
| `events.ndjson` | Event log.  Timestamps are UTC. |
| `work-notes.ndjson` | Off-record lawyer work notes. |
| `evidence-manifest.json` | Evidence metadata and custody information. |
| `evidence-store/` | Stored evidence bytes. |
| `submitted-evidence/` | Accepted lawyer-submitted evidence copies. |
| `local-run.json` | `aard run` summary and run-level options. |

Useful inspection commands:

```bash
jq '{status, phase, answers, final_reason, failure}' "$out/run.json"
jq '.final_state.case.council_answers' "$out/run.json"
jq -r '[.timestamp,.role,.phase,.event_type] | @tsv' "$out/events.ndjson"
jq -r '[.timestamp,.role,.phase,(.notes|length)] | @tsv' "$out/work-notes.ndjson"
```

Use `transcript.md` when reading the full procedural record.  Use `digest.md` when checking the final score set and council rationales.  Use `evidence-manifest.json` and `evidence-store/` when exact source bytes, hashes, or evidence custody matter.

## Policy And Limits

The default policy has five council members and a judgment standard that asks each council member to answer with one integer from 0 through 100.  It limits lawyer filing character counts by phase, limits offered exhibits and technical reports, and sets evidence upload and evidence-read limits.  A policy JSON file can override those fields.

Important default runtime limits are 900 seconds per lawyer turn for `aard run`, 900 seconds per council turn for `aard run`, 128 KiB parsed response size for direct model responses, three invalid attempts per opportunity, and 4096 council output tokens.  `aard case` uses that token cap for direct council model calls.  `aard run` writes a 16384-token per-response cap into each Pi council member's model configuration when the selected `pool.jsonl` entry does not specify `max_tokens` or `max_output_tokens`, and the council instructions state the cap.  A Pi reply that reaches the cap ends the member's process before it answers.

A lawyer failure fails the case.  Examples include deadline expiration and exhausting invalid attempts.  A council member failure dismisses that member, records the failure, and lets the case continue with the remaining seated council members.

## Failure And Status

Case status can be `draft`, active phase names, `closed`, or `failed` inside the case state.  `aard case` exits `0` for a procedural case failure when it has recorded the failure and written the final packet.  It writes a stdout summary with `status: "failed"`, `error`, and a structured `failure` object.  A process-level error, such as an unreadable complaint or unavailable engine, exits nonzero and reports an error.

`aard run` treats lawyer process failure as case failure or run failure depending on where the failure occurs.  It treats council process failure as council-member dismissal when AARD still has the same member opportunity ready.  It kills and reports a council process that writes more than the configured council output limit.

## Running Examples

List available examples:

```bash
find examples -maxdepth 2 -name complaint.md -printf '%h\n' | sort
```

Run `ex1` with local Pi lawyers and Pi council:

```bash
set -a
. path/to/aard-env.sh
set +a

pool="../common/data/personas/pool.jsonl"

.bin/aard run \
  --lawyer-auth codex \
  --codex-auth "$HOME/.codex/auth.json" \
  --council-pool "$pool" \
  ex1
```

Run `ex3` with a dedicated output directory:

```bash
out="out/ex3-$(date -u +%Y%m%d%H%M%S)"
pool="../common/data/personas/pool.jsonl"

.bin/aard run \
  --out-dir "$out" \
  --lawyer-auth codex \
  --codex-auth "$HOME/.codex/auth.json" \
  --council-pool "$pool" \
  ex3
```

## Troubleshooting

If `aard run` fails before starting agents, check environment variables first.  `OPENROUTER_API_KEY` must be set for Pi council agents.  Codex auth mode needs a readable `auth.json`, and API-key mode needs `OPENAI_API_KEY`.

If OpenClaw containers cannot reach MCP, check the MCP URL from the same network context as the container or remote OpenClaw.  A direct terminal `curl` may not prove that an agent process has the same access.  Test `/health` on the MCP public base URL and fix any VM, NAT, firewall, or local-forward problem before starting the remote lawyer.

If a remote OpenClaw says the MCP health endpoint disappeared after deliberation, check whether `aard run` already finished and shut down MCP.  Final results are in the local output directory, especially `run.json`, `digest.md`, and `transcript.md`.  The remote OpenClaw may not be able to retrieve the final result through MCP after the local run exits.

If a run directory is rejected as nonempty, choose a new output directory.  AARD run packets are intended to be immutable records for one case run.  Reusing an output directory mixes artifacts and makes review unreliable.

If a lawyer fails by deadline or invalid attempts, inspect `events.ndjson`, `work-notes.ndjson`, `logs/mcp.stderr`, and the lawyer process logs under `logs/`.  The failure object in `run.json` identifies the role, phase, opportunity id, reason, and message.  Treat that failure as a case failure, not a council-member dismissal.

If a council member fails, inspect `events.ndjson` for `council_member_removed` and related opportunity events.  Also inspect the corresponding Pi process stdout and stderr logs.  A single dismissed council member can be a valid case path if the remaining seated members produce final answers.

A local `aard run` gives each OpenClaw Docker container and each Pi Podman container a name that starts with `aard-` and the case id.  When the case ends, `aard run` removes each named container with `container rm -f`, even when the container's local `docker run` or `podman run` client has already exited, and then deletes staged credentials.  After the run, `docker ps` and `podman ps` should list no container from it.  A container that remains after `run.json` reaches a terminal status is a runner cleanup defect, not part of the case record.

If an attested run fails before lawyers start, check the exact S3 input prefix first.  The prefix must contain `auth.json` and `keys.sh`, and complaint-packet mode also needs `case.tar.gz` and `case-packet.json` written by the driver.  Missing secrets, stale Codex auth, an old attested workload image, or an OpenClaw container that lacks host networking will fail before lawyer filings begin.

If attestation verification fails, treat the run as unverified even when `aard-output.tar.gz` exists.  Compare `manifest.json`, `manifest.sha384`, `attestation.txt`, and `verification.log`, then check the expected PCR values in the AARD Docker runbook before accepting any AMI or image change.  A completed AARD output packet without verified attestation can support debugging, but the run should not be treated as an attested completion.
