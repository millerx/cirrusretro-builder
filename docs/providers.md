# Local metadata providers

Builder 0.3.0 imports release evidence only when the curator runs a provider command. Each command reads one local file. No account, credentials, network client or provider subscription is involved. Save inputs and caches in a private directory outside the repository.

## No-Intro NES DAT

Use DAT-o-MATIC's normal manual export for Nintendo - Nintendo Entertainment System (Headered or Headerless). Supply the date of the source snapshot as YYYY-MM-DD. The CLI prints the resulting cache path.

```sh
cirrus provider no-intro /private/nes.dat 2026-01-30 /private/cache
```

The XML adapter reads game and machine names and optional provider IDs. It retains the original release name, extracts the title and recognizes an explicit USA token including multi-territory lists. An unqualified USA entry is a candidate for review. Additional trailing annotations conservatively exclude revisions, prototypes, unofficial releases and other variants until a curator checks them. World alone supplies insufficient evidence for this USA import. Different revisions may yield the same display title. A provider ID, or the full DAT name when the ID is absent, identifies one record within this provider. Changes to a name-based key need reconciliation. ROM hashes identify ROM images and cannot match a native music payload.

## Curator NES release table

Import individually verified release claims with their evidence credit and usage basis. Use stable row keys across updates to the same source. Share one identifier namespace per curator source. Split different sources into separate files.

```sh
cirrus provider curator /private/nes.csv 2026-01-30 /private/cache "Example curator" "Original research for private use"
```

The following rows are entirely synthetic.

```csv
key,title,region,status
imaginary-us,Imaginary Study,US,retail
imaginary-proto,Imaginary Study,US,excluded
```

Region accepts uppercase two-letter codes, world or unknown. Status accepts retail (confirmed eligibility), candidate (needs confirmation) and excluded (exception required). Neither region nor eligibility of a game establishes the origin or usage rights of its soundtrack.

## Cache and freshness

Each immutable JSON snapshot records the provider, NES platform, source credit, supplied source date, terms, input SHA-256 and ordered release records. The cache filename hashes the normalized snapshot, including its provenance. Repeating an import reuses an identical cache file. A changed source produces another snapshot, so curators can pin the evidence behind a decision. Imports accept UTF-8 files up to 32 MiB and at most 50,000 selected rows. Atomic publication uses hard links within a single local cache directory. Use a filesystem that supports hard links. Refresh explicitly with a newly obtained source file and its date.

## Source assessment, 2026-11-28

| Source | Coverage and access | Decision |
| --- | --- | --- |
| No-Intro DAT-o-MATIC | NES ROM release names, territories and revisions. The normal export workflow lets users select a system. Its Data Usage License permits reuse within the operator's authority and reserves third-party rights. | Import factual DAT metadata from a user-supplied export. Record attribution and terms. Omit ROMs, imagery and unrelated fields. [Terms](https://datomatic.no-intro.org/terms.html) · [Export guide](https://wiki.no-intro.org/index.php?title=Database_Navigation_Guide) |
| MusicBrainz | Album releases and artist credits can corroborate names. Album territory cannot establish a game's US NES release. Core database fields are CC0. Supplementary fields carry CC BY-NC-SA 3.0. The API requires an identifying user agent and normally limits an IP to one request per second. | Defer until matching soundtrack editions and selecting licensed fields is in scope. [Licensing](https://musicbrainz.org/doc/About/Data_License) · [Access limits](https://musicbrainz.org/doc/MusicBrainz_API/Rate_Limiting) |
| VGMPF | Game, song and composer pages include NES-specific research. Recording policies address showcase rights. A reusable bulk metadata grant was not established in this assessment. | Use as a research lead. No adapter or bundled records. [Coverage](https://www.vgmpf.com/Wiki/index.php?title=Main_Page) · [Recording rules](https://vgmpf.com/Wiki/index.php?title=Editing_Rules%3A_Recordings) |
| SNESmusic.org | SPC sets and SNES composer information. The site describes personal non-profit use and reserves rightsholder interests. | Outside NES release scope. No archive acquisition. [Site and rights notice](https://snesmusic.org/v2/) |
| VGMRips | Chip-music packs can suggest soundtrack metadata. The wiki presented an access challenge during research. Access and redistribution permission for an automated adapter remain unverified. | Defer automation. [Wiki](https://vgmrips.net/wiki/Main_Page) |
| VGMdb | Album and credit catalog. The official site returned HTTP 403 during this assessment. Album coverage would require reconciliation to game releases. | Defer automation pending documented permitted access and reuse. [VGMdb](https://vgmdb.net/about) |

The repository ships synthetic CI evidence. Coverage of an individual user's catalog depends on the selected snapshot. Third-party licenses, access terms and source freshness must be checked again before adding another adapter or redistributing provider data.
