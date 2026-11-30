# Builder backlog

This is a decision and risk inventory, not authority to implement all items. Reconcile at milestone boundaries; use ROADMAP.md for the active scope.

| Area | Question / planned action |
| --- | --- |
| Package specification | B1 established the v1 contract and B5 generates, inspects and compares packages against it. Larger v1 collections currently require independent namespaces. B6B will measure real manifest and payload pressure before a v2 capacity decision. Avoid prematurely supporting every future console. |
| Playback durations | Use B6A NSFe inventory to inform an optional duration/loop/fade model; distinguish unknown durations from zero and don't infer timing from music-file size. Playback defaults remain a separate Player decision. |
| US release eligibility | Research reliable regional game catalogs, alternative US titles, multi-region releases and how identical Japanese/US music is matched. Exclude unofficial/prototype releases by default unless curated exception. |
| Metadata terms | B3 documents six sources in [the assessment](docs/providers.md). Recheck terms before new adapters, live access or export of third-party records. Evaluate soundtrack-edition reconciliation separately. |
| B6B pilot | Obtain a small lawful sample with rip attribution and usage basis, plus a dated NES DAT snapshot. Measure eligibility, overlap, expansion demand and v1 manifest fit before agreeing on B6C scope. |
| Music rights | Music payloads and artwork stay user-supplied and private unless redistributable permission is explicitly verified; synthetic public test fixtures only. |
| Supported audio types | B2 scans the established v1 NSF, SPC and raw VGM profiles by signature. Extended SPC tags, legacy text encodings and less certain ID666 layouts remain deferred. B6A inventories NSFe read-only. Native NSFe packaging and playback are approved future objectives for a revised contract and separate Player work. Specify mandatory chunks, capabilities and playlist/track identity first. VGZ and further formats also require compatibility review. |
| Private working state | B4 uses the ncruces SQLite driver and private working schema 1. Exercise migrations with real historical schemas when the working format evolves. Never make a working database the package interchange contract. |
| Identity and revisions | B4 persists identity through rename, exact deduplication and explicitly confirmed same-layout replacements. Different subsong layouts require distinct items. Player update/removal semantics remain separate. |
| ZIP safety | Reject traversal, absolute paths, symlinks, duplicate normalized names, excessive expansion ratios/count/sizes and bad checksums; define deterministic archive creation rules. |
| Builder portability | CI builds Linux, macOS and Windows targets. B5 tests reproducible output. Cache and pack publication require local hard-link support. Native macOS/Windows runtime acceptance remains future work. |
| Player integration | Separate iOS milestone for safe ZIP import, transactional library updates, provenance display and compatibility fallback, after B1 is accepted. |
| Later features | Favoriting, shuffle, repeat, console artwork, visualizations and broader formats are not part of B1. |
