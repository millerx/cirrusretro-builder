# Builder backlog

This is a decision and risk inventory, not authority to implement all items. Reconcile at milestone boundaries; use ROADMAP.md for the active scope.

| Area | Question / planned action |
| --- | --- |
| Package specification | B1 established the v1 contract and B5 generates, inspects and compares packages against it. Larger v1 collections currently require independent namespaces. The [B6B pilot](docs/b6b-pilot.md) provides a preliminary v2 capacity envelope. A private commercial pilot measured native storage and manifest size. Benchmark transactional Player imports before setting v2 limits. Avoid prematurely supporting every future console. |
| Playback durations | Use B6A NSFe inventory to inform an optional duration/loop/fade model; distinguish unknown durations from zero and don't infer timing from music-file size. Playback defaults remain a separate Player decision. |
| US release eligibility | Research reliable regional game catalogs, alternative US titles, multi-region releases and how identical Japanese/US music is matched. Apply commercial eligibility to the optional US commercial view. Review prototypes and unlicensed releases separately for that view. |
| Metadata terms | B3 documents six sources in [the assessment](docs/providers.md). Recheck terms before new adapters, live access or export of third-party records. Evaluate soundtrack-edition reconciliation separately. |
| Personal library inclusion | Allow all lawfully supplied playable NES music in the personal library regardless of catalog matches, release territory or original game licensing. Report unsupported or malformed inputs individually and preserve their originals for diagnosis. |
| Commercial collection evidence | The B6B private pilot met the sample target. For wider collection coverage, verify remaining US claims, compare regional soundtrack programs where both editions are available, and measure collection-wide matching accuracy with an independently selected sample. |
| Music rights | Record payload and access permission per source. Keep acquisition inputs and outputs private. Use synthetic public test fixtures. |
| Supported audio types | B2 scans the established v1 NSF, SPC and raw VGM profiles by signature. Extended SPC tags, legacy text encodings and less certain ID666 layouts remain deferred. B6A inventories NSFe read-only. Native NSFe packaging and playback are approved future objectives for a revised contract and separate Player work. Specify mandatory chunks, capabilities and playlist/track identity first. VGZ and further formats also require compatibility review. |
| Private working state | B6B migrates B4 working catalogs to private SQLite schema 2 for inventory-only candidates. Preserve IDs and curation across later migrations. Never make a working database the package interchange contract. |
| Identity and revisions | B4 persists identity through rename, exact deduplication and explicitly confirmed same-layout replacements. Different subsong layouts require distinct items. Player update/removal semantics remain separate. |
| ZIP safety | Reject traversal, absolute paths, symlinks, duplicate normalized names, excessive expansion ratios/count/sizes and bad checksums; define deterministic archive creation rules. |
| Builder portability | CI builds Linux, macOS and Windows targets. B5 tests reproducible output. Cache and pack publication require local hard-link support. Native macOS/Windows runtime acceptance remains future work. |
| Player integration | Separate iOS milestone for safe ZIP import, transactional library updates, provenance display and compatibility fallback, after B1 is accepted. |
| Later features | Favoriting, shuffle, repeat, console artwork, visualizations and broader formats are not part of B1. |
