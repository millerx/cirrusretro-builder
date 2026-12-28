# Engineering instructions for Cirrus Retro Builder

## Mission and boundaries
- This repository builds **Cirrus Retro** game-music collections and is a separate companion to [cirrusretro-ios](https://github.com/millerx/cirrusretro-ios). The Builder creates and validates packages; the Player imports and plays them.
- Build a cross-platform, local-first, CLI-first application in **Go**. Prefer the Go standard library, clear domain boundaries, reproducible output and minimal dependencies.
- Use **SQLite** for persistent curation state when needed, not by default for portable package interchange. The proposed `.cirruspack` interchange format is ZIP with versioned JSON metadata and music payloads. Its contract is owned here and must be tested independently of the Player.
- Curate the owner's supplied personal NES soundtracks, including unlicensed games and unresolved releases. The US commercial catalog is an optional view. Prepare for SNES and Sega Genesis without implementing them prematurely. Use US display names when appropriate, but distinguish a game's release region from a music rip's source region.
- Source files are **game music formats**, not ROM images. Support legal/user-supplied music inputs; do not download, commit or redistribute copyrighted game music, game ROMs or cover art without necessary rights. No backend, telemetry or cloud collection service.
- Keep private personal collections, source archives, provider credentials, local databases and generated packs outside the public repository and out of CI artifacts. Commit only original synthetic or expressly redistributable fixtures with provenance.
- Track metadata provenance, licensing, attribution, data freshness and provider terms. A publicly accessible music archive or metadata database is not automatically licensed for redistribution or bulk access. Do not scrape aggressively or bypass access controls.
- Protect against untrusted archives, traversal, archive bombs, oversized records, malformed music data, collisions and ambiguous identities. Make build/validation deterministic where reasonably practical; preserve stable IDs across revisions.

## Project structure and scope
- Read README.md, ROADMAP.md and BACKLOG.md before beginning a milestone.
- Follow the active milestone in ROADMAP.md; B1 established the versioned package specification. Do not change the Player or introduce unrelated features.
- Builder app versions, package schema versions and independently curated collection revisions are distinct. Define compatibility explicitly, including handling unsupported schema versions. Avoid designing an unnecessarily broad format before the first synthetic example works.
- Keep SQLite an internal implementation choice; avoid storing live user state in a .cirruspack. Import/export should not erase user choices made in the Player.
- Document noteworthy decisions and their tradeoffs. Escalate substantial interoperability changes or scope shifts before implementation.

## Development and review workflow
- Develop on a feature branch and open a PR into `main`. Push routine commits, run Go tests and CI, then conduct **two independent Codex GitHub review passes** anchored to the exact PR head SHA, correcting relevant findings. Keep reports concise, post findings/dispositions to the PR, and verify final tests on the reviewed revision. Extra passes only for unresolved serious risks.
- **Builder-only standing merge authorization:** agents may merge an authorized in-scope PR into main after two independent review passes, all material findings resolved, final-head CI green, milestone acceptance criteria satisfied, and no unresolved owner decision. Verify exact head SHA immediately before merging; do not bypass protections, enable unattended GitHub auto-merge, or merge unrelated PRs. Escalate significant architectural, compatibility, licensing, security, cost or scope decisions before merge. Report merged PR and commit, reconcile roadmap/backlog via normal reviewed changes, and confirm branch cleanup. Player merge policy is governed independently by its own AGENTS.md.
- No signing, TestFlight workflow, Xcode or iOS builds belong in the Builder repo. Cross-platform compile tests and Go tests may run in GitHub Actions. Do not introduce paid infrastructure.
- Use the least costly adequate model and reasoning effort: routine Go implementation and tests can use an economical medium-effort model; security, schema interoperability and difficult correctness reviews merit higher effort as needed.
- Hard AI budget: existing ChatGPT subscription only; no paid API calls, top-ups, extra credits or new paid services without express owner consent. Stop and checkpoint on quota exhaustion. Never commit credentials or confidential source material.
- This repository's policies are independent of the Player's protected deployment and signing workflows. Do not modify cirrusretro-ios as part of Builder milestones.

## Local execution and automation
- When a local Codex session has access to the owner's Mac, assume routine Builder execution is authorized within the active task. Discover the existing checkout and Go toolchain, inspect working-tree status, and run compilation, tests, vet, fixture checks and CLI smoke tests directly rather than asking the owner to copy commands. Go has already been installed and a local build has succeeded; verify current availability rather than reinstalling by default.
- Prefer local execution for private source inventory, metadata imports, curation, SQLite backups, package generation and validation. Automate repeatable steps with documented commands or small scripts when useful. Use explicit private working directories outside the repository, preserve original source files and existing identity databases, and avoid destructive cleanup or overwriting unrelated local changes. Verify output before reporting success.
- For cloud-only sessions, run available synthetic tests and CI; report local checks as pending, with a concise handoff to a local Codex session. Never claim Mac execution without evidence. Local tests supplement, not replace, required hosted CI and independent reviews.
- Do not upload private music, databases, provider caches, reports containing private paths, or generated personal packages to GitHub, cloud execution environments or CI. Use synthetic or expressly redistributable fixtures for shared tests. Network acquisition remains subject to verified rights, provider terms and network restrictions.
- Standing authorization covers routine in-scope local commands, builds, tests and non-destructive private processing, not unrestricted access to unrelated personal files, credential disclosure, paid services, system-wide configuration changes, or destructive operations. Escalate material curation ambiguity, missing inputs, licensing questions, actual permission blockers and significant architecture or scope decisions. Prepare validated packages for owner transfer to iPhone; do not claim physical acceptance on the owner's behalf.

## Completion expectations
- Each PR includes scope, recorded commit SHA, test results, two independent review receipts, known limitations and acceptance evidence and any necessary human acceptance procedure.
- For B1, acceptance means a documented package specification, deterministic synthetic reference package(s), successful validation and corrupted-input rejection, and passing Go / cross-platform CI. No real soundtrack imports required.

## Physical iPhone ownership boundary
- Only the owner may operate the physical iPhone. Do not launch or use iPhone Mirroring, remote-control the device, automate its UI, or interact with it on the owner's behalf, even if local permissions allow it.
- Local Mac automation, simulator testing, protected TestFlight delivery and preparation of private packages for transfer remain authorized within existing policies. Provide concise instructions for any necessary physical device actions and await owner-reported acceptance.
