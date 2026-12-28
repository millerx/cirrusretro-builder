# Generate and compare private packages

## Permanent personal collection names

Use one permanent collection identifier per console for the personal library.

| Console | Collection identifier | Player display name | Transfer filename |
| --- | --- | --- | --- |
| NES | `nes` | Nintendo Entertainment System | `nes.cirruspack` |
| SNES | `snes` | Super Nintendo Entertainment System | `snes.cirruspack` |
| Genesis | `genesis` | Sega Genesis | `genesis.cirruspack` |

These are personal collection conventions. The Player owns the display labels and the package stores the collection identifier. The SNES and Genesis entries reserve names for future collections.

Start each permanent collection at revision 1. For each later publication, keep its collection identifier, console and retained entity IDs, increment the revision, and validate the update against its immediate predecessor. Keep revisioned archives in the private workspace and stage the current transfer under the filename above. See the [v2 generation workflow](b6c-handoff.md#generate-and-check).

The NES pilot replacement is a one-time change of collection identity. Keep the pilot package as a private rollback copy until the new collection has been accepted on the iPhone. Collection-scoped listening state starts fresh when the pilot is removed and the permanent collection is imported.

## Build a NES-US catalog revision

Use the [curation workflow](curation.md) to sync source files and provider evidence. Inspect the report, resolve ambiguous items you intend to include, and set the rip's attribution, rights and source region with `catalog credit`. Supply per-track titles with `catalog label` where known. Use a stable collection ID and choose the revision explicitly.

```sh
cirrus build /private/work.sqlite /private/music personal-nes-us 1 /private/rev1.cirruspack
cirrus validate /private/rev1.cirruspack
cirrus inspect /private/rev1.cirruspack
```

Build selects supported v1 NSF payloads for matched and manually chosen US NES releases. Inventory-only NSF and NSFe candidates are reported under `outside-v1-profile`. It prints the number of games, files and tracks generated plus skipped item counts by reason. Unmatched, ambiguous, omitted and out-of-scope records stay in the working catalog. Stale explicit selections, missing selected US inputs, missing rights or changed bytes stop the build. To retire an item from a collection, explicitly omit it. Re-sync after renaming a source file or its duplicate copies.

One selected native NSF supplies one soundtrack, with one track per subsong in native order. The first cataloged path in lexical order supplies the exact bytes. The database's persistent game and music IDs determine archive IDs and member names. A title correction, file rename or approved same-layout replacement keeps the assigned IDs. Unlabeled subsongs display as Track 1, Track 2 and so on. Keep the working database across revisions. A newly initialized database can assign different identities.

The manifest carries the release territory, separate source territory, attribution and usage basis. Provider snapshots and their evidence records remain private in the working catalog. Check the terms of any metadata you intend to distribute. A v1 package has no structured release-provider or licensing extension. Curate rights-compatible display metadata before sharing.

## Pack an authored v1 manifest

For any supported NSF, SPC or raw VGM profile, assemble the manifest and inventoried payloads in a private source directory. Each file path in the manifest is relative to that directory and each SHA-256 covers the original bytes.

```sh
cirrus pack /private/input/manifest.json /private/input /private/study.cirruspack
```

The writer canonicalizes the JSON representation and file inventory order, preserves game/soundtrack/track display order, sorts ZIP members, and fixes mode, timestamp and storage method. Identical input metadata, revision and music produce byte-identical packages. The writer checks actual hashes, v1 bounds and source-root containment. It validates the entire staged archive before publishing to a fresh output name. Publication uses a private temporary file and an atomic hard link in the destination directory. Choose a local hard-link-capable filesystem and a separate output filename for each revision. Private package files have owner-only mode on POSIX.

## Compare and validate a revision

```sh
cirrus compare /private/rev1.cirruspack /private/rev2.cirruspack
cirrus validate-update /private/rev1.cirruspack /private/rev2.cirruspack
```

Compare authenticates both archives in the same collection namespace. Its ordered JSON changes identify additions, removals and edits to game, soundtrack and track IDs or payload paths. Before/after values include parent and display position, track mapping, hashes, credits and rights. Compare can diagnose conflicting content at the same revision. Validate-update additionally requires an increasing revision and rejects a surviving ID that changes entity kind.

During a pairwise check the validator reuses a native track count only for the same format and verified SHA-256 within that invocation. Both ZIP envelopes, every payload CRC and hash, and both complete track mappings are checked. A two-revision comparison cannot determine semantic identity for a repurposed ID of the same kind or detect reuse across missing history. Curators retain retired IDs and prior revisions for that purpose.

The existing v1 limits include 255 payloads, 8 MiB per payload, 1 MiB for the manifest and 32 MiB for the entire archive. Large collections need separate, deliberately maintained collection namespaces. The Builder does not split or silently truncate an oversized pack.
