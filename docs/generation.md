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

## Build an artwork revision with Builder 0.6.1

Use a validated v2 or v3 predecessor as a read-only snapshot of the curated identities, titles and exact music. Verify that the mapping belongs to that collection and snapshot. This path needs no catalog writes, staging directory, network or extraction. It increments the revision by one, checks the whole update and publishes to a fresh destination. Keep the original and a separate rollback copy. For an initial authored v3 package, including one without artwork, use `cirrus pack MANIFEST DIR OUTPUT` with the [v3 contract](cirruspack-v3.md). For new personal NES music use the existing catalog workflow to prepare the music snapshot before applying artwork.

```sh
cirrus build-v3 --resources resources/artwork \
  --mapping resources/artwork/mappings/fixture.txt \
  examples/nes-v2.cirruspack "$private_dir/study.cirruspack" > "$private_dir/report.json"
cirrus validate "$private_dir/study.cirruspack"
cirrus inspect "$private_dir/study.cirruspack"
cirrus compare examples/nes-v2.cirruspack "$private_dir/study.cirruspack"
cirrus validate-update examples/nes-v2.cirruspack "$private_dir/study.cirruspack"
```

The default resource root is `resources/artwork`. The console selects `consoles/<console>/image.json` and its relative image path. This command expects a console resource. To add just the photo, omit the mapping. Existing v3 game references are then preserved. A supplied mapping replaces previous references in full. Use personal files only in an owner-private location, such as the ignored `resources/artwork/local/`. Do not publish mappings, personal reports or generated packages. Follow the [rights review](../resources/artwork/ATTRIBUTION.md).

- `--mapping FILE` takes a literal allowed HTTPS prefix on line one and headerless CSV pairs of music path or title and filename thereafter. A blank filename provides no evidence. A key starting with `music/` must exactly match an inventoried member. Resolve via the existing track → soundtrack → game relationship. Other keys match exact game titles and supplied aliases first, then lowercase, folded whitespace and trailing “, The”, “, An” or “, A” moved to the front. Preserve punctuation and edition qualifiers. Never infer a release from a cover name or row number.
- `--aliases FILE` accepts headerless CSV triples of collection ID, stable game ID and curator-confirmed regional title. Use existing confirmed alternate titles here. Provider suggestions and unconfirmed soundtrack labels do not establish equivalence.
- `--overrides FILE` accepts the same first two columns and a filename, or an empty third column to suppress a match. Preserve this file across builds. Unknown IDs, duplicate overrides, unsafe references and invalid rows fail the build. Each input is bounded to 1 MiB, each CSV to 8,192 rows and each field to 1,024 UTF-8 bytes.
- Identical choices coalesce. A title pointing to multiple IDs is reported as an ambiguous key and contributes no choice. Conflicting filenames for a game leave that game ambiguous unless overridden. The JSON report lists matched and total counts, blanks, unknown and ambiguous keys, unmatched game IDs and unresolved conflicting IDs. All games retain their music. Coverage counts references only. It makes no claim about remote availability.

### Private track-open references

The original Zophar mapping defaults to offline-only. Explicitly select the [track-open profile](cirruspack-v3.md#zophar-track-open) only for the verified owner NES mapping. The first line is the exact Zophar base. Every row including blanks must use an existing, unambiguous music member path. Titles, aliases, overrides, indexes and alternate hosts are excluded from this mode. An empty filename contributes no assignment. Conflicts remain unmapped. A supplied mapping fully replaces the predecessor's provider. No live checks occur.

```sh
umask 077
cirrus build-v3 --track-open --mapping "$private_dir/nes-zophar.txt" \
  "$old" "$new" > "$private_dir/track-open.json"
cirrus validate-update "$old" "$new"
cirrus compare "$old" "$new"
```

Keep the source mapping and its checksum privately. Compare each resulting game assignment with the owner file. Keep the accepted package. Player 0.5.11 build 30 supports the existing bindings without a package revision for remote JPEG comments.

### Libretro on-demand references

Use the [saved per-console index](artwork-providers.md#measure-coverage-locally) and the same content-addressed No-Intro snapshot as match-boxart. Supply the actual retrieval date. The following example uses the December 31 index.

```sh
umask 077
cirrus build-v3 --libretro-index "$private_dir/nes.html" --as-of 2026-12-31 \
  --no-intro "$snapshot" --overrides "$private_dir/overrides.csv" \
  "$old" "$new" > "$private_dir/build-report.json"
cirrus validate-update "$old" "$new"
cirrus compare "$old" "$new"
```

Omit --overrides if unnecessary. For SNES and Genesis use the correct console index and omit --no-intro. The index replaces all prior game references, including historical offline mappings. It cannot be combined with --mapping. Builder recomputes the matching against the predecessor and saved inputs. It never imports locations from a report or probes the service. A matching row yields the raw indexed filename on the stable game record. Unknown, ambiguous, unsupported and review-only entries omit the cover. No matches means no box_art object.

The optional --aliases and --overrides files use the triples above. Nonempty overrides must be exact raw filenames present in the selected index and valid for the Libretro profile. Quote CSV fields containing commas. Overrides represent deliberate curation and can differ from the automatic coverage report. Inspect overridden_game_ids, review_game_ids, ambiguous_game_ids and unmatched_game_ids privately. Only the synthetic examples are public. [Player handoff](artwork-player.md)
