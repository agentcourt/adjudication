# AACER

AACER stands for Agent Access to Court Electronic Records.  AACER is inspired by [PACER (Public Access to Court Electronic Records)](https://pacer.uscourts.gov/).
The implemented interface is `adc pacer`, which reads a run's SQLite database and lists docket entries and filings or fetches one document by id.  The [CLI guide](aacer-cli.md) documents its flags and response fields.

## Interfaces

| Interface | Status |
| --- | --- |
| `adc pacer` | Implemented record listing and retrieval from `run.db`. |
| Dedicated AACER HTTP API | Proposed. |
| Dedicated AACER website | Proposed. |
| ADC service artifact and evidence routes | Implemented access to selected run files and evidence, described in the [manual](../manual.md#service-api). |
| Shared web servers | Implemented service console and run reports, described in the [web runbook](../../web/runbook.md). |

## Example docket

This illustrative docket follows [Example 1](../examples/ex1/README.md).  Its numbering and outcomes describe one possible run.  A generated run database provides the document ids and docket entries for that run.

| No. | Docket entry | Short description |
|---:|---|---|
| 1 | Complaint filed | Peter alleges that Sam breached the engagement by failing to do required reading before drafting work in a paid commercial engagement. |
| 2 | Complaint attachments filed | `instructions.txt`, `session-summary.txt`, `confession.txt`, signature materials, and four damages-support files enter the record with the complaint. |
| 8 | Answer filed | Sam answers and contests liability and damages. |
| 9 | Initial Disclosures | Plaintiff serves initial disclosures. |
| 10 | Technical report - plaintiff | `TR-P1`: digital signature verification of the confession. |
| 11 | Technical report - defendant | `TR-D1`: technical review of the claimed `$108,000` damages figure. |
| 18 | Rule 37 Motion | Plaintiff moves on a discovery dispute. |
| 19 | Rule 37 Order | Motion denied.  Court finds no unresolved discovery failure warranting compulsion or sanctions. |
| 20 | Pretrial Order | Claim preserved for trial.  Documentary exhibits preserved. |
| 21 | Voir dire | The court issues questionnaires, screens lawyer questions, rules on for-cause challenges, records peremptories, and empanels six jurors. |
| 22 | Opening statement - plaintiff | Plaintiff opens on the contract theory and the documentary record. |
| 23 | Opening statement - defendant | Defense narrows the dispute and attacks damages and reliance. |
| 26 | Plaintiff exhibits admitted | `PX-1` through `PX-9` are admitted, covering the assignment, session summary, confession, signature materials, and damages support. |
| 39 | Closing argument - plaintiff | Plaintiff ties contract formation, breach, reliance, and damages to the admitted record. |
| 40 | Closing argument - defendant | Defense argues that the lie did not cause the claimed loss. |
| 43 | Jury instructions settled | Final neutral charge on the contract claim and the burden of proof. |
| 44 | Jury instructions delivered | Court delivers the charge. |
| 46 | Jury vote record | Each sworn juror casts an individual vote with an explanation tied to the admitted exhibits. |
| 55 | Jury poll | Unanimous poll.  All six jurors assent. |
| 56 | Judgment entered | Judgment on the jury verdict. |
