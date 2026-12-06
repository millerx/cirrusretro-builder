# Private NES curation

Keep a separate SQLite working database per collection. Back it up with the CLI closed. The database holds private paths, release evidence, matching decisions and stable local identities. Keep the database, its SQLite sidecar files, provider snapshots and music in private storage outside the public repository. A new database is created with owner-only file mode where the OS supports it.

```sh
cirrus catalog sync DB MUSIC_DIRECTORY SNAPSHOT [SNAPSHOT...]
cirrus catalog report DB
cirrus catalog choose DB ITEM GAME
cirrus catalog label DB ITEM INDEX "Track title"
cirrus catalog credit DB ITEM JP "Source and attribution" "Rights or usage basis"
cirrus catalog omit DB ITEM
cirrus catalog auto DB ITEM
cirrus catalog revise DB OLD_ITEM NEW_ITEM
```

**Sync.** Each invocation supplies the complete current input directory and one content-addressed cache file per provider/source namespace. Use the paths printed by the provider commands. Sync atomically replaces current paths and active release evidence. A failed scan or invalid cache rolls back the refresh. Omitted snapshots retire their release claims until reintroduced. Rows retain provider identity, original title, terms, source date and source hash. Reimport a refreshed snapshot with the same provider, source credit and row key to update a game without changing its ID. Keep the source credit stable as part of the namespace.

**Matching.** The JSON report lists active games and persistent music items. A unique confirmed US retail NES release can match an inspected NSF or NSFe embedded game tag after case folding to lowercase and whitespace normalization. Multiple viable same-title US rows remain ambiguous unless a curator selects a record. Excluded No-Intro variants stay visible as evidence and require review when they are the only US listings. An independent same-title curator and No-Intro candidate can describe distinct releases. The title alone cannot link those rows. A World candidate is shown when no US rows share the title. If no such evidence matches, the report can suggest US titles that differ in punctuation, spacing or article order. Suggested titles require an explicit choice, even when there is only one suggestion. Confirm US distribution through attributable curator evidence before selection for a US collection. Music filenames, ROM hashes, album titles and source regions supply no automatic release evidence. Other formats remain visible for later console support. Inspect the candidate game IDs, original records and terms before using choose. Choosing a particular active record explicitly permits an exception to automatic eligibility. A retired manual target is reported as stale.

**Persistent decisions.** The report gives the numeric ITEM and GAME arguments. Labels use one-based native subsong indices. Choose survives scans, renames and provider-title edits. Omit suppresses an item, and auto clears an exception or omission and recomputes eligibility. Credit records the rip's territory and payload rights independently of the game's territory and provider's metadata terms. Missing source files remain in the catalog with their selections intact.

**Duplicates and revisions.** Multiple paths with the same exact SHA-256 share one music item and track identities. A changed hash starts as a separate item. To approve a replacement, remove the old version from the input directory, sync the directory with the selected release snapshots, then use revise with the missing old item's ID and the present new item's ID. Confirm that each subsong still represents the same track in the same order. Format, v1 eligibility and track count must agree, and the new item must have no explicit curation. The old identity, titles, credits and manual choice follow the replacement. Historical hashes are retained and a superseded file cannot reactivate itself. Allocate a separate item when the track layout changes. IDs are scoped to the lifetime of this database. Copy or restore the database when moving a collection.

**Storage.** Working schema 2 uses SQLite transactions and parameterized SQL through the pinned go-sqlite3 driver from ncruces. The driver embeds SQLite and supports the existing standalone CGO-disabled targets. Database creation checks SQLite's application ID, schema version and existing tables. Future migrations must preserve assigned IDs and existing decisions. The migration from schema 1 preserves assigned IDs and existing decisions. The report marks inspected NSFe and extended NSF as `inventory_only`. Their native metadata remains available through the inventory report and manual corrections persist in the catalog. The portable package contract continues to use ZIP and JSON.
