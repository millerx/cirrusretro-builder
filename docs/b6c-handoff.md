# B6C · Builder 0.5.3 to Player

Implement v2 as a separate schema path alongside the installed v1 reader. The baseline is Player main `c5ee7e1d9df811ddbad47b2e2a75044bf8cc1829`. The 0.5.5 full-plan measurements were made on build 20 at `4af7bda0a1049c133e76c090743519049c8cfb0d`. [Contract](cirruspack-v2.md) · [JSON Schema](../schema/manifest-v2.json) · [Player package validation](https://github.com/millerx/cirrusretro-ios/blob/c5ee7e1d9df811ddbad47b2e2a75044bf8cc1829/ios/App/PackManifest.swift) · [Transactional store](https://github.com/millerx/cirrusretro-ios/blob/c5ee7e1d9df811ddbad47b2e2a75044bf8cc1829/ios/App/CollectionStore.swift)

## Private engineering candidate

The December 6 Mac inventory matched the 716 music paths and complete-file hashes in the saved B6B inventory. It contains 15 NSF and 701 NSFe, 20,834 native selections, 690 authored playlists, three MMC5, one Sunsoft 5B and one legacy NSF. All music was included, with zero exact duplicates. Finder's single nonmusic metadata file was the only omission. The private coverage report lists all paths and reasons. A backup of the 710-item commercial-pilot catalog preserved its selections, credits, labels and IDs through sync of the six additional supported inputs. The v1 pilot's two payloads retained every identity in the v2 revision. Both builds of the full candidate produced identical bytes.

Twenty-nine releases had curated associations. The 599 requiring review, 87 unmatched and one ambiguous release each retain a provisional game and an accessible soundtrack. Counts of games describe catalog entries, not independently verified distinct releases. The default queues contain 10,663 positions after explicit sound-effect exclusion. The collection keeps all native selections. Usage is owner-reported permission for personal use. Private source files, usage evidence, databases, reports and packages stay on the owner's Mac.

| Measured candidate | Bytes or count |
| --- | ---: |
| Music payloads / total ZIP members | 716 / 717 |
| Original payload bytes / largest payload | 15,323,810 / 520,925 |
| Serialized compact manifest | 2,067,181 |
| Central directory | 46,476 |
| Stored archive | 17,472,493 |
| Native rows / pre-exclusion queue positions | 20,834 / 10,668 |

A single physical archive fits with roughly 2.9× payload-count headroom, 3.1× native-track headroom and 8.1× manifest headroom. The 256 MiB archive ceiling permits growth in average payload size independently of track count. The 512 KiB directory fits 2,049 bounded conventional names and writer headers. The entry, directory, JSON and payload caps apply independently. This measured workload fits classic ZIP directly.

Local Go validation took 0.07 seconds and approximately 29.4 MB peak RSS on the owner's ARM64 Mac. A local staging exercise checked each hash, wrote 716 payloads and atomically published a compact JSON index containing the manifest, decoded native metadata and default queues. The index occupied 3,889,981 bytes. One generation occupied 19,213,791 logical bytes (21,164,032 allocated for its files). The warm-cache staging exercise took 0.12 seconds. Keeping the incoming archive and two comparable generations costs about 55.9 MB logical, before filesystem overhead and application headroom. For this candidate allow at least 64 MiB of disk for that layout, plus application-specific workspace. Measure on device before setting a release admission threshold.

For arbitrary packages, preflight incoming archive + retained generation + staged payloads + separately bounded staged index and filesystem reserve. Roll back on cancellation, ENOSPC, bad hash, native validation failure or stale revision. Budget memory for the bounded manifest, parsed IDs and metadata index, directory, and one member/decoder at a time. For this workload budget an initial 64 MiB transient import target and profile the actual Swift implementation. A near-limit manifest can require several times its serialized size for strings, decoding and dictionaries. Stream or file-map the ZIP and stage index records incrementally for large inputs. Holding multiple whole archives in Swift Data would add up to 256 MiB per copy. These Mac results measure Builder and a staging model. Peak Player RSS, disk usage, indexing latency, cancellation and phone playback require separate device verification.

## Generate and check

Keep DB, reports, outputs and sources outside the checkout. Back up the working database with SQLite's backup facility. Use the existing collection database and its assigned IDs. A sync without snapshots retains active provider evidence and also works with an empty provider catalog. Supply snapshots to refresh the evidence set. For uncredited sources, pass documented collection-wide defaults explicitly. Existing item-specific provenance wins.

```sh
cirrus catalog sync "$db" "$music"
cirrus build-v2 --source "$origin" --rights "$usage" --previous "$old" \
  "$db" "$music" "$collection" "$revision" "$new" > "$private_report"
cirrus validate "$new"
cirrus inspect "$new"
cirrus inspect --playlists "$new"
cirrus compare "$old" "$new"
cirrus validate-update "$old" "$new"
```

For the first edition omit `--previous`. Supply it for subsequent revisions so provisional games retain identity through enrichment. A changed source path/hash requires resync and curation. A missing music item, stale explicit release or conflicting prior game assignment stops publication. Explicit omissions persist and the report identifies each supplied omitted source. A package produced with omissions needs review before any claim of complete coverage. V1 generation remains `cirrus build`. Authored manifests select either schema with `cirrus pack`.

## Public interoperability and regressions

All fixtures are original CC0 synthetic data. Reproduce them with `python3 examples/generate.py`. The console profiles here test structural compatibility, with separate signal and seek regressions in the Player. [Generator](../examples/generate.py) · [Player timing and seeking](https://github.com/millerx/cirrusretro-ios/blob/c5ee7e1d9df811ddbad47b2e2a75044bf8cc1829/docs/media-seeking.md)

| Fixture under examples/ | SHA-256 | Expected |
| --- | --- | --- |
| multi-nsf.cirruspack | `66d856b674dd5334cb6734049b205756212c4cdb403efa3c80bc3d2cb973bf8b` | Import v1 revision 1 and record the identity of track-2. |
| nes-v2.cirruspack | `c5e29ac8412fcdbd33397ab32683d967adf942eab472ca7a603406806a405825` | Migrate the same collection to revision 2. Verify the retained track identity. All 16 native rows accessible. |
| invalid-required-v2.cirruspack | `f3ddf373330c383c85803489158dfe454058e3c4df2fdedf9f686a2464befb14` | Correct checksums, unsupported mandatory RATE. Reject before committing. |
| single-vgm.cirruspack | `5f686234a1bbca30f5c04f8397abefa148e2d281b27d1df306dc864b7ea8c8b2` | Continue importing the v1 separate-file soundtrack. |

1. For each NSFe study assert default listening order **2, 1, 2**, four unique library rows, omitted native 3 accessible, and marked effect 4 accessible by explicit selection. Selecting native 2 always requests decoder index 1. Check attributed titles and roles, repeated positions, shuffle, repeat and manual selections across updates.
2. Check unknown, native negative default, zero, and explicit positive timing independently for body and fade. In the NSFe fixture track 1 has zero body and fade. Track 2 uses a default body with 500 ms fade. Track 3 uses a 1,200 ms body and default fade. Reject conflicting package/native timing even if values agree. Seek forwards while playing, rewind paused, seek to fade/end, resume and compare with sequential rendering. Handle empty endpoints and stale seek completions.
3. Exercise legacy marker restrictions, NSF flat/banked storage, flat NSFe beyond the initial window and nonzero BANK, both expansion profiles and runtime error paths. Reject invalid masks/combinations, all-zero or late BANK, mandatory extensions, malformed lists/text, conflicting identities, swapped native indices, reused retired IDs, bad checksums and envelope/aggregate limit violations. Exercise the established SPC and VGM profiles and v1 limits.
4. Reimport an identical revision. Reject a conflicting same revision, downgrade, failed migration and ambiguous reuse. Interrupt staging, exhaust disk, relaunch during and after pointer replacement, and verify old media, identities, preferences and listening order remain consistent. Exercise a synthetic 716-file/20,834-subsong import under memory and storage pressure.
5. Keep known decoder errors visible independently of structural import. Player found 145 full-plan failures across seven files, one authored selection ending roughly 1.3 seconds early, and two additional raw errors beyond authored endpoints. The six original compatibility cases were resolved. Physical listening, fidelity and final B6D collection acceptance remain separate milestones. [Pinned limitations by payload and index](https://github.com/millerx/cirrusretro-ios/blob/c5ee7e1d9df811ddbad47b2e2a75044bf8cc1829/docs/nes-playback-issues-0.5.5.md)
