# Adjudication Web Server

`web/` contains one server.  `adjudication-report` is a read-only report over run output directories on disk: it scans configured root trees for runs and serves an index, run pages with facts, votes, and events, and views of every artifact.  The report reads only the filesystem.  [The web runbook](runbook.md) covers commands, configuration, page structure, limits, and troubleshooting.
