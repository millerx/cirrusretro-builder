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
- JPEG uses an 8-bit, three-component SOF0 frame and one interleaved three-component scan with baseline SOS parameters Ss=0, Se=63 and Ah=Al=0. At most 4,096 header segments after SOI including SOS. Permit APP0–15, DQT, DHT and DRI alongside SOF0 and SOS. Allow byte stuffing and restart markers in entropy data, ending with EOI. Exclude marker padding, additional scans, progressive frames and embedded media processing.

Verify the archive before committing. An absent optional declaration is normal. A declared missing member, malformed record, bad digest or invalid image fails the incoming transaction. Keep existing music installed. If artwork later becomes unavailable or unreadable, use a placeholder and keep music accessible.

## Optional game covers

A game may have a `cover` string. Require root `box_art` if and only if at least one game has a cover. Require `base_url`, `access`, `provider` and `rights`. The latter two are nonblank v2 text labels. Bind each choice to a stable game ID during generation. Multiple IDs may share a reference. Missing covers use placeholders without any request. No remote image bytes or cache state belong in the archive.

Compare literal ASCII after JSON decoding. No other combinations of console, base and access are valid.

| Exact base_url | Console | Required access |
| --- | --- | --- |
| `https://thumbnails.libretro.com/Nintendo%20-%20Nintendo%20Entertainment%20System/Named_Boxarts/` | nes | `on-demand` |
| `https://thumbnails.libretro.com/Nintendo%20-%20Super%20Nintendo%20Entertainment%20System/Named_Boxarts/` | snes | `on-demand` |
| `https://thumbnails.libretro.com/Sega%20-%20Mega%20Drive%20-%20Genesis/Named_Boxarts/` | genesis | `on-demand` |
| `https://fi.zophar.net/soundcovers/nintendo-nes-nsf/` | nes | `offline-only` |
| `https://art.example.invalid/covers/` | any supported console | `test-only` |

### Libretro Thumbnails

Require provider exactly `Libretro Thumbnails` and a closed `index` object with `as_of` (valid YYYY-MM-DD retrieval date) and `sha256` (lowercase 64-digit hex digest of the exact saved HTML listing). This documents selection provenance. It does not authenticate the remote response. Credit the index and applicable metadata sources, retain known rights notices and treat rights text as inert. The Player independently enforces [private US identification use](artwork-providers.md) and [connection, display and cache restrictions](artwork-player.md).

Store the **raw filename**, including the lowercase .png suffix, as one ASCII segment matching the entire regular expression below. Limit to 255 bytes. Interior periods including ellipses are literal. No path separators, dot segments, percent escapes, controls, query or fragment delimiters, credentials or scheme syntax are possible.

```text
[A-Za-z0-9'!(][A-Za-z0-9 _.,!'+()$~-]{0,250}\.png
```

After validation, copy only RFC 3986 unreserved bytes (ASCII letters, digits, hyphen, period, underscore and tilde) unchanged. Encode every other byte once as percent plus two uppercase hexadecimal digits. Append the result directly to the unchanged base, whose directory is already escaped. Never form-encode, percent-decode the manifest, normalize, case-fold, trim, escape the base again or perform general URL resolution. Check the final serialized URL against this construction. For example, `Pilot's Mix! + Duo (USA, Europe).png` becomes `Pilot%27s%20Mix%21%20%2B%20Duo%20%28USA%2C%20Europe%29.png`.

Only the exact HTTPS host, default port and selected directory are permitted. Reject all redirects, alternate origins, IP literals, explicit ports and local network connections. No network on import, inspection or validation. A manifest cannot initiate requests or override application policy. The new profile extends pre-Player v3. Older Builder readers reject the new fields and origin. Existing v3 archives retain their semantics. Player 0.5.10 still rejects v3.

### Legacy and test profiles

Forbid `index`. Retain the entire ASCII filename grammar `[A-Za-z0-9][A-Za-z0-9_-]{0,119}\.(jpg|png)`. Append unchanged only for local reference comparison. Offline-only references never trigger DNS, HTTP or fallback. Test-only permits isolated mock transport with synthetic bytes and no external resolution.

## Revisions

Apply v2 identity and program-equivalence checks to v3 successors. For v1 → v3 apply the same single-console migration conditions as v1 → v2. For v2 → v3 and v3 → v3 keep the collection ID and console, increase revision, preserve stable game, soundtrack and track identities and all retained native bindings. Prohibit schema downgrades and retired-ID reuse. Keep the consumer's history beyond pairwise checks. Identical reimport can repair media. Changed artwork, attribution or references at the same revision conflict.

An artwork-only update keeps all music bytes, metadata, ordering, playlists, classifications and timing. Check each native hash/index and path/index identity, without introducing artwork into the recording key. Preserve Player-owned listening state. Compare reports root artwork changes under the reserved non-entity key `artwork/` and reference changes on game records. [Generation](generation.md) · [Player acceptance](artwork-player.md)
