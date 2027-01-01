"""Build the original CC0 synthetic reference archives with Python 3."""
import hashlib
import json
from pathlib import Path
import struct
from zipfile import ZipFile, ZipInfo


def nsf():
    # Two silent subsongs. Both init and play point at the same RTS.
    data = bytearray(129)
    data[:8] = b"NESM\x1a\x01\x02\x01"
    struct.pack_into("<3H", data, 8, 0x8000, 0x8000, 0x8000)
    struct.pack_into("<H", data, 110, 16639)
    data[128] = 0x60
    return data


def vgm(wait):
    # Original PSG attenuation write followed by a wait and end of stream.
    data = bytearray(64) + bytes([0x50, 0x9f, wait, 0x66])
    struct.pack_into("<4sIII", data, 0, b"Vgm ", len(data)-4, 0x100, 3579545)
    return data


def generate(name, payloads, selections):
    files = []
    for path, data in sorted(payloads.items()):
        files.append(dict(path=path, sha256=hashlib.sha256(data).hexdigest(),
                          source_region="unknown", source="Original Builder synthetic fixture",
                          rights="CC0-1.0"))
    tracks = [dict(id=f"track-{n}", title=f"Study {n}", file=path, index=index)
              for n, (path, index) in enumerate(selections, 1)]
    soundtrack = dict(id="soundtrack-study", title="Synthetic studies", tracks=tracks)
    game = dict(id="game-study", title="Imaginary game", release_region="US",
                soundtracks=[soundtrack])
    manifest = dict(schema_version=1, collection_id=name, revision=1, games=[game], files=files)
    write_archive(name, manifest, payloads)


def write_archive(name, manifest, payloads):
    metadata = (json.dumps(manifest, indent=2) + "\n").encode("utf-8")
    with ZipFile(Path(__file__).parent / (name + ".cirruspack"), "w") as archive:
        for path, data in sorted({"manifest.json": metadata, **payloads}.items()):
            entry = ZipInfo(path, (1980, 1, 1, 0, 0, 0))
            entry.create_system = 3
            entry.external_attr = 0o100644 << 16
            archive.writestr(entry, data)



def nsfe(mask, banked=False):
    def chunk(name, data):
        return struct.pack("<I4s", len(data), name) + data

    # Original synthetic RTS programs. Mask and memory layout exercise
    # structural interoperability. Hardware fidelity has separate Player tests.
    base = 0xfffe if not banked else 0x8000
    info = struct.pack("<3H4B", base, base, base, 2, mask, 4, 1)
    chunks = [(b"INFO", info)]
    if banked:
        chunks.append((b"BANK", bytes([0, 1])))
    chunks += [(b"DATA", b"\x60" * (4097 if banked else 3)),
               (b"auth", b"Study set\0Fixture ensemble\0CC0\0Builder\0"),
               (b"tlbl", b"First\0Second\0Third\0Click\0"),
               (b"taut", b"Artist A\0Artist B\0"),
               (b"plst", bytes([1, 0, 1, 3])), (b"psfx", bytes([3])),
               (b"time", struct.pack("<iii", 0, -1, 1200)),
               (b"fade", struct.pack("<ii", 0, 500)), (b"NEND", b"")]
    return b"NSFE" + b"".join(chunk(name, data) for name, data in chunks)


def generate_v2():
    # Migrate the v1 multi-nsf example while keeping all of its stable IDs.
    with ZipFile(Path(__file__).with_name("multi-nsf.cirruspack")) as old:
        manifest = json.loads(old.read("manifest.json"))
    manifest.update(schema_version=2, console="nes", revision=2)
    game = manifest["games"][0]
    payloads = {"music/study.nsf": nsf()}
    legacy = nsf()
    legacy[5] = 255
    for name, data, count in [("legacy.nsf", legacy, 2), ("base.nsfe", nsfe(0), 4),
                              ("mmc5.nsfe", nsfe(8, True), 4), ("sunsoft.nsfe", nsfe(32), 4)]:
        stem = name.split(".")[0]
        path = "music/" + name
        payloads[path] = data
        manifest["files"].append(dict(path=path, sha256=hashlib.sha256(data).hexdigest(),
                                      source_region="unknown", source="Original Builder study", rights="CC0-1.0"))
        tracks = [dict(id=f"{stem}-{i}", file=path, index=i, title=f"{stem} study {i}")
                  for i in range(1, count + 1)]
        tracks[0].update(composer="Fixture composer")
        tracks[-1].update(sound_effect=True)
        if name == "legacy.nsf":
            tracks[0].update(duration_ms=0, fade_ms=-1)
        game["soundtracks"].append(dict(id="disc-" + stem, title=stem, tracks=tracks,
                                        attribution="Original Builder ensemble"))
    write_archive("nes-v2", manifest, payloads)

    payloads["music/base.nsfe"] = payloads["music/base.nsfe"].replace(b"taut", b"RATE")
    rec = next(f for f in manifest["files"] if f["path"] == "music/base.nsfe")
    rec["sha256"] = hashlib.sha256(payloads["music/base.nsfe"]).hexdigest()
    write_archive("invalid-required-v2", manifest, payloads)


