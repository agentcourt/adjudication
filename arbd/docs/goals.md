# Design Goals

AARD collects a council's numerical judgments on one disputed question.  The complaint states the question, policy supplies the judgment standard, and each seated member records an integer from `0` through `100` with a rationale.

## Procedure And Results

AARD retains AAR's ordered merits phases, evidence custody, lawyer APIs, council identities, and output structure.  Degree-specific behavior changes the complaint heading, council action, stored answers, and closure rule.

Each council member's answer remains in the result map under its `member_id`.  The engine closes after every seated member has answered once.  Disagreement remains visible in the recorded answers and rationales.

## Advocacy And Method

The plaintiff argues for the highest answer the evidence supports, and the defendant argues for the lowest supported answer.  Each side explains its method, identifies its evidentiary basis, and adjusts its position when adverse evidence narrows the supported range.

Filings identify scoring anchors and explain how particular facts change the proposed answer.  The examples compare works with different levels of textual reuse.  Their council rationales should distinguish shared setting, copied structure, reused wording, and independent material when those distinctions determine the answer.

The [practice guide](practice.md) describes advocacy within the procedure, and the [parameters guide](params.md) describes policy and runtime settings.
