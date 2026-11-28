# Cirruspack v1

A collection is one ZIP containing a UTF-8 manifest at `manifest.json` and the native music files that it inventories. The manifest combines the inventory and catalog so an importer can validate the complete collection before updating its library. The CLI command `cirrus inspect PACK` emits that manifest as JSON after validating the archive.

## Metadata and identity

The [JSON Schema](../schema/manifest-v1.json) defines the field names, types and required structure. All keys are case-sensitive and unique within each object. Reject unknown fields, nulls, malformed UTF-8 and unsupported schema versions. Write integers in decimal without a fraction or exponent. Text fields are nonblank and limited to 256 Unicode code points.

| Field | Meaning |
| --- | --- |
| `schema_version` | Integer 1. Changing required structure, interpretation or supported payload profiles requires a new contract version. |
| `collection_id`, `revision` | Curator-assigned collection namespace and positive revision (maximum 2147483647). Increment revision when distributing a changed collection. The Builder release number evolves independently. |
| `games[]` | Each game has an opaque `id`, a display `title`, a `release_region` and ordered `soundtracks`. |
| `soundtracks[]` | Each has an `id`, a display `title` and ordered `tracks`. Array order supplies display order. |
| `tracks[]` | Each has an `id`, a display `title`, a payload `file` path and a **one-based** subsong `index`. Several tracks can select the same payload. SPC and VGM always use index 1. NSF may select any subsong up to its header count. |
| `files[]` | One record per payload. Fields are `path`, lowercase hexadecimal `sha256` over the exact payload bytes, `source_region`, `source` (origin and attribution) and `rights` (license or usage basis). Every record must be referenced. |

Use stable author-assigned ASCII identifiers matching `[a-z][a-z0-9-]{0,63}`. All game, soundtrack and track IDs share one namespace within a collection. Persist identity as the pair (collection ID, entity ID). Preserve IDs across title corrections, reordering, reparenting, filename changes and new payload hashes. Never recycle a retired ID for another entity. Independent curators must coordinate a namespace before combining revisions. A checksum verifies content integrity and cannot establish authorship or ownership.

Each region is an uppercase two-letter territory code, `world` or `unknown`. A US release can reference a rip from a different territory. Curators supply titles, release assignment and source statements. The format does not infer a release region from a filename. B1 carries no duration, loop/fade overrides or structured composer credits. Consumers treat their absence as unknown. Player preferences and listening history remain local.

## ZIP envelope

Use a single-disk classic ZIP with stored regular-file entries. Store mode bounds expansion at 1:1 and makes small fixtures byte-reproducible across compression libraries. Only the UTF-8 and data-descriptor flag bits may be set. The archive ends at its 22-byte end-of-central-directory record with no archive comment. The archive starts with contiguous local file records followed immediately by the central directory. Local names, flags, methods, versions, timestamps, sizes and CRCs must agree with the directory. When using data descriptors, local CRC and size placeholders may be zero, and the descriptor must carry the actual values. ZIP64 records and ZIP64 extra fields are unsupported. Central directory size is at most 128 KiB. Archive size and sum of member sizes are each at most 32 MiB. At most 256 members are allowed, including the manifest (at most 1 MiB). Each music member is at most 8 MiB.

The only permitted payload names match `^music/[a-z][a-z0-9-]{0,63}\.(nsf|spc|vgm)$`. Require exactly one central-directory entry per name and exact equality between the inventory and payload names. Reject directories, links, absolute paths, backslashes, traversal, encrypted entries, compressed entries and extra files. Read by central-directory name without extracting to user-supplied paths. Verify ZIP integrity, actual size, SHA-256, header and subsong references before committing an import. Treat metadata as untrusted display text.

## Music profiles

The extension selects the profile. Readers must also inspect the bytes. The reference Player capability baseline is [Player revision ed9d9c5](https://github.com/millerx/cirrusretro-ios/blob/ed9d9c511eec853b079a5b5edb00ff4b0d3f20d7/docs/milestone-3a.md).

* NSF accepts raw v1 with base NES APU, valid starting track and ROM load/init/play addresses at or above 0x8000. Flat programs must fit from the load address to 0xffff. Banked programs including the initial page offset must fit 256 4-KiB banks. The 24-bit declared length, when nonzero, must fit the input. File limit is 1 MiB plus the 128-byte header.
* SPC accepts raw v0.30 snapshots with the standard signature and ID666 marker 0x1a or 0x1b, at least 0x10180 bytes.
* VGM v1 collections accept a conservative subset of the Player's Sega support. Use raw VGM 1.00 with an exact EOF offset, a 64-byte header and a 3.0–4.1 MHz SN76489. Header bytes 0x10–0x3f must be zero except the total-samples field at 0x18–0x1b. Allowed commands are PSG/stereo writes (50/4f hex), standard waits (61/62/63 and 70–7f hex) and a final END (66 hex). Require positive elapsed time. As in the Player, the command budget starts at 1024, consumes one per command and regains eight per waited sample, capped at 1024. Extended chips, YM2612, loops, tags, PCM banks and VGZ are outside this first interchange profile.

Validation checks structural compatibility. The consumer still enforces decoder and execution budgets when playing untrusted native music.

## Reference collections

The [generator](../examples/generate.py) and its two archives contain original synthetic silent studies dedicated to the public domain under CC0-1.0. The NSF fixture selects two subsongs in one file. The VGM fixture selects two separate files. The generator sorts members, fixes timestamps and permissions, and emits stable JSON. Run it twice and compare the archives byte for byte.