def generate_v3():
    # Draw an original 8x8 checkerboard and use a single stored DEFLATE block
    # so PNG bytes do not depend on the host compressor's heuristics.
    import zlib

    def chunk(tag, data):
        return struct.pack(">I", len(data)) + tag + data + struct.pack(">I", zlib.crc32(tag + data))

    def checker(width):
        colors = [bytes((22, 36, 72)), bytes((255, 187, 49))]
        raw = b"".join(b"\0" + b"".join(colors[(x+y) % 2] for x in range(8)) for y in range(8))
        block = b"\x78\x01\x01" + struct.pack("<HH", len(raw), len(raw) ^ 65535) + raw
        block += struct.pack(">I", zlib.adler32(raw))
        return (b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", width, 8, 8, 2, 0, 0, 0))
                + chunk(b"IDAT", block) + chunk(b"IEND", b""))

    with ZipFile(Path(__file__).with_name("nes-v2.cirruspack")) as old:
        manifest = json.loads(old.read("manifest.json"))
        payloads = {f["path"]: old.read(f["path"]) for f in manifest["files"]}
    manifest.update(schema_version=3, revision=3)
    write_archive("plain-v3", manifest, payloads)
    path = "artwork/console.png"
    payloads[path] = checker(8)
    credit = dict(title="Checkerboard", author="Cirrus Retro Builder", source="examples/generate.py",
                  license="CC0-1.0", changes="None")
    manifest["console_image"] = dict(path=path, media_type="image/png", credit=credit,
                                     sha256=hashlib.sha256(payloads[path]).hexdigest())
    manifest["box_art"] = dict(base_url="https://art.example.invalid/covers/",
                               access="test-only", provider="Builder synthetic study", rights="CC0-1.0")
    game = manifest["games"][0]
    game["cover"] = "study.png"
    write_archive("nes-v3", manifest, payloads)
    # Use original synthetic metadata, never query a real provider for fixtures.
    from copy import deepcopy
    from urllib.parse import quote
    live = deepcopy(manifest)
    live["revision"] = 4
    name = "Imaginary Game's Study! + Mix (USA, Europe).png"
    system = "Nintendo - Nintendo Entertainment System"
    heading = f"Index of /{system}/Named_Boxarts/"
    index = (f"<html>\n<head><title>{heading}</title></head>\n<body>\n"
             f'<h1>{heading}</h1><hr><pre><a href="../">../</a>\n'
             f'<a href="{quote(name)}">{name}</a>\n</pre><hr></body>\n</html>\n').encode()
    Path(__file__).with_name("synthetic-boxarts.html").write_bytes(index)
    live["box_art"] = dict(base_url=f"https://thumbnails.libretro.com/{quote(system)}/Named_Boxarts/",
                           provider="Libretro Thumbnails", rights="CC0-1.0 synthetic example. Use mock transport only.",
                           access="on-demand", index=dict(as_of="2026-12-31", sha256=hashlib.sha256(index).hexdigest()))
    live["games"][0]["cover"] = name
    write_archive("libretro-v3", live, payloads)
    live["games"][0]["cover"] = "mix%252Fsecret.png"
    write_archive("invalid-escape-v3", live, payloads)

    # Reserved synthetic filename. Block its live resolution in the Player.
    mapped = deepcopy(manifest)
    mapped["revision"] = 5
    mapped["box_art"] = dict(base_url="https://fi.zophar.net/soundcovers/nintendo-nes-nsf/",
                             access="track-open", provider="Zophar's Domain",
                             rights="CC0-1.0 synthetic example. Use mock transport only.")
    mapped["games"][0]["cover"] = "nes_cirrus_synthetic_study.jpg"
    write_archive("track-open-v3", mapped, payloads)
    mapped["box_art"]["access"] = "on-demand"
    write_archive("invalid-access-v3", mapped, payloads)

    game["cover"] = "%2e%2e%2fescape.png"
    write_archive("invalid-url-v3", manifest, payloads)
    game["cover"] = "study.png"
    payloads[path] = checker(6001)
    manifest["console_image"]["sha256"] = hashlib.sha256(payloads[path]).hexdigest()
    write_archive("invalid-dimensions-v3", manifest, payloads)


if __name__ == "__main__":
    generate("multi-nsf", {"music/study.nsf": nsf()},
             [("music/study.nsf", 1), ("music/study.nsf", 2)])
    generate("single-vgm", {"music/a.vgm": vgm(0x62), "music/b.vgm": vgm(0x63)},
             [("music/a.vgm", 1), ("music/b.vgm", 1)])

    generate_v2()
    generate_v3()
