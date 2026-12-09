# Procedure Execution

The Lean engine maps case state and a proposed action to a new state or a structured rejection.  It checks role authority, phase, required payload fields, and applicable procedural limits.  `apply_decision` also checks the current state version and opportunity id before applying a tool or pass decision.

Go asks Lean for the next opportunity and constructs the prompt and available tools for its role.  An internal role submits a model response.  An external role submits through the [Role API and MCP adapter](agents.md).  Go manages deadlines, invalid attempts, file custody, storage, and event logs around the engine calls.

Accepted transitions form the replay record.  `adc verify-certificate` re-executes those transitions and checks the claimed final state, as described in the [manual](../manual.md#adc-verify-certificate).

| Diagram | Contents |
| --- | --- |
| [Lean Request Loop](../analysis/lean-simple-flow.md) | Initialization, role view, next opportunity, decision, and step. |
| [Lean Control Flow](../analysis/lean-complete-flow.md) | Request routing, action families, and guards. |
| [Role-View Enforcement](../analysis/role-view-enforcement.md) | Role visibility, support tools, and decision validation. |
| [Analysis Index](../analysis/index.md) | Other diagrams and update instructions. |
