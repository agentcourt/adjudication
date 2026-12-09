# Protective Orders

The Lean engine implements `enter_protective_order` and `lift_protective_order` as judge actions.  An order records its id, scope, target, allowed roles, note, entry date, and active status.  Lifting an order records its lifting date and updates its status.  The governing text is [ARCP Rule 26](ARCP.md#rule-26-duty-to-disclose-general-provisions-governing-discovery) and [Rule 87](ARCP.md#rule-87-agent-assisted-litigation-orders).

Protective-order-specific access enforcement remains unimplemented.  `viewForRole` builds the role view without consulting `protective_orders` or `allowed_roles`, and case-file tools use that view.  The recorded order therefore documents a judicial restriction while file access continues under the existing role-view rules.

The [attested execution runbook](../Dockerfile.md) describes verification of the execution environment and output artifacts.  Confidential processing in an enclave and enforcement over an external agent's later handling of disclosed material remain design goals.
