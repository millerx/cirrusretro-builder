package acquire

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/millerx/cirrusretro-builder/internal/music"
)

const maxMusic = music.MaxBytes

func extract(ctx context.Context, f *os.File, size int64, stage *os.Root, asset Asset, remaining int64) ([]Payload, error) {
	if asset.Name != "" {
		p, err := writeMusic(stage, asset.Name, f, size, remaining)
		return []Payload{p}, err
	}
	if err := checkZIPDirectory(f, size); err != nil {
		return nil, err
	}
	z, err := zip.NewReader(f, size)
	if err != nil {
		return nil, fmt.Errorf("open source ZIP: %w", err)
	}
	if len(z.File) == 0 || len(z.File) > maxMembers {
		return nil, fmt.Errorf("source ZIP needs 1 to %d entries", maxMembers)
	}
	files, err := inspectZIP(z.File)
	if err != nil {
		return nil, err
	}
	out := make([]Payload, 0, len(asset.Members))
	for _, name := range asset.Members {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		member, ok := files[name]
		if !ok {
			return nil, fmt.Errorf("selected member %q is missing", name)
		}
		r, err := member.Open()
		if err != nil {
			return nil, fmt.Errorf("open ZIP member %q: %w", name, err)
		}
		crc := crc32.NewIEEE()
		p, err := writeMusic(stage, name, io.TeeReader(r, crc), int64(member.UncompressedSize64), remaining)
		r.Close()
		if err != nil {
			return nil, err
		}
		if crc.Sum32() != member.CRC32 {
			return nil, fmt.Errorf("ZIP member %q checksum mismatch", name)
		}
		remaining -= p.Bytes
		out = append(out, p)
	}
	return out, nil
}

// Check the directory before archive/zip allocates entries. The pinned
// download may still contain a deliberately oversized or inconsistent ZIP.
func checkZIPDirectory(r io.ReaderAt, size int64) error {
	const endBytes = 22
	tail := make([]byte, min(size, endBytes+65535))
	if _, err := r.ReadAt(tail, size-int64(len(tail))); err != nil {
		return err
	}
	le := binary.LittleEndian
	for i := len(tail) - endBytes; i >= 0; i-- {
		if !bytes.Equal(tail[i:i+4], []byte("PK\x05\x06")) {
			continue
		}
		end := tail[i:]
		// archive/zip uses the first signature it encounters from the
		// end. Reject ambiguity instead of checking a different record.
		if int(le.Uint16(end[20:])) != len(end)-endBytes {
			break
		}
		count := int(le.Uint16(end[10:]))
		dirSize, dirOffset := int64(le.Uint32(end[12:])), int64(le.Uint32(end[16:]))
		endOffset := size - int64(len(end))
		if le.Uint32(end[4:]) != 0 || int(le.Uint16(end[8:])) != count ||
			count < 1 || count > maxMembers || dirSize > 512<<10 || dirSize+dirOffset != endOffset {
			break
		}
		if endOffset >= 20 {
			var locator [4]byte
			if _, err := r.ReadAt(locator[:], endOffset-20); err != nil {
				return err
			}
			if string(locator[:]) == "PK\x06\x07" {
				break
			}
		}
		return checkDirectoryEntries(r, dirOffset, dirSize, count)
	}
	return fmt.Errorf("invalid or oversized classic ZIP directory")
}

func checkDirectoryEntries(r io.ReaderAt, offset, size int64, count int) error {
	const header = 46
	b := make([]byte, size)
	if _, err := r.ReadAt(b, offset); err != nil {
		return err
	}
	le := binary.LittleEndian
	for range count {
		if len(b) < header || string(b[:4]) != "PK\x01\x02" || le.Uint16(b[34:]) != 0 {
			return fmt.Errorf("invalid ZIP entry in central directory")
		}
		entry := header + int(le.Uint16(b[28:])) + int(le.Uint16(b[30:])) + int(le.Uint16(b[32:]))
		if entry > len(b) {
			return fmt.Errorf("truncated central directory entry")
		}
		b = b[entry:]
	}
	if len(b) != 0 {
		return fmt.Errorf("central directory has uncounted ZIP entries or other data")
	}
	return nil
}

