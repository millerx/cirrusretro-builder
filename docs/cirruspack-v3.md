# Cirruspack v3

This document and the [closed JSON Schema](../schema/manifest-v3.json) define version 3. Apply all [v2 rules](cirruspack-v2.md), including its inherited v1 envelope, except for the explicit changes below. The manifest integer `schema_version` is 3. Reject unsupported versions. Builder 0.6.1 and collection revisions are independent of schema version. Readers of v1 and v2 continue using their own closed grammars, limits and playback semantics.

## Archive

A package still contains music for exactly one console. A package without any artwork is valid. Keep stored classic ZIP, validated directory before allocation, contiguous extents, local/central agreement, flags, regular members, duplicate and traversal rejection, exact CRC and SHA-256 checks. Keep both 256 MiB limits, the 512 KiB directory, 16 MiB manifest, 2,048 music files, 8 MiB per music member or smaller native limit, and all v2 aggregate catalog, selection and listening position limits.

The maximum member count is 2,050. Require exactly one manifest, every music member in `files` and **only** the optional member named by the root `console_image`. Never put an image in `files`. No directories, extra files or embedded game covers. Preflight under these outer ceilings and then apply the selected version's limits. All keys are case-sensitive. Reject unknown and duplicate keys, null, invalid UTF-8 and invalid values. Keep bounded array counting before materialization. A schema validator alone cannot enforce archive, native, cross-record and image constraints.

## Optional console_image

| Required field | Rule |
| --- | --- |
| path and media_type | Exactly `artwork/console.png` with `image/png` or `artwork/console.jpg` with `image/jpeg` |
| sha256 | Lowercase 64-digit hexadecimal SHA-256 of the complete encoded member |
| credit | Object with required v2 text labels `title`, `author`, `source`, `license`, `changes` and optional `license_url` |

Use the original title and author, source description or URL as inert text, selected license and modification statement (e.g. “None”). A license URI is one of `https://creativecommons.org/licenses/by-sa/3.0/` or `https://creativecommons.org/publicdomain/zero/1.0/`. Require the first URI for `CC BY-SA 3.0`. Show credits with the work and retain them on export. Follow [resource notices](../resources/artwork/ATTRIBUTION.md). Never interpret labels as web content or fetch a source URL.

Limit encoded console bytes to 12 MiB. Before pixel allocation require positive dimensions, at most 6,000 on either axis and at most 17,000,000 pixels using checked arithmetic. These bounds accommodate the three originals, including the 5,560 × 3,020 NES PNG. Allow a single still image. Verify type, header, entire decode and exact end. Reject bytes after IEND or EOI.

- PNG uses non-interlaced 8-bit RGB or RGBA. At most 4,096 chunks including IHDR, IDAT and IEND. Require a single 13-byte IHDR first, consecutive IDAT chunks and a final empty IEND. Only pHYs, iCCP, cHRM, sRGB and gAMA may accompany them, once each between IHDR and the first IDAT. Check framing and CRCs. Treat ancillary data as opaque, without expanding color profiles.
- JPEG uses an 8-bit, three-component SOF0 frame and one interleaved three-component scan with baseline SOS parameters Ss=0, Se=63 and Ah=Al=0. At most 4,096 header segments after SOI including SOS. Permit APP0–15, DQT, DHT and DRI alongside SOF0 and SOS. Reject every COM marker (`FF FE`) in a console JPEG, including an empty comment. The remote metadata exception below never applies to an archive member. Allow byte stuffing and restart markers in entropy data, ending with EOI. Exclude marker padding, additional scans, progressive frames and embedded media processing.

Verify the archive before committing. An absent optional declaration is normal. A declared missing member, malformed record, bad digest or invalid image fails the incoming transaction. Keep existing music installed. If artwork later becomes unavailable or unreadable, use a placeholder and keep music accessible.

## Optional game covers

A game may have a `cover` string. Require root `box_art` if and only if at least one game has a cover. Require `base_url`, `access`, `provider` and `rights`. The latter two are nonblank v2 text labels. Bind each choice to a stable game ID during generation. Multiple IDs may share a reference. Missing covers use placeholders without any request. No remote image bytes or cache state belong in the archive.

Compare literal ASCII after JSON decoding. No other combinations of console, base and access are valid.

| Exact base_url | Console | Required access |
| --- | --- | --- |
| `https://thumbnails.libretro.com/Nintendo%20-%20Nintendo%20Entertainment%20System/Named_Boxarts/` | nes | `on-demand` |
| `https://thumbnails.libretro.com/Nintendo%20-%20Super%20Nintendo%20Entertainment%20System/Named_Boxarts/` | snes | `on-demand` |
| `https://thumbnails.libretro.com/Sega%20-%20Mega%20Drive%20-%20Genesis/Named_Boxarts/` | genesis | `on-demand` |
| `https://fi.zophar.net/soundcovers/nintendo-nes-nsf/` | nes | `offline-only` or `track-open` |
| `https://art.example.invalid/covers/` | any supported console | `test-only` |

### Source selection and compatibility

Select a closed profile by access, console, exact base and provider. The profile supplies the filename grammar, provenance requirement, response type and permitted trigger. A package can select only one profile. Never infer access from a hostname or upgrade an existing offline reference. Only the exact HTTPS origin and directory are permitted. No explicit ports, user info, redirects, alternate origins, local connections or requests during import. Enforce the [Player policy](artwork-player.md) separately.

Player 0.5.11 build 30 supports all v3 profiles below. Build 29 recognized `track-open` but rejected JPEG comments during retrieval. Build 28 and Builder readers through PR 15 reject that access value. Player 0.5.10 rejects all v3. Preserve installed collections on rejection. Never reinterpret unsupported modes as another mode.

