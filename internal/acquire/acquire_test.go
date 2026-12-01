package acquire

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

type testMember struct {
	name string
	data []byte
	mode os.FileMode
}

var study = []byte("NESM\x1aoriginal synthetic payload for acquisition")

func testZIP(t *testing.T, files ...testMember) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for _, file := range files {
		header := &zip.FileHeader{Name: file.name, Method: zip.Deflate}
		header.SetMode(file.mode)
		entry, err := w.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write(file.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func testAsset(address string, data []byte) Asset {
	return Asset{
		URL: address, SHA256: fmt.Sprintf("%x", sha256.Sum256(data)),
		Attribution: "Original tests", UsageBasis: "Synthetic", RightsURL: "https://example.test/rights",
		AccessBasis: "Mock server", AccessURL: "https://example.test/access", VerifiedOn: "2026-01-01",
	}
}

func TestAcquireResumeAndIntegrity(t *testing.T) {
	album := testZIP(t, testMember{"album/study.nsf", study, 0600}, testMember{"license.txt", []byte("Original fixture"), 0600})
	requests := make(chan string, 8)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.URL.Path
		switch r.URL.Path {
		case "/archive":
			w.Write(album)
		case "/direct":
			w.Write([]byte("NSFEoriginal synthetic payload"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	archive := testAsset(server.URL+"/archive", album)
	archive.Members = []string{"album/study.nsf"}
	direct := testAsset(server.URL+"/direct", []byte("NSFEoriginal synthetic payload"))
	direct.Name = "bonus.nsfe"
	config := Config{Version: 1, Source: "example", Assets: []Asset{archive, direct}}
	workspace := t.TempDir()
	var receipts []Receipt
	acquire := func() error {
		receipts = nil
		return run(t.Context(), config, workspace, server.Client(), 0, func(r Receipt) error {
			receipts = append(receipts, r)
			return nil
		})
	}
	if err := acquire(); err != nil {
		t.Fatal(err)
	}
	if len(receipts) != 2 || len(requests) != 2 || <-requests != "/archive" || <-requests != "/direct" {
		t.Fatal("unexpected request or receipt order")
	}
	first := receipts
	path := filepath.Join(workspace, filepath.FromSlash(receipts[0].Directory), "album", "study.nsf")
	if b, err := os.ReadFile(path); err != nil || !bytes.Equal(b, study) {
		t.Fatal("selected member was not extracted", err)
	}
	if _, err := os.Stat(filepath.Join(workspace, filepath.FromSlash(receipts[0].Directory), "license.txt")); !os.IsNotExist(err) {
		t.Fatal("unselected member was extracted", err)
	}
	if err := acquire(); err != nil || len(requests) != 0 || !reflect.DeepEqual(first, receipts) {
		t.Fatal("acquisition retry fetched again or changed output", err)
	}
	if err := os.WriteFile(path, []byte("tampered"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := acquire(); err == nil || len(requests) != 0 {
		t.Fatal("tampered source was accepted", err)
	}
	if err := os.WriteFile(filepath.Join(workspace, cacheDir, archive.SHA256), []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := acquire(); err == nil || !strings.Contains(err.Error(), "cached object checksum mismatch") || len(requests) != 0 {
		t.Fatal("tampered archive reused or replaced", err)
	}
}

func TestUnsafeZIP(t *testing.T) {
	for _, tc := range []struct {
		name string
		rest []testMember
	}{
		{"parent", []testMember{{"../escape.nsf", study, 0600}}},
		{"absolute", []testMember{{"/escape.nsf", study, 0600}}},
		{"drive", []testMember{{"C:/escape.nsf", study, 0600}}},
		{"backslash", []testMember{{"A\\escape.nsf", study, 0600}}},
		{"device", []testMember{{"AUX.txt", study, 0600}}},
		{"link", []testMember{{"link.nsf", study, os.ModeSymlink | 0777}}},
		{"duplicate", []testMember{{"album/study.nsf", study, 0600}}},
		{"case", []testMember{{"Album/other.nsf", study, 0600}}},
		{"parent-file", []testMember{{"album", study, 0600}}},
		{"ratio", []testMember{{"compressible.bin", make([]byte, 1<<20), 0600}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := testZIP(t, append([]testMember{{"album/study.nsf", study, 0600}}, tc.rest...)...)
			z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
			if err == nil {
				_, err = inspectZIP(z.File)
			}
			if err == nil {
				t.Fatal("unsafe archive was accepted")
			}
		})
	}
}

func TestDownloadBoundsAndInterrupt(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/redirect":
			http.Redirect(w, r, "/asset", http.StatusFound)
		case "/oversized":
			w.Header().Set("Content-Length", fmt.Sprint(maxMusic+1))
		case "/stream":
			w.(http.Flusher).Flush()
			w.Write([]byte("123456"))
		default:
			w.Write(study)
		}
	}))
	defer server.Close()
	client := server.Client()
	client.CheckRedirect = rejectRedirect
	for _, endpoint := range []string{"/redirect", "/oversized", "/asset", "/stream"} {
		t.Run(endpoint, func(t *testing.T) {
			root, err := os.OpenRoot(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			if err := root.MkdirAll(cacheDir, 0700); err != nil {
				t.Fatal(err)
			}
			bound := int64(maxMusic)
			if endpoint == "/stream" {
				bound = 4
			}
			dest := filepath.Join(cacheDir, "cached")
			a := testAsset(server.URL+endpoint, []byte("different content"))
			if _, err := fetch(t.Context(), root, client, dest, a, bound); err == nil {
				t.Fatal("unexpected response published")
			}
			if _, err := root.Lstat(dest); !os.IsNotExist(err) {
				t.Fatal("unexpected cache entry", err)
			}
		})
	}
	a := testAsset(server.URL+"/asset", study)
	a.Name = "study.nsf"
	b := testAsset(server.URL+"/asset", []byte("different content"))
	b.Name = "other.nsf"
	ctx, cancel := context.WithCancel(t.Context())
	err := run(ctx, Config{Version: 1, Source: "example", Assets: []Asset{a, b}}, t.TempDir(), client, time.Hour, func(Receipt) error {
		cancel()
		return nil
	})
	if err != context.Canceled {
		t.Fatal(err)
	}
}

func TestZIPDirectoryBoundsBeforeParsing(t *testing.T) {
	normal := testZIP(t, testMember{"study.nsf", study, 0600})
	le := binary.LittleEndian

	uncounted := bytes.Clone(normal)
	end := len(uncounted) - 22
	dirStart := int(le.Uint32(uncounted[end+16:]))
	extra := bytes.Clone(uncounted[dirStart:end])
	uncounted = append(uncounted[:end], append(extra, normal[end:]...)...)
	le.PutUint32(uncounted[len(uncounted)-10:], uint32(2*len(extra)))

	// The apparent second end record in this comment has trailing bytes.
	// Readers that scan from the end must not parse it under the first
	// record's validated offsets.
	comment := append(bytes.Clone(normal[end:]), 'x')
	ambiguous := bytes.Clone(normal)
	le.PutUint16(ambiguous[len(ambiguous)-2:], uint16(len(comment)))
	ambiguous = append(ambiguous, comment...)

	if err := checkZIPDirectory(bytes.NewReader(normal), int64(len(normal))); err != nil {
		t.Fatal(err)
	}
	for _, data := range [][]byte{uncounted, ambiguous} {
		if err := checkZIPDirectory(bytes.NewReader(data), int64(len(data))); err == nil {
			t.Fatal("unsafe ZIP directory accepted")
		}
	}
}
