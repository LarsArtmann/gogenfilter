# Status Reports

Point-in-time session reports land here as `YYYY-MM-DD_HH-MM_<slug>.md`. They are historical
snapshots — never rewritten, only annotated (`~~item~~ done at <hash>`) — and they are drained by
the docs-health cadence ritual: the gate tolerates at most 15 live reports and no live report older
than 21 days, after which a report gets a `> **Live remainder:**` banner and moves to
[`archive/`](archive/) with a row in [`archive/MANIFEST.md`](archive/MANIFEST.md).

## Live reports

| Report                                                                                                                                 | Session                              | Status                               |
| -------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------ | ------------------------------------ |
| [2026-12-16_09-00_issue-104-markerless-deepcopy-and-swagger-doc.md](2026-12-16_09-00_issue-104-markerless-deepcopy-and-swagger-doc.md) | Issue #104 detection fix (`c6ef204`) | Live — follow-ups in its section (f) |

## Archived reports

[`archive/MANIFEST.md`](archive/MANIFEST.md) classifies every archived report and records why it
moved. Reports archived before 2026-12-07 predate the manifest and the inline-verdict marker canon
(their resolutions sit in per-file `RESOLVED` / `ANNOTATION_DATE` HTML comments instead).