For both live profiles, only an explicit opening of a game's or soundtrack's track page in an active scene can authorize a request. Check consent independently. A failed remote image yields a placeholder and cannot invalidate an installed collection. The Builder validates bindings offline. Remote response validation belongs to the Player.

### Zophar track-open

Require `provider` exactly `Zophar's Domain`, `access` exactly `track-open`, NES and the literal Zophar base above. Forbid `index`. Require the whole raw ASCII segment to match `nes_[A-Za-z0-9][A-Za-z0-9_-]{0,115}\.jpg`. Append unchanged. No decoding or URL resolution. Expect a single static JPEG. Reserve `nes_cirrus_synthetic_study.jpg` for mocks only, with live DNS and HTTP prohibited.

Use only the owner's existing assignments to music paths, bound to stable game IDs. A manifest cannot establish ownership or consent. Require the private US installation's explicit provider authorization and verified collection before any access. At most one fetch on explicit opening of a game's track list. Never request for a blank mapping, automatic navigation, retry timer or provider fallback.

#### Remote JPEG validation

Apply only to a `track-open` response of type `image/jpeg`. Enforce the [remote transport and decode limits](artwork-player.md#request-and-display) including 4 MiB encoded, positive dimensions up to 3,072 per axis and at most 8,000,000 pixels before allocation.

1. Start at SOI. Use the [baseline JPEG marker set](#optional-console_image) with one additional permitted marker, COM (`FF FE`), only before the start of scan (SOS). Count every length-bearing header segment after SOI through SOS, including every APP and COM, toward the 4,096 limit.
2. Require a complete marker and two-byte big-endian length. The length includes the two length bytes and excludes the marker. Require at least 2 and no more than the bytes remaining from the length field. Advance by this checked length. An empty COM is valid.
3. Sum payloads of all APP0–15 and COM segments together, counting length minus 2 per segment. Reject totals above 512 KiB (524,288 bytes). Skip these opaque segments before platform decoding. Never scan their payloads for markers, interpret, log, display or cache them.
4. Require one 8-bit, three-component SOF0 frame and one interleaved baseline scan with Ss=0, Se=63 and Ah=Al=0. Validate quantization and Huffman tables, component references, sampling and at most ten blocks per minimum coded unit. Verify all expected entropy data, byte stuffing, restart sequence and padding, then require exact EOI and end of input. Reject progressive frames, unexpected markers in the scan, early EOI, additional images and trailing bytes. Require a successful single-image thumbnail decode of the stripped stream.

### Libretro Thumbnails

Require provider exactly `Libretro Thumbnails` and a closed `index` object with `as_of` (valid YYYY-MM-DD retrieval date) and `sha256` (lowercase 64-digit hex digest of the exact saved HTML listing). This documents selection provenance. It does not authenticate the remote response. Credit the index and applicable metadata sources, retain known rights notices and treat rights text as inert. The Player independently enforces [private US identification use](artwork-providers.md) and [connection, display and cache restrictions](artwork-player.md).

Store the **raw filename**, including the lowercase .png suffix, as one ASCII segment matching the entire regular expression below. Limit to 255 bytes. Interior periods including ellipses are literal. No path separators, dot segments, percent escapes, controls, query or fragment delimiters, credentials or scheme syntax are possible.

```text
[A-Za-z0-9'!(][A-Za-z0-9 _.,!'+()$~-]{0,250}\.png
```

After validation, copy only RFC 3986 unreserved bytes (ASCII letters, digits, hyphen, period, underscore and tilde) unchanged. Encode every other byte once as percent plus two uppercase hexadecimal digits. Append the result directly to the unchanged base, whose directory is already escaped. Never form-encode, percent-decode the manifest, normalize, case-fold, trim, escape the base again or perform general URL resolution. Check the final serialized URL against this construction. For example, `Pilot's Mix! + Duo (USA, Europe).png` becomes `Pilot%27s%20Mix%21%20%2B%20Duo%20%28USA%2C%20Europe%29.png`.

Apply the same remote byte, dimension and pixel limits to `image/png`. Require one complete static PNG. Remote and cached PNGs may use palette, transparency and Adam7 interlacing. Validate the legal color type and depth, chunk framing, CRCs, palette indices, filters and exact decompressed pass lengths. Require consecutive IDAT and exact final IEND. Limit to 4,096 chunks and 512 KiB of discarded ancillary payload. Strip ancillary metadata before decoding while retaining validated PLTE and tRNS as needed. Embedded PNGs retain the stricter console profile.

### Legacy and test profiles

Forbid `index`. Retain the entire ASCII filename grammar `[A-Za-z0-9][A-Za-z0-9_-]{0,119}\.(jpg|png)`. Append unchanged only for local reference comparison. Offline-only references never trigger DNS, HTTP or fallback. Test-only permits isolated mock transport with synthetic bytes and no external resolution.

## Revisions

Apply v2 identity and program-equivalence checks to v3 successors. For v1 → v3 apply the same single-console migration conditions as v1 → v2. For v2 → v3 and v3 → v3 keep the collection ID and console, increase revision, preserve stable game, soundtrack and track identities and all retained native bindings. Prohibit schema downgrades and retired-ID reuse. Keep the consumer's history beyond pairwise checks. Identical reimport can repair media. Changed artwork, attribution or references at the same revision conflict.

An artwork-only update keeps all music bytes, metadata, ordering, playlists, classifications and timing. Check each native hash/index and path/index identity, without introducing artwork into the recording key. Preserve Player-owned listening state. Compare reports root artwork changes under the reserved non-entity key `artwork/` and reference changes on game records. [Generation](generation.md) · [Player acceptance](artwork-player.md)
