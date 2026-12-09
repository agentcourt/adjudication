# vmcp

A persistent MCP server implemented in Lean.  It holds the state of a simplified arbitration, accepts or rejects each tool call by rule, advertises to each connection only the tools its role currently holds, and writes an append-only log whose replay is the certificate of the run.  [The VMCP design](../docs/vmcp.md) records the architecture and development plan.  The project is standalone: it builds with `lake build` under Lean `v4.27.0` and imports nothing from the rest of the repository.

## Layout

| Path | Content |
| --- | --- |
| `Vmcp/Engine.lean` | Pure process core: case state, actions, `step`, obligations, replay, certificate check. |
| `Vmcp/Gate.lean` | Pure protocol layer: session bindings, JSON-RPC handling, tool advertisement, commands. |
| `Main.lean` | The I/O shell: envelope transport, log discipline, recovery, `serve` and `verify`. |
| `Proofs/Engine.lean` | Decision soundness (`resSound`), preservation, reachability, certificate soundness. |
| `Proofs/Gate.lean` | Stamping, advertisement soundness, and the no-bypass theorems. |
| `Proofs/Codec.lean` | Round-trip proofs for action and case-state codecs. |
| `Tests.lean` | Compile-time `#guard` tests. |
| `drive/demo.sh` | Drives one full case through the server and verifies the log. |
| `drive/paths.sh` | Tests token rejection, member failure, tampering, and restart recovery. |

## Use

```sh
lake build
drive/demo.sh
drive/paths.sh
```

## Real Clients

`drive/agents.sh` runs one full case with real LLM agents as the participants: five one-shot `claude -p` runs (plaintiff, defendant, three jurors) whose only tools come from the gate.  Each client spawns `drive/mcp-adapter.sh` as its MCP server command.  The adapter is the transport identity: it wraps every client message in this session's envelope, adds the session's token to the client's `initialize`, forwards over the shared control pipe with a lock so lines never interleave, and follows the server's output log for this session's replies.  The client never handles its own identity, which keeps the stamping theorems meaningful for real connections.  The orchestrator carries the public record into juror prompts, since the procedure has no read tools.  Two operational facts from making this work: server replies must flush stdout, because a buffered reply deadlocks a waiting client, and the adapter's log-following poll must be fast, because a client builds its toolset at startup and a slow reply means the agent sees no tools.

The server reads envelope lines from stdin: `{"session": "s1", "payload": <JSON-RPC message>}`.  The envelope multiplexes several participants over one stdio pipe for ad hoc driving; it is the test transport, and one standard MCP stdio connection per participant can replace it without touching the pure layers.  A session authenticates through `initialize` with a `token` named in the config, which binds it to a role and, for council members, a member id.  Tool calls are stamped from that binding; client-supplied identity is ignored.  `vmcp verify --config C --log L --state S` replays the log through the engine and compares the result with the state file.

The config, log, and state files form the replay record.  A passing `verify` shows that the recorded actions produce the claimed outcome under the engine's rules.  Attested execution or independent participant records establish provenance.  At startup, `vmcp serve` replays an existing log and starts a new case when the log file does not exist.  Any other read error stops the server, so it never appends to a log it could not read.

## Theorems

`outcomeSound`: every resolution is backed by its ground, proven for every reachable state and every state an accepted certificate claims.  A `demonstrated` or `not_demonstrated` resolution has at least `required_votes` matching votes, a `no_majority` resolution reached neither threshold, and any settled resolution means the case is closed.  `parseCall_actor`: every action built from a tool call carries the session's bound actor.  `toolsFor_sound` and `toolsFor_complete`: the tools advertised to a session are exactly those from engine obligations matching the session's binding.  `gateStep_no_bypass`: the gate's engine state changes only through `step` on a stamped action from a bound session.  `gateStepCall_change_logged`: a call that changes the engine state emits the log record for the stamped action that produced it.  `action_roundtrip` and `caseState_roundtrip`: decoding an encoded action or case state yields the value, over hand-written codecs, so the log and state files carry exactly the values the theorems govern.  The proof tree has no `sorry`, no `axiom`, and no `native_decide`.

## Current Limits

Action and case-state codecs have round-trip proofs.  Configuration uses derived decoding, and JSON-RPC codecs remain outside that proof coverage.  The log stores complete NDJSON records and flushes before replies, with filesystem synchronization and incomplete-tail recovery still unimplemented.  Startup currently treats every log-read error as empty history.

Request/reply discipline and log completeness at the full `gateStep` boundary remain open proof work.  The supported MCP methods are `initialize`, `tools/list`, and `tools/call`, plus list-changed notifications.  Inbound notifications receive no response.  Upstream forwarding, workflow budgets beyond statement length, and approval binding remain proposed work in the [design plan](../docs/vmcp.md).
