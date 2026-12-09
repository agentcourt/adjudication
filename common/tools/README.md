# Common Tools

This directory contains shared diagram, theorem-catalog, proof-inventory, and model-call plotting tools for the adjudication systems.

## Files

| File | Role |
| --- | --- |
| `gendiagram.sh` | Generate diagrams from source files. |
| `gentheorems.py` | Render the theorem table from `theorems.tsv`. |
| `llm_graph.py` | Plot model-call timing and byte counts from logs. |
| `proofstats.sh` | Count theorem and lemma declarations, lines, and bytes in proof source files. |

Model and provider-endpoint evaluation, clustering, graphing, and pool-selection tools live under [Model Pool](../../model-pool/README.md).
