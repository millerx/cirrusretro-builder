# Cirrus Retro Builder roadmap

The Builder is a separate Go CLI that curates and packages retro **music files** for the [Cirrus Retro iPhone Player](https://github.com/millerx/cirrusretro-ios). The two repositories communicate only through a documented, versioned `.cirruspack` archive contract. Collections and application releases are independent.

## Working architecture
- **Builder:** local music source scan, metadata/catalog research, identity matching, regional curation, provenance, validation and ZIP package export
- **Package:** inspectable ZIP container with manifest, catalog, native music payloads and optional separately licensed artwork; versioned JSON schema and stable content identifiers
- **Player:** imports and indexes validated packages, owns listening preferences and plays music. No dependence on Builder source or backend
- **Private data:** copyrighted music, licensed artwork, raw provider caches, personal SQLite state and finished personal collections stay outside public source control

## Milestones

### B1 — Foundation and interchange contract (0.1.0; complete)
- Establish Go module, minimal CLI, tests, cross-platform CI and initial repo documentation.
- Specify `.cirruspack` v1 (ZIP + versioned JSON) with explicit required fields, stable identities, format capabilities, checksums, provenance and archive safety limits.
- Define game → soundtrack → track hierarchy while allowing one multi-track NSF or many individual SPC/VGM files; separate game regional eligibility from music-source provenance.
- Decide the smallest practical track information needed for faithful mapping, while making missing timing/credits explicit.
- Ship **synthetic** example fixture package(s), a CLI command to inspect/validate them, negative tests and compatibility documentation.
- Do not implement live metadata providers, acquisition, SQLite curation workflow, real US catalogs or the iOS importer.
- **Acceptance:** independently reviewed PR, passing Go tests and CI, reproducible reference fixture, validated contract and clear instructions for future Player implementation; owner performed GitHub merge for B1. Future Builder merges follow AGENTS.md.

B1 merged via PR #1; owner confirmed completion.

### B2 — File scanner and identification (0.2.0; complete)
- Scan user-supplied NSF, SPC and supported raw VGM; inspect contents, detect types and identify track layout and duplicates without full ROMs.
- Report unsupported variants and missing metadata; retain raw provenance.

### B3 — Metadata providers and US release catalog (0.3.0; complete)
- Evaluate source licensing, access restrictions, coverage and reconciliation for No-Intro and music-specific catalogs.
- Introduce opt-in adapters and locally cached, attributable records; start with NES US releases.

### B4 — Matching and curation (0.4.0; complete)
- Stable game/music identity, ambiguity reporting, corrections, exceptions, duplicate/revision policy and private working SQLite catalog.

### B5 — Package generation (0.5.0; complete)
- Reproducible console packs with incremental validation and revision comparison; support private NES-US pack creation.

### B6A — Source inventory and collection feasibility (0.5.1, complete)
- Inventory NSF and NSFe read-only, with native subsong metadata, duplicate detection, expansion-chip requirements and current v1 capacity estimates.
- Establish a private local workspace and evaluate NES soundtrack and metadata sources. Verify with original synthetic fixtures. A real-world collection size and coverage assessment depends on lawful source material.
- Acceptance covers local CLI and synthetic validation, cross-platform CI and independent review. See the [inventory guide](docs/source-inventory.md) and [source assessment](docs/providers.md#b6a-nes-music-source-assessment-2026-11-30).

### B6B — Source acquisition and pilot curation (0.5.2, complete)

- Software scope covers opt-in acquisition, a broader No-Intro evidence import and private curation of inspected NSF and NSFe candidates.
- A rights-cleared technical pilot and a separate personal-use commercial pilot exercised real NSF and NSFe sources. The commercial pilot used the official NES DAT and independent retail evidence, and exercised v1 generation for eligible NSF. See the [pilot results and v2 recommendations](docs/b6b-pilot.md).

### B6C — Cirruspack v2 contract and generation (0.5.3, complete)

- Implements an independently validated single-console classic ZIP, native NSF/NSFe, stable native identity, authored playlists, timing precedence and checked v1 migration. V1 import compatibility remains a separate supported contract.
- The private engineering candidate includes all 716 supplied music files and 20,834 native subsongs. Release matching, territory and original game licensing enrich the collection. Unresolved games and alternate soundtracks remain accessible.
- Acceptance evidence, measured resource limits and Player regression requirements are in the [B6C handoff](docs/b6c-handoff.md).

### B6D — Personal NES library acceptance (complete)

- [Player 0.5.6 acceptance](https://github.com/millerx/cirrusretro-ios/blob/475cb53a76f1eb594962c5d53fd43fe37f301565/docs/cirruspack-v2.md) records owner acceptance and installation of the permanent NES collection.

### Artwork and Cirruspack v3 (0.6.1)

- Preserve v2 music, identities and migration checks. Add verified console photos and structured credits, deterministic offline mapping to stable games, optional restricted references, synthetic fixtures and private revision candidates.
- [Specification](docs/cirruspack-v3.md) · [Generation](docs/generation.md) · [Player handoff](docs/artwork-player.md). [Player 0.5.11 build 30 passed owner acceptance](https://github.com/millerx/cirrusretro-ios/pull/24#issuecomment-8295038861). It accepts bounded remote JPEG comments on Zophar track-open requests. Embedded console validation remains unchanged. Prior offline-only and Libretro references keep their original modes. [Local filename coverage](docs/artwork-providers.md) uses per-console Libretro indexes and existing NES No-Intro evidence.

### B7 — SNES and Genesis expansion (0.7.0; proposed)
- Adapt source formats, content organization and catalog enrichment; retain the same stable package contract where practical.

### B8 — Stable tooling (1.0.0; aspirational)
- Compatibility guarantees, documentation, recovery and cross-platform binary releases.

## Cross-project integration gate
The Player repository independently implements importer and on-device indexing **after B1 contract review and merge**. A change that breaks deployed package compatibility requires explicit versioning and a separate Player migration plan.

See [BACKLOG.md](BACKLOG.md) for decisions and risks outside the current milestone.
