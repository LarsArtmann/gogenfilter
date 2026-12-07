# Archive Manifest

One line per archived report: filename → classification + the deciding reason (docs-health archive
rule). Newest sweep first.

Reports archived **before 2026-12-07** predate this manifest and the inline-verdict marker canon —
they were closed with per-file `RESOLVED` / `ANNOTATION_DATE` HTML comments instead of `~~…~~ done
at` strikes, so they are listed only by directory, not below.

## 2026-12-07 — cadence sweep (21 reports)

Why: 19 live reports (threshold 15) with the oldest dated 2026-07-20 (140 days, threshold 21) — the
entire corpus predated the archive bar. Before each `git mv` the file passed `docs-gates rows
--strict` and `docs-gates rows --bare`; the per-row status/evidence/metrics matrices carry a
`<!-- check-rows:ledger -->` marker because their rows are inline verdicts, not a task backlog.

Classification vocabulary:

- **ARCHIVED-SNAPSHOT** — point-in-time report; §f forward work is mirrored in the living docs
  named in the last column; §f items with no evidence of completion were left UNSTRUCK on purpose
  (the count is recorded), so the file reads as history, not as a live backlog.
- **ARCHIVED-RESOLVED** — the report has no §f section and every claim is a completed-work record.

<!-- check-rows:ledger -->

| Report                                                 | Date       | Classification    | Open §f items retained | Owning living docs                                                                  |
| ------------------------------------------------------ | ---------- | ----------------- | ---------------------- | ----------------------------------------------------------------------------------- |
| 2026-07-09_09-59_documentation-drift-elimination.html  | 2026-07-09 | ARCHIVED-RESOLVED | 0 (HTML export)        | `TODO_LIST.md` "Documentation", `ROADMAP.md`                                         |
| 2026-07-20_12-36_messaging-clarity-and-verification-round-2.md | 2026-07-20 | ARCHIVED-SNAPSHOT | 50                     | `TODO_LIST.md` "Website", `ROADMAP.md`                                               |
| 2026-07-20_14-22_ci-readme-recovery.html               | 2026-07-20 | ARCHIVED-RESOLVED | 0 (HTML export)        | `TODO_LIST.md` "CI / Process", `ROADMAP.md`                                          |
| 2026-07-26_17-14_gendocs-table-alignment-fix.md        | 2026-07-26 | ARCHIVED-SNAPSHOT | 50                     | `TODO_LIST.md` "Documentation"                                                       |
| 2026-07-26_17-28_docs-health-round3-self-review.md     | 2026-07-26 | ARCHIVED-SNAPSHOT | 50                     | `TODO_LIST.md` "Documentation"                                                       |
| 2026-07-26_18-02_v3.3.2-release-brutal-self-review.md  | 2026-07-26 | ARCHIVED-SNAPSHOT | 30                     | `TODO_LIST.md` "Dependencies / Security", "Documentation"                            |
| 2026-08-05_07-45_post-v3.3.2-diff-review.md            | 2026-08-05 | ARCHIVED-SNAPSHOT | 16                     | `TODO_LIST.md` "Dependencies / Security"                                             |
| 2026-08-05_08-11_v3.3.3-release-status.md              | 2026-08-05 | ARCHIVED-SNAPSHOT | 18                     | `TODO_LIST.md` "Dependencies / Security"                                             |
| 2026-08-05_08-43_filter-detailed-and-content-implementation.md | 2026-08-05 | ARCHIVED-SNAPSHOT | 43            | `TODO_LIST.md` "v4 — golangci-lint Plugin", "Dependencies / Security"                |
| 2026-08-05_10-35_v3.4.0-release-and-branch-protection-deprioritization.md | 2026-08-05 | ARCHIVED-SNAPSHOT | 45 | `TODO_LIST.md` "CI / Process"                                                  |
| 2026-08-10_16-41_docs-health-pass.md                   | 2026-08-10 | ARCHIVED-SNAPSHOT | 50                     | `TODO_LIST.md` "Documentation"                                                       |
| 2026-08-10_19-25_pareto-execution-full-sprint.md       | 2026-08-10 | ARCHIVED-SNAPSHOT | 50                     | `TODO_LIST.md` "v4 — golangci-lint Plugin", "Website"                                |
| 2026-08-10_22-48_scanerror-v3.5.0-prep-and-v4-plugin.md | 2026-08-10 | ARCHIVED-SNAPSHOT | 50                    | `TODO_LIST.md` "v4 — golangci-lint Plugin"                                           |
| 2026-08-10_23-30_theme-unification-and-npm-overrides-audit.md | 2026-08-10 | ARCHIVED-RESOLVED | 0 (no §f section) | `TODO_LIST.md` "Website", "Documentation"                                          |
| 2026-08-11_05-31_brutal-self-review-and-comprehensive-status.md | 2026-08-11 | ARCHIVED-SNAPSHOT | 50            | `TODO_LIST.md` "Documentation"                                                     |
| 2026-08-11_05-57_brutal-self-review-ii-three-state-toggle.md | 2026-08-11 | ARCHIVED-SNAPSHOT | 50             | `TODO_LIST.md` "Website"                                                           |
| 2026-09-30_06-04_go127-migration-completion-quality-gate-recovery.md | 2026-09-30 | ARCHIVED-SNAPSHOT | 50        | `TODO_LIST.md` "Dependencies / Security", "CI / Process"                            |
| 2026-10-25_16-31_benchmark-and-observability-tooling-research-session.md | 2026-10-25 | ARCHIVED-SNAPSHOT | 24 | `TODO_LIST.md` "CI / Process", `ROADMAP.md`                                     |
| 2026-10-25_16-57_forgejo-migration-assessment-self-review.md | 2026-10-25 | ARCHIVED-SNAPSHOT | 53          | `TODO_LIST.md` "Forgejo CI Migration (2026-10-25)"                                 |
| 2026-10-25_19-05_forgejo-migration-execution-report.md | 2026-10-25 | ARCHIVED-RESOLVED | 0 (no §f section)      | `TODO_LIST.md` "Forgejo CI Migration (2026-10-25)"                                   |
| 2026-10-31_06-16_forgejo-migration-status-and-self-critique.md | 2026-10-31 | ARCHIVED-SNAPSHOT | 48 (2 resolved inline: §f.24 probe.yml concurrency `1844689`, §f.47 this archive) | `TODO_LIST.md` "Forgejo CI Migration (2026-10-25)", "CI / Process" |

### Notes on this sweep

- `2026-10-31_06-16_…` §f.25/§f.30/§f.44 were harvested into `TODO_LIST.md` ("Decide the benchmark
  trigger policy", "Add a smoke workflow", "Confirm the release-decision defaults (D2/D3)") before
  the move, so those three remain traceable from the living docs.
- `2026-09-30_06-04_…` §f is a 50-row "top 50 next things" table; its rows cite TODO_LIST/ROADMAP
  items and were inventoried, so the table carries a `check-rows:ledger` marker rather than strikes
  it cannot honestly carry.
- The two `.html` reports were HTML exports sitting in the live scan's blind spot (the freshness gate
  cannot read `.html`); they were archived with the rest so no report lingers outside the ritual.
