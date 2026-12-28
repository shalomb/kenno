[← AGENTS](../AGENTS.md)

# Briefs

One brief per change. Copy [BR-000-template](BR-000-template/brief.md) to `BR-NNN-<slug>/brief.md`.
A brief being shaped can be as long as it needs. When it lands, condense it to its outcome,
results, lasting constraints and evidence; Git history keeps the full text.
After that it is not edited: to change what it decided, write a new brief that supersedes it.
Never move a brief or reuse its ID, or renumber its key results: code, commits and the changelog cite them.

Status is one of *shaping*, *landed* or *dropped*. *Serves* names an outcome in the [vision](../product/vision.md#outcomes);
when a brief lands, update that outcome's status there.

| ID | Change | Serves | Status |
|---|---|---|---|
| [BR-001](BR-001-oss-readiness/brief.md) | Make the repository presentable and maintainable as OSS | all | landed |
| [BR-002](BR-002-kenno/brief.md) | Rename the tool to kenno, out of the shadow of Charm's CLI of the same old name | all; added O-4 | landed |
