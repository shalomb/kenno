[← AGENTS](../AGENTS.md)

# Briefs

One file per change. The ID is permanent: commits, code and the changelog cite it.

| ID | Change | Serves | Status |
|---|---|---|---|
| [BR-001](BR-001-oss-readiness.md) | Make the repository presentable and maintainable as OSS | all | landed |
| [BR-002](BR-002-kenno.md) | Rename the tool from gum to kenno; add `now scan` | all; added O-4 | landed |

## Lifecycle

1. **Shaping.** Copy [BR-000-template.md](BR-000-template.md) to `BR-NNN-<slug>.md` and add a row above.
   Name the [vision outcome](../product/vision.md#outcomes) it serves.
2. **Landed.** Condense the brief to its outcome, results, lasting constraints and evidence
   (Git history keeps the rest), and update the outcome's status in the vision.
   **Dropped** briefs keep one line that says why.
3. After that, do not change what a brief decided. Write a new one that supersedes it.
