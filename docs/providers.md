# Local metadata providers

Builder 0.3.0 imports release evidence only when the curator runs a provider command. Each command reads one local file. No account, credentials, network client or provider subscription is involved. Save inputs and caches in a private directory outside the repository.

## No-Intro NES DAT

Use DAT-o-MATIC’s documented standard export for Nintendo - Nintendo Entertainment System (Headered or Headerless). Supply the date of the source snapshot as YYYY-MM-DD. The CLI prints the resulting cache path.

```sh
cirrus provider no-intro /private/nes.dat 2026-01-30 /private/cache
```

The adapter retains all release names, including regional variants, revisions, prototypes, and unlicensed releases. It recognizes an explicit USA token in single- and multi-territory tags. An unqualified USA entry is a candidate for review. Language tags preserve candidate status. Revisions, prereleases, unlicensed and other flagged variants are excluded from automatic eligibility. A World listing needs independent evidence of US availability. Add a confirmed US retail claim through the curator adapter with its separate evidence and terms.

A provider ID, or the full DAT name when the ID is absent, identifies one record within this provider. Changes to a name-based key need reconciliation. ROM hashes identify the ROM images represented by the export. Music payload matching uses separate hashes. For the B6B export and source-status record, see the [pilot report](b6b-pilot.md#release-evidence).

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

Each immutable JSON snapshot records the provider, NES platform, source credit, supplied source date, terms, input SHA-256 and ordered release records. The cache filename hashes the normalized snapshot, including its provenance. Repeating an import reuses an identical cache file. A changed source produces another snapshot, so curators can pin the evidence behind a decision. Imports accept UTF-8 files up to 32 MiB and at most 50,000 release rows. Atomic publication uses hard links within a single local cache directory. Use a filesystem that supports hard links. Refresh explicitly with a newly obtained source file and its date.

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

## B6A NES music source assessment, 2026-11-30

This assessment used public indexes, published policies and project or maintainer notes. Reachability refers to the owner's Mac on its corporate guest network. No music archives or ROMs were acquired. No source yielded an established usage basis for a commercial-rip pilot.

| Source | Coverage, availability and organization | Metadata, attribution and terms |
| --- | --- | --- |
| JoshW NSF archive | Reachable. Alphabetical directories contain per-title 7z archives with visible sizes and modification dates. The sampled index mixes NES title variants and game regions. Maintainer-community notes describe optional M3U sidecars. Current US coverage and exact contents remain unmeasured. | Filenames offer title, date, companies and platform leads. Record archive URL and entry identity, and credit known rippers and taggers from local evidence. The published crawler policy disallows crawling. A general music usage grant was not located. [Archive index](https://nsf.joshw.info/) · [Crawler policy](https://nsf.joshw.info/robots.txt) · [NESdev discussion](https://forums.nesdev.org/viewtopic.php?p=311034) |
| Zophar's Domain | Reachable. At review time, the mixed-region NES catalog displayed 1,968 game entries and 46,296 tracks across ten pages. It lists original music archive links and rendered tracks by game. Duplicates, alternate editions and unofficial sets are visible. | Game pages provide titles, companies and sometimes track/browse timing and sound-effect distinctions. Labels may be generic and durations refer to the site's renders. Preserve separate original rip credits where available. The site's legal page supplies operator/contact information. It does not establish rights to the hosted music or a bulk access grant. [NES catalog](https://www.zophar.net/music/nintendo-nes-nsf) · [Example entry](https://www.zophar.net/music/nintendo-nes-nsf/1942) · [Legal page](https://www.zophar.net/legal.html) |
| MrNorbert1994 NSF/NSFe | The maintainer's archive site timed out. Project posts describe a mixed-region NSF collection and RAR distribution with an NSFe folder. A 2022 community report describes a historical copy with over 1,600 NSFEs. Current archive availability, counts and layouts remain unverified. | The maintainer describes emphasis on alternate and Japanese rips and PCM/SFX. Scope, consistency of NSFe tags and ripper/tagger attributions need a rights-cleared sample. No archive-wide usage rights or bulk permission were verified. [Maintainer's NESdev post](https://forums.nesdev.org/viewtopic.php?start=15&t=7814) · [NSFe discussion](https://forums.nesdev.org/viewtopic.php?p=311034) |
| Slick Productions / Disch | Reachable via the Zophar-hosted index. A historical, hand-tagged NSFe collection organized by game with individual links. It includes multiple regions, expansions and original arrangements, with a narrower scope than the broader indexes. | The index names artist, copyright, ripper and tagger separately, with some unknown credits. Preserve these roles and cite the selected set. No blanket usage or automated access grant was located. [Disch index](https://disch.zophar.net/nsfe.php) |
| No-Intro DAT-o-MATIC | Reachable. The normal manual NES DAT export provides ROM release names, revision and territory evidence. Use the existing adapter with one dated export. A ROM digest identifies the ROM represented in the DAT. | Retain No-Intro attribution, source date and terms as provenance. The Data Usage License permits lawful reuse of data the operator controls and does not require attribution. Third-party rights remain reserved. The license supplies no music rights. [License](https://datomatic.no-intro.org/terms.html) · [Export guide](https://wiki.no-intro.org/index.php?title=Database_Navigation_Guide) |
| VGMPF | Reachable. Game, composer and song pages provide selective NES research and distinguish region-specific music. Useful for checking individual credits and titles. | Cite the page and its underlying evidence. The recording policy addresses the site's own submissions and permissions. A reusable bulk metadata or music grant was not established. [Song rules](https://www.vgmpf.com/Wiki/index.php/Editing_Rules%3A_Songs) · [Recording rules](https://www.vgmpf.com/Wiki/index.php?title=Editing_Rules%3A_Recordings) |
| VGMRips | The current site was reachable. The legacy wiki endpoint returned HTTP 410. The catalog includes NES APU VGM logs organized as game packs. | Listings give platform, track and pack-author evidence useful for title corroboration. Keep the composer and pack author distinct. A VGM log supplies no native NSF subsong mapping. Bulk access and music usage rights were not established. [Current catalog](https://new.vgmrips.net/) · [Example NES entry](https://vgmrips.net/packs/pack/1942-nes) |

MusicBrainz remains a secondary source for commercial album credits, subject to the field-specific license and release distinctions above. A listed game, archive download, credited ripper or original game's publisher provides evidence about the source. A lawful pilot requires permission or another documented usage basis for the particular payload plus compliance with provider access terms.
