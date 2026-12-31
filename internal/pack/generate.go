package pack

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/millerx/cirrusretro-builder/internal/music"
)

func ReadManifest(name string) (*Manifest, error) {
	b, err := readRegular(os.DirFS(filepath.Dir(name)), filepath.Base(name), v2Manifest)
	if err != nil {
		return nil, err
	}
	return decode(b)
}

func readRegular(tree fs.FS, name string, limit int64) ([]byte, error) {
	if !fs.ValidPath(name) {
		return nil, fmt.Errorf("invalid source path %q", name)
	}
	st, err := fs.Stat(tree, name)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Size() > limit {
		return nil, fmt.Errorf("expected regular file %q up to %d bytes", name, limit)
	}
	f, err := tree.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("oversized source %q", name)
	}
	return b, nil
}

// Generate writes one deterministic, validated archive to a fresh destination.
// For a curator manifest, archive names double as relative source paths. A
// catalog export maps those names to private paths beneath the selected root.
func Generate(m Manifest, dir, out string, sources map[string]string) error {
	return GenerateRevision(m, dir, out, sources, "")
}

// GenerateRevision checks the optional predecessor before atomically publishing.
func GenerateRevision(m Manifest, dir, out string, sources map[string]string, previous string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	return generate(m, root.FS(), root.FS(), out, sources, previous)
}

// FromArchive copies authenticated music from a predecessor without extraction.
// The artwork resource directory supplies only the inventoried console image.
func FromArchive(m Manifest, previous, dir, out string) error {
	f, musicTree, err := openArchive(previous)
	if err != nil {
		return err
	}
	defer f.Close()
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	return generate(m, musicTree, root.FS(), out, nil, previous)
}

func generate(m Manifest, tree, art fs.FS, out string, sources map[string]string, previous string) error {
	limits := envelope(m.SchemaVersion)
	if len(m.Files) == 0 || len(m.Files) > limits.files {
		return fmt.Errorf("file count outside schema limits")
	}
	m.Files = slices.Clone(m.Files)
	slices.SortFunc(m.Files, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	var manifest []byte
	var err error
	if m.SchemaVersion >= 2 {
		manifest, err = json.Marshal(m)
	} else {
		manifest, err = json.MarshalIndent(m, "", "  ")
	}
	if err != nil {
		return err
	}
	manifest = append(manifest, '\n')
	if len(manifest) > limits.manifest {
		return fmt.Errorf("manifest exceeds schema limit")
	}
	tmp, err := os.CreateTemp(filepath.Dir(out), ".cirrus-pack-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	z := zip.NewWriter(tmp)
	if err = writeMember(z, "manifest.json", manifest); err != nil {
		return err
	}
	total := len(manifest)
	if a := m.ConsoleImage; a != nil {
		if m.SchemaVersion != 3 || (a.Path != pngPath && a.Path != jpegPath) {
			return fmt.Errorf("invalid console resource")
		}
		b, err := readRegular(art, a.Path, maxImage)
		if err != nil {
			return err
		}
		if err = writeMember(z, a.Path, b); err != nil {
			return err
		}
		total += len(b)
	}
	for i, file := range m.Files {
		if !limits.names.MatchString(file.Path) || (i > 0 && file.Path == m.Files[i-1].Path) {
			return fmt.Errorf("invalid or duplicate payload %q", file.Path)
		}
		source := file.Path
		if sources != nil {
			source = sources[file.Path]
		}
		b, err := readRegular(tree, source, music.MaxBytes)
		if err != nil {
			return err
		}
		total += len(b)
		if total > limits.archive {
			return fmt.Errorf("collection exceeds schema limit")
		}
		if fmt.Sprintf("%x", sha256.Sum256(b)) != file.SHA256 {
			return fmt.Errorf("source bytes differ for %q", file.Path)
		}
		if err = writeMember(z, file.Path, b); err != nil {
			return err
		}
	}
	if err = z.Close(); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if previous != "" {
		diff, err := Compare(previous, tmp.Name())
		if err != nil {
			return err
		}
		if err = diff.ValidateUpdate(); err != nil {
			return err
		}
	} else if _, err = Read(tmp.Name()); err != nil {
		return err
	}
	return os.Link(tmp.Name(), out)
}

func writeMember(w *zip.Writer, name string, b []byte) error {
	h := zip.FileHeader{Name: name, Method: zip.Store, ModifiedDate: 33, ReaderVersion: 20, CreatorVersion: 20, CRC32: crc32.ChecksumIEEE(b), CompressedSize64: uint64(len(b)), UncompressedSize64: uint64(len(b))}
	h.SetMode(0644)
	dst, err := w.CreateRaw(&h)
	if err != nil {
		return err
	}
	_, err = dst.Write(b)
	return err
}
