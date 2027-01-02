# Builder backlog

This is a decision and risk inventory, not authority to implement all items. Reconcile at milestone boundaries; use ROADMAP.md for the active scope.

| Area | Question / planned action |
| --- | --- |
| Package specification | V2 implements a single classic stored ZIP per console with explicit, measured capacity limits. Profile near-limit v3 transactional imports with bounded console image decoding. [B6C measurements](docs/b6c-handoff.md) |
| Playback durations | V2 preserves native body/fade, authored defaults and zero, and permits package timing only for missing NES components. Test seeks and one-hour ceiling in the Player. |
| US release eligibility | Research reliable regional game catalogs, alternative US titles, multi-region releases and how identical Japanese/US music is matched. Apply commercial eligibility to the optional US commercial view. Review prototypes and unlicensed releases separately for that view. |
| Metadata terms | B3 documents six sources in [the assessment](docs/providers.md). Recheck terms before new adapters, live access or export of third-party records. Evaluate soundtrack-edition reconciliation separately. |
| Personal library inclusion | Allow all lawfully supplied playable NES music in the personal library regardless of catalog matches, release territory or original game licensing. Report unsupported or malformed inputs individually and preserve their originals for diagnosis. |
| Commercial collection evidence | The B6B private pilot met the sample target. For wider collection coverage, verify remaining US claims, compare regional soundtrack programs where both editions are available, and measure collection-wide matching accuracy with an independently selected sample. |
| Music rights | Record payload and access permission per source. Keep acquisition inputs and outputs private. Use synthetic public test fixtures. |
| Supported audio types | V2 adds native NSFe and bounded legacy NSF, with the pinned Player 0.5.5 expansion profiles. SPC and raw VGM retain v1 limits. Further formats require compatibility review. |
| Private working state | B6B migrates B4 working catalogs to private SQLite schema 2 for inventory-only candidates. Preserve IDs and curation across later migrations. Never make a working database the package interchange contract. |
| Identity and revisions | B4 persists identity through rename, exact deduplication and explicitly confirmed same-layout replacements. Different subsong layouts require distinct items. Player update/removal semantics remain separate. |
| ZIP safety | Reject traversal, absolute paths, symlinks, duplicate normalized names, excessive expansion ratios/count/sizes and bad checksums; define deterministic archive creation rules. |
| Builder portability | CI builds Linux, macOS and Windows targets. B5 tests reproducible output. Cache and pack publication require local hard-link support. Native macOS/Windows runtime acceptance remains future work. |
| Player integration | Player v2 and [v3 artwork](docs/artwork-player.md) passed owner acceptance. Keep the remote JPEG and embedded console profiles distinct in regression tests. |
| Game artwork | Recheck [provider policies](docs/artwork-providers.md) before release. Test explicit track-list opens, bounded JPEG decoding and provider-specific consent, cache and denial handling. GitHub remains an evaluated alternative. No automatic host fallback or bulk retrieval. |
| Later features | Favoriting, shuffle, repeat, console artwork, visualizations and broader formats are not part of B1. |
