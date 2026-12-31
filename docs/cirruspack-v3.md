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

A game may have a `cover` string. Require a root `box_art` object if and only if any game has a cover. It contains `base_url`, `access`, a nonblank `provider` credit and a `rights` statement (both v2 text labels). Bind references to game IDs at build time. Multiple game IDs may intentionally use the same reference. A missing reference requires no network activity.

| Exact base_url | Console | Required access |
| --- | --- | --- |
| `https://fi.zophar.net/soundcovers/nintendo-nes-nsf/` | nes | `offline-only` |
| `https://art.example.invalid/covers/` | any supported console | `test-only` |

Compare literal UTF-8 bytes after JSON decoding. A cover matches the entire ASCII expression `[A-Za-z0-9][A-Za-z0-9_-]{0,119}\.(jpg|png)`. Append that single segment unchanged to the base. It is already URL-safe. Never percent-decode, escape a second time, case-fold, trim or resolve a general relative URL. Reject all other origins, schemes, credentials, explicit ports, IP literals, local hosts, queries, fragments, slashes, backslashes, dot segments, controls, whitespace and percent escapes. Do not follow redirects, including same-origin ones.

**Neither prefix enables live requests.** Offline-only references are private metadata. Test-only permits isolated mock transport with synthetic bytes, never external resolution. No manifest can authorize a host, loosen access, trigger a request or attest to ownership. A future live provider requires reviewed rights, contract and Player allowlist changes. Enforce [connection and cache restrictions](artwork-player.md) independently of manifest validation.

## Revisions

Apply v2 identity and program-equivalence checks to v3 successors. For v1 → v3 apply the same single-console migration conditions as v1 → v2. For v2 → v3 and v3 → v3 keep the collection ID and console, increase revision, preserve stable game, soundtrack and track identities and all retained native bindings. Prohibit schema downgrades and retired-ID reuse. Keep the consumer's history beyond pairwise checks. Identical reimport can repair media. Changed artwork, attribution or references at the same revision conflict.

An artwork-only update keeps all music bytes, metadata, ordering, playlists, classifications and timing. Check each native hash/index and path/index identity, without introducing artwork into the recording key. Preserve Player-owned listening state. Compare reports root artwork changes under the reserved non-entity key `artwork/` and reference changes on game records. [Generation](generation.md) · [Player acceptance](artwork-player.md)
