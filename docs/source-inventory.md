# NES source inventory and collection feasibility

Builder 0.5.1 adds an offline, read-only inventory for NSF and NSFe. It reads local files as data and leaves the original bytes in place. The existing `scan` command remains the input to v1 curation and validation. Use `inventory` first to judge coverage and identify sources that need review.

## Private workspace

On macOS, the collection root is `$HOME/Library/Application Support/Cirrus Retro Builder/nes-us`. Keep the whole tree outside the checkout, its worktrees and any shared or cloud-synced location. On another OS, choose an equivalent private local root.

| Directory | Contents |
| --- | --- |
| `sources/` | Lawfully supplied, unpacked original music files. Use source and snapshot subdirectories to retain provenance. |
| `archives/` | Original source archives if lawfully acquired. Keep compressed originals apart from the scan input tree. |
| `provenance/` | Provider, source URL, access/snapshot date, exact digest, original filename, ripper/tagger credits and documented payload usage basis. |
| `provider-cache/` | Private metadata exports and normalized snapshots. |
| `catalog/`, `backups/` | Persistent working database and its backups. Retain prior identities and back up with the CLI closed. |
| `reports/`, `packages/` | Local inventory reports and separately generated personal packages. |

The workspace was created with owner-only directory permissions. It starts without a catalog or soundtrack collection. Preserve existing collections and catalog identities if bringing them into this workflow.

```sh
umask 077
collection="$HOME/Library/Application Support/Cirrus Retro Builder/nes-us"
report="$(mktemp "$collection/reports/inventory.XXXXXXXX")"
cirrus inventory "$collection/sources" > "$report"
```

The concise summary goes to stderr. Stdout contains newline-delimited JSON in lexical walk order, one `kind: "file"` record per non-directory entry. A successful run ends with a `kind: "summary"` record and `inventory_version: 1`. Malformed data, unsupported profiles, archives and skipped files appear in the report. Filesystem and output errors exit 1. Check the exit status and final summary before using the report. Run against a settled directory tree. Paths and embedded credits may disclose private collection details.

## Interpreting an inventory

- File detection uses signatures. `bytes` and total storage count logical regular-file bytes, including duplicates, unrecognized files and unsupported containers. Symlinks and special entries are skipped. Recognized archives are counted as files. The inventory never extracts them. SPC and raw VGM signatures are recognized for orientation.
- NSF metadata comes from its legacy header. NSFe metadata comes from `auth`, `tlbl`, `taut`, `time`, `fade`, `plst` and `psfx`. Artist and per-track author are the embedded credit fields. Verify composer roles, diverging credits, names and placeholder text during curation. Invalid UTF-8, embedded controls and common placeholders preserve ambiguous source bytes as base64. Missing fields identify gaps in the embedded metadata. Game release eligibility, rip origin and granted rights require separate evidence.
- Every index in the report is one-based. The exact file digest and native subsong index identify a track. Playlist position is the array position in `playlist_native_indices`. A playlist can repeat, omit or reorder native indices. The optional sound-effect list also references native indices. An empty list is distinguishable from an absent chunk. Timing and fades belong to native tracks. Zero is explicit, negative values request a player default and omitted values carry no supplied value. The report makes no duration or fade assumptions.
- The expansion mask and named chips describe declared hardware, including VRC6, VRC7, FDS, MMC5, Namco 163, Sunsoft 5B and VT02+. NSFe can identify a YM2413 substitution declared by its `VRC7` chunk. Region flags are the NSF header or NSFe INFO audio mode. The report lists uninspected chunks such as `regn` and `mixe` for follow-up.
- Unknown required chunks, NSF2 or appended NSF2 extensions, reserved flags and files exceeding inspection limits are exposed as unsupported variants. A record can contain readable metadata from an unsupported file. The inspection bounds are 8 MiB per file, 4,096 NSFe chunks, 4,096 bytes per decoded text field and 65,536 entries per playlist or sound-effect list. Structural checks cover required chunk order, lengths, repeated chunk IDs, indices and memory bounds. NSFe permits ignored data in or after its end chunk, which the report flags. Audio code is never executed. [NESdev NSF](https://www.nesdev.org/wiki/NSF) · [NSFe](https://www.nesdev.org/wiki/NSFe) · [NSF2](https://www.nesdev.org/wiki/NSF2)
- Exact SHA-256 and `duplicate_of` cover complete, bounded NSF and NSFe inputs, including malformed files. For two inspected files in different formats, `equivalent_program_to` points to a prior candidate with the same program bytes, load/init/play addresses, bank mode and map, declared NTSC/PAL periods, region flags, expansion mask and native subsong count. The shared program digest identifies all candidates in a group. Metadata, starts and play order can differ. Special playback chunks and unknown chunks with potential playback implications suppress matching. Periods are compared as declared and the digest is a curation clue. Keep original files and verify track correspondence before reusing identities.

## Capacity and subsequent milestones

The ending record tallies exact-deduplicated inspected bytes, files and native subsongs by format. Use those figures to plan private native-source storage. The v1 payload profile flag is based on the existing validator. The v1 estimate includes only inspected NSF files that pass that profile and deduplicates them by exact digest. It gives a lower bound from the payload bytes and member count, followed by a lexical batching estimate that reserves the full 1 MiB manifest budget and room for classic stored ZIP headers. Each batch stays within 255 payloads and the 32 MiB archive budget. An actual manifest can exhaust its own limit sooner, particularly for many subsongs or long credits. The estimate does not model title-based grouping, pick eligible releases, or establish playback compatibility. For scale, 600 unique eligible NSF files would require at least three v1 collections by member count alone. [Cirruspack v1](cirruspack-v1.md)

A broad commercial NES-US collection looks technically feasible but remains unmeasured. The public catalogs overlap, cover more than US commercial releases and mix variants, so archive-wide listing counts cannot establish US coverage, overlap, storage, expansion requirements or v1 eligibility. No lawful commercial source subset was available for local inventory during B6A. The next input is a small rights-cleared pilot, with a manually obtained DAT-o-MATIC snapshot for release matching and separate rip provenance. B6B can use it to measure match coverage, credits, variants, duplicates, expansion exclusions and actual manifest sizing before setting a collection target.

Native NSFe is approved as a future objective. A v2 proposal should define native index versus display order, playlist repetitions and omissions, sound-effect availability, optional/default/zero timing, embedded versus curated credits, required chunks and expansion capabilities, and stability when the presentation changes. Size a future capacity policy against actual payload and manifest measurements. Agree on limits, profiles and migration at the cross-project gate before enabling native packaging or playback.

The source assessment and terms are recorded in the [provider guide](providers.md). Public verification uses original synthetic silent NSF and NSFe programs built from test code, with deliberately malformed and unsupported variants. The synthetic inputs are dedicated to the public domain under CC0-1.0.
