# VMCP Design

VMCP is a standalone Lean MCP server with a simplified arbitration procedure.  The [project guide](../vmcp/README.md) documents its commands, transport, tests, and proof results.  This document separates that implementation from the proposed general tool gateway.

## Current Implementation

| Component | Implemented behavior |
| --- | --- |
| Engine | Openings, sequential council votes, member failure, strict-majority resolution, and replay. |
| Gate | Token-bound sessions, role-stamped actions, dynamic tool advertisement, JSON-RPC handling, and log commands. |
| Shell | Envelope messages on stdin and stdout, log append before replies, state snapshots, startup replay, and verification. |
| Proofs | Reachable-state and accepted-record outcome soundness, actor stamping, tool-list soundness and completeness, engine-step confinement, call-level logging, and action/state codec round trips. |

Tools act on the arbitration state inside VMCP.  Upstream MCP clients, upstream process spawning, external tool forwarding, response-observation records, budgets beyond statement length, and approval-bound tool arguments remain proposed work.

### Sessions And Authority

Each envelope identifies a session.  During `initialize`, a configured token binds that session to an actor and, for council members, a member id.  The gate stamps actions from this binding and computes advertised tools from the engine's current obligations.  A token already bound to another session is rejected.

`parseCall_actor`, `toolsFor_sound`, and `toolsFor_complete` prove the identity and advertisement properties.  `gateStep_no_bypass` relates changes in engine state to accepted stamped actions.  `gateStepCall_change_logged` establishes the log record at the call-handling boundary.  The shell, token configuration, compiler, runtime, and filesystem remain trusted components.

### Persistence And Verification

The shell appends accepted actions as NDJSON and flushes the log handle before sending replies or notifications.  It writes a state snapshot after each append.  Startup replays actions from the log and creates fresh session state.  `verify` replays the same actions and compares the resulting case state with the supplied state file.

Action and case-state codecs have round-trip proofs.  Configuration uses derived decoding.  JSON-RPC codecs and a recovery theorem remain open.  Record framing, checksums, a hash chain, and filesystem synchronization remain unimplemented.  Recovery requires complete parseable log lines.  Startup currently treats every log-read error as empty history, including errors other than a missing file.

Verification establishes that recorded actions produce the claimed outcome under the engine rules.  Record provenance requires an independent source, such as participant records or attested execution.

## Proposed General Gateway

The proposed gateway would connect agent MCP sessions to upstream tool servers.  A pure engine would govern the process, the protocol layer would issue forwarding commands after accepted actions, and the shell would execute those commands.  Upstream replies, timeouts, and operator interventions would return as recorded observations.

The proposed state manager would define a record format and crash assumptions before a recovery theorem.  Any integrity scheme would need a trusted reference for the expected record.  New workflow policy would specify budgets, approval identity, argument equality, and allowed actions before adding those controls to the engine.

## Remaining Work

| Area | Work |
| --- | --- |
| Persistence | Distinguish missing logs from read failures, define incomplete-tail handling and synchronization, then prove recovery under the chosen disk model. |
| Protocol | Prove request/reply discipline, protocol-codec round trips, and log completeness at `gateStep`. |
| Upstream execution | Select a workflow and define its forwarding and response-observation semantics. |
| Policy | Add workflow-specific budgets or approval binding after their rules are agreed. |
| Evaluation | Test the selected workflow and measure tool-call overhead. |
