# Cirruspack v2

Builder 0.5.3 generates a single-console collection as one classic stored ZIP. The independent versions are the application's release, the manifest's integer `schema_version` (2 here), and the curator's positive `revision`. Dispatch readers explicitly on schema. Player 0.5.5 accepts v1 packages. Its individual-file NES decoder at commit `c5ee7e1d9df811ddbad47b2e2a75044bf8cc1829` supplies the playback baseline for a future v2 importer. [Player compatibility](https://github.com/millerx/cirrusretro-ios/blob/c5ee7e1d9df811ddbad47b2e2a75044bf8cc1829/docs/nes-compatibility.md)

## Envelope and grammar

Apply the v1 ZIP structure, local/central agreement, contiguous extents, CRC, regular-file, flag, inventory and SHA-256 rules. All members use Store. Allow one `manifest.json` and one member per inventoried payload. Add the lowercase `.nsfe` extension to the v1 payload path grammar. Reject duplicate hashes within v2, even at different paths. An exact duplicate source maps to one payload. Retain distinct versions with different bytes. Read by validated member name. Reject ZIP64, multi-disk ZIP, links, compression, extra files, unsafe paths, invalid or duplicate keys and nulls. Verify the entire staged archive before publication or installation. [v1 envelope](cirruspack-v1.md) · [v2 JSON Schema](../schema/manifest-v2.json)

| Independent ceiling | v2 |
| --- | ---: |
| Archive bytes and sum of stored member bytes | 256 MiB each |
| Central directory | 512 KiB |
| Music payload | 8 MiB, subject to smaller native limits |
| Manifest UTF-8 bytes | 16 MiB |
| Payloads / ZIP members including manifest | 2,048 / 2,049 |
| Games / soundtracks in the whole collection | 2,048 each |
| Native tracks / listening positions before sound-effect exclusion | 65,536 each |

MiB means 1,048,576 bytes. Validate the classic directory under the outer ceilings before allocating entries. Dispatch on the bounded UTF-8 manifest, enforce the selected schema's tighter limits, and reject unsupported versions. Count arrays across the document before expanding them into objects. Apply v1's closed, case-sensitive JSON grammar, bounded labels, regions, positive revision range, identifier syntax and collection-wide entity-ID uniqueness. The schema describes individual JSON values. Whole-collection totals, native ranges, uniqueness, timing conflicts and archive constraints also require procedural validation.

## Catalog and native selection

The required root `console` is `nes` (NSF or NSFe), `snes` (SPC), or `genesis` (VGM). Each game carries its release territory. Optional `original_license` describes the game's console licensing (`licensed` or `unlicensed`). Optional `release_type` describes commercial status (`commercial` or `noncommercial`). Absence means unknown. All combinations are eligible. The payload's separate source territory, attribution and usage basis remain required. A game licensing statement grants no payload rights.

Every native index of every file occurs exactly once across all track records. All tracks of a payload belong to one soundtrack. Several files may contribute to a soundtrack. The stable key is (collection ID, track ID). The track's `file` and **one-based** `index` select the original bytes and subsong. Subtract one exactly once at the decoder boundary. Display array order, playlist position and a decoder's default start are independent of identity.

Use manifest track titles for display. Builder prefers a catalog correction, then native label, then “Track N”. A curated optional track `composer` identifies the composer's role. Native `taut` supplies an embedded track author when present. Keep that credit and the album artist in their original roles. Optional soundtrack `attribution` supplies a curated display credit, with native album artist as fallback. Retain the native game, artist, copyright and ripper fields in the original bytes and keep the file-level provenance visible. Decode embedded display text as UTF-8, with Latin-1 fallback on invalid input. JSON strings remain UTF-8.

For the default queue, visit each soundtrack's files in first-appearance order in its tracks array. For each file, consume its complete native NSFe `plst` if present, otherwise visit all native indices ascending. Skip every index marked by native `psfx` or package `sound_effect: true`. A package `false` contradicting an embedded effect is invalid. Missing classification supplies no additional evidence. Preserve repeated authored positions, each pointing to the same track ID. Never append omitted indices to the default queue. The complete track list remains individually selectable, including omitted tracks and sound effects. INFO/NSF start still describes the file default when opening the file independently. `cirrus inspect --playlists PACK` emits the resulting ordered ID lists.

## Timing

For NES, resolve duration and fade independently by native index. A supplied NSFe `time` or `fade` entry is authoritative, even if negative. Reject a package value for that same component, including an equal copy. Where the native entry is absent, an optional package `duration_ms` or `fade_ms` supplies an integer from −1 through 3,600,000. Any negative embedded value and package −1 explicitly select the Player default. Absence from both sources means unknown and uses the same playback fallback. A zero is an authored zero. Retain the distinction for display and future edits.