func inspectZIP(members []*zip.File) (map[string]*zip.File, error) {
	files := make(map[string]*zip.File)
	explicit := make(map[string]bool)
	paths := make(map[string]string)
	dirs := make(map[string]bool)
	var expanded uint64
	for _, member := range members {
		dir := member.Mode().IsDir()
		name := strings.TrimSuffix(member.Name, "/")
		if err := portablePath(name); err != nil {
			return nil, err
		}
		if dir != strings.HasSuffix(member.Name, "/") ||
			(!dir && !member.Mode().IsRegular()) || member.Flags&1 != 0 ||
			(member.Method != zip.Store && member.Method != zip.Deflate) {
			return nil, fmt.Errorf("unsupported ZIP entry %q", member.Name)
		}
		if explicit[name] {
			return nil, fmt.Errorf("repeated ZIP entry %q", name)
		}
		explicit[name] = true
		for current, isDir := name, dir; current != "."; current, isDir = path.Dir(current), true {
			key := strings.ToLower(current)
			if prior, ok := paths[key]; ok && (prior != current || dirs[key] != isDir) {
				return nil, fmt.Errorf("colliding ZIP entry %q", member.Name)
			}
			paths[key], dirs[key] = current, isDir
		}
		if dir {
			if member.UncompressedSize64 != 0 {
				return nil, fmt.Errorf("nonempty ZIP directory %q", name)
			}
			continue
		}
		if member.UncompressedSize64 > maxMusic || member.UncompressedSize64 > maxExpanded-expanded ||
			member.CompressedSize64 > maxAsset ||
			member.UncompressedSize64 > 200*member.CompressedSize64 {
			return nil, fmt.Errorf("ZIP member %q exceeds expansion limits", name)
		}
		expanded += member.UncompressedSize64
		files[name] = member
	}
	return files, nil
}

func writeMusic(stage *os.Root, name string, r io.Reader, size, remaining int64) (Payload, error) {
	if size < 5 || size > maxMusic || size > remaining {
		return Payload{}, fmt.Errorf("music size or extraction budget exceeded for %q", name)
	}
	input := bufio.NewReader(r)
	header, err := input.Peek(5)
	if err != nil || music.DetectFormat(header) != strings.ToLower(strings.TrimPrefix(path.Ext(name), ".")) {
		return Payload{}, fmt.Errorf("wrong music signature for %q", name)
	}
	local := filepath.FromSlash(name)
	if err := stage.MkdirAll(filepath.Dir(local), 0700); err != nil {
		return Payload{}, err
	}
	f, err := stage.OpenFile(local, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return Payload{}, err
	}
	h := sha256.New()
	n, copyErr := copyBounded(io.MultiWriter(f, h), input, size)
	closeErr := f.Close()
	if copyErr != nil {
		return Payload{}, fmt.Errorf("read music %q: %w", name, copyErr)
	}
	if closeErr != nil {
		return Payload{}, closeErr
	}
	if n != size {
		return Payload{}, fmt.Errorf("size mismatch for %q", name)
	}
	return Payload{Name: name, SHA256: fmt.Sprintf("%x", h.Sum(nil)), Bytes: n}, nil
}

func verifyOutput(root *os.Root, name string, payloads []Payload) error {
	info, err := root.Lstat(name)
	if err != nil {
		return fmt.Errorf("publish source directory: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("existing source destination is not a directory")
	}
	dir, err := root.OpenRoot(name)
	if err != nil {
		return err
	}
	defer dir.Close()
	want := make(map[string]Payload, len(payloads))
	for _, payload := range payloads {
		want[payload.Name] = payload
	}
	err = fs.WalkDir(dir.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		p, ok := want[name]
		if !ok {
			return fmt.Errorf("unexpected existing source %q", name)
		}
		f, err := openRegular(dir, filepath.FromSlash(name))
		if err != nil {
			return err
		}
		defer f.Close()
		digest, size, err := hashReader(f, p.Bytes)
		if err != nil {
			return fmt.Errorf("verify existing source %q: %w", name, err)
		}
		if digest != p.SHA256 || size != p.Bytes {
			return fmt.Errorf("existing source %q differs", name)
		}
		delete(want, name)
		return nil
	})
	if err != nil {
		return err
	}
	if len(want) != 0 {
		return fmt.Errorf("existing source directory is incomplete")
	}
	return nil
}