Use a 180,000 ms default body and 5,000 ms default fade for unknown/default NES components. Convert each to frames with wide arithmetic, rounding to nearest at 44,100 Hz. Clamp the playback plan to the Player's one-hour ceiling. Zero body starts the fade immediately, zero fade ends at the body boundary, and zero for both has no audio interval. Apply fade once, using the absolute position after seeking. SPC and VGM keep the pinned Player's native timing policies. Reject package timing fields for both.

## Native profiles

Store exact source bytes, including tags. Structural acceptance does not guarantee successful execution of every native selection. Use the pinned decoder's runtime budgets and error handling.

- NSF requires the raw v1 signature, base APU, positive native count, valid one-based start and load, INIT and PLAY addresses at or above 0x8000. Maximum file size is 1 MiB plus 128 bytes. Flat data must fit through 0xffff. Nonzero bank selectors permit a 1 MiB ROM store including the initial 4 KiB page offset. The v2 interchange subset allows only the low two region bits, zero extension flags and a declared program length of zero or exactly the remaining bytes. Reject NSF2 and appended extensions. A legacy marker of 255 is accepted only with the same validated program, all eight bank bytes zero and bytes 122 through 127 all zero (NTSC, base APU, no extensions).
- NSFe uses `NSFE` followed by little-endian length / four-byte ID / body chunks. Limit to 4,096 distinct chunks, reject duplicate IDs, and require INFO before dependent recognized chunks. INFO is 9 or 10 bytes with the three ROM addresses above, region 0–3, mask 0, 8 or 32, native count 1–255 and optional zero-based start less than count (default 0). Dual region plays NTSC. BANK, when present, precedes DATA, contains 1–8 selectors and has at least one nonzero selector. DATA is nonempty and occupies at most 1 MiB including the initial page offset, even without BANK. Flat excess beyond 0xffff remains available through guest bank writes. Absent pages read as zero. Require an empty NEND at the end, allowing the pinned decoder's one trailing empty NEND.
- `auth` and `tlbl` are NUL-terminated fields with a 65,536-byte chunk limit. The first four auth fields and the first native-count labels are at most 255 bytes each. `taut` supplies optional NUL-terminated native author fields (at most 4,096 bytes per inspected field). Native `time` and `fade` are 1–255 little-endian signed 32-bit entries. Ignore timing beyond native count. Native `plst` and `psfx` contain 1–255 zero-based bytes, each strictly below native count. Bound unknown optional chunks and preserve their bytes. Reject unknown mandatory chunks (first byte outside ASCII a–z), RATE, NSF2, VRC7, regn and mixe. [Pinned parser](https://github.com/millerx/cirrusretro-ios/blob/c5ee7e1d9df811ddbad47b2e2a75044bf8cc1829/src/nsfe.c)
- NSFe supports base APU, base plus MMC5 pulses/ExRAM/multiplier (mask 0x08), or base plus Sunsoft 5B fixed-volume tones and gated level changes (0x20). MMC5 PCM and audible 5B noise/envelope requests can fail during playback. Other expansions and all combinations are outside this contract.
- SPC v0.30 and raw PSG-only VGM 1.00 retain their complete v1 profiles, including VGM's command budget. [SPC and VGM restrictions](cirruspack-v1.md#music-profiles)

## Revisions and migration

Maintain the collection namespace, game, soundtrack and track IDs across revisions. A higher revision may move from v1 to v2 and add native tracks omitted under v1. All retained selections keep their track IDs. Every predecessor v1 file must belong to the successor console, including files being retired. A mixed-console predecessor requires a reconciled v1 revision before migration. V1 aliases assigning multiple IDs to a retained native selection also require reconciliation. A single-console collection must keep its console. Reject downgrades and non-increasing updates. Player may recognize an identical installed revision for idempotent repair. Reject different content at the same revision.

For retained native tracks, require the same index and exact payload hash (renames allowed), or the same path and verified equivalent NES program signature. The latter compares program bytes, native count, addresses, region, chip mask, bank layout and declared callback periods. Unknown playback-affecting chunks preclude equivalence. Metadata-only retags of comparable programs can preserve identities. Reject changing IDs at a retained path/index or hash/index, changing entity kinds, and unverified replacement programs under a surviving track ID. Retain historical retired IDs on the consumer. A pairwise check can only inspect its two revisions. Keep listening state keyed by stable IDs outside the archive.

`pack --previous OLD ...` and `build-v2 --previous OLD ...` validate both complete archives and the update before publishing a new output name. Compare reports schema, console, revisions, catalog edits and payload hashes. The latter also capture embedded metadata changes. [Builder workflow and Player acceptance tests](b6c-handoff.md)
