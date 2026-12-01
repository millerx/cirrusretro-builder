package acquire

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

const cacheDir = "archives/acquisition"

type Payload struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}

type Receipt struct {
	Version   int       `json:"version"`
	Source    string    `json:"source"`
	Asset     Asset     `json:"asset"`
	Bytes     int64     `json:"download_bytes"`
	Payloads  []Payload `json:"payloads"`
	Directory string    `json:"source_directory"`
}

func Run(ctx context.Context, c Config, workspace string, emit func(Receipt) error) error {
	client := &http.Client{Timeout: 90 * time.Second, CheckRedirect: rejectRedirect}
	return run(ctx, c, workspace, client, time.Second, emit)
}

func rejectRedirect(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }

func run(ctx context.Context, c Config, workspace string, client *http.Client, interval time.Duration, emit func(Receipt) error) error {
	if err := c.validate(); err != nil {
		return err
	}
	root, err := os.OpenRoot(workspace)
	if err != nil {
		return err
	}
	defer root.Close()
	provenance := filepath.Join("provenance", "acquisition", c.Source)
	sources := filepath.Join("sources", c.Source)
	for _, dir := range []string{cacheDir, provenance, sources} {
		if err := root.MkdirAll(dir, 0700); err != nil {
			return err
		}
	}

	var next time.Time
	var transferred, extracted int64
	for i, asset := range c.Assets {
		if err := ctx.Err(); err != nil {
			return err
		}
		receipt := Receipt{
			Version: 1, Source: c.Source, Asset: asset,
			Directory: filepath.ToSlash(filepath.Join(sources, asset.SHA256)),
		}
		err := acquireAsset(ctx, root, client, interval, &next, &transferred, &extracted, provenance, &receipt)
		if err != nil {
			return fmt.Errorf("asset %d (%s): %w", i+1, asset.SHA256, err)
		}
		if err := emit(receipt); err != nil {
			return err
		}
	}
	return nil
}

func acquireAsset(ctx context.Context, root *os.Root, client *http.Client, interval time.Duration, next *time.Time,
	transferred, extracted *int64, provenance string, receipt *Receipt) error {
	asset := receipt.Asset
	bound := int64(maxAsset)
	if asset.Name != "" {
		bound = maxMusic
	}
	cache := filepath.Join(cacheDir, asset.SHA256)
	f, err := openRegular(root, cache)
	if errors.Is(err, fs.ErrNotExist) {
		if wait := time.Until(*next); wait > 0 {
			timer := time.NewTimer(wait)
			select {
			case <-timer.C:
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			}
		}
		bound = min(bound, maxTransfer-*transferred)
		if bound == 0 {
			return fmt.Errorf("download budget exhausted")
		}
		*next = time.Now().Add(interval)
		n, fetchErr := fetch(ctx, root, client, cache, asset, bound)
		if fetchErr != nil {
			return fetchErr
		}
		*transferred += n
		f, err = openRegular(root, cache)
	}
	if err != nil {
		return err
	}
	defer f.Close()
	hash, size, err := hashReader(f, bound)
	if err != nil {
		return fmt.Errorf("cached object: %w", err)
	}
	if hash != asset.SHA256 {
		return fmt.Errorf("cached object checksum mismatch")
	}
	receipt.Bytes = size
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	// Stage away from the inventory tree. A failed asset never exposes
	// partially extracted files to a concurrent source scan.
	stagePath, err := os.MkdirTemp(filepath.Join(root.Name(), cacheDir), ".extract-")
	if err != nil {
		return err
	}
	stageName := filepath.Join(cacheDir, filepath.Base(stagePath))
	defer root.RemoveAll(stageName)
	stage, err := root.OpenRoot(stageName)
	if err != nil {
		return err
	}
	receipt.Payloads, err = extract(ctx, f, size, stage, asset, maxOutput-*extracted)
	closeErr := stage.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	for _, payload := range receipt.Payloads {
		*extracted += payload.Bytes
	}
	data, err := json.Marshal(receipt)
	if err != nil {
		return err
	}
	// Publish the immutable rights evidence before making files visible. If
	// publication is interrupted, the receipt allows an identical retry.
	if err := publishReceipt(root, filepath.Join(provenance, asset.SHA256+".json"), append(data, '\n')); err != nil {
		return err
	}

	dest := filepath.FromSlash(receipt.Directory)
	if _, err := root.Lstat(dest); errors.Is(err, fs.ErrNotExist) {
		if err := root.Rename(stageName, dest); err == nil {
			return nil
		} else if _, statErr := root.Lstat(dest); statErr != nil {
			return fmt.Errorf("publish source directory: %w", err)
		}
	} else if err != nil {
		return err
	}
	return verifyOutput(root, dest, receipt.Payloads)
}

func fetch(ctx context.Context, root *os.Root, client *http.Client, cache string, asset Asset, bound int64) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, asset.URL, nil)
	if err != nil {
		return 0, fmt.Errorf("invalid download request")
	}
	req.Header.Set("User-Agent", "Cirrus-Retro-Builder/0.5.2")
	req.Header.Set("Accept-Encoding", "identity")
	res, err := client.Do(req)
	if err != nil {
		var requestErr *url.Error
		if errors.As(err, &requestErr) {
			err = requestErr.Err
		}
		return 0, fmt.Errorf("download: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("download returned HTTP %d", res.StatusCode)
	}
	if res.ContentLength > bound || (res.Header.Get("Content-Encoding") != "" && res.Header.Get("Content-Encoding") != "identity") {
		return 0, fmt.Errorf("download exceeds byte limit or has unsupported HTTP encoding")
	}
	f, name, err := tempFile(root)
	if err != nil {
		return 0, err
	}
	defer root.Remove(name)
	h := sha256.New()
	n, copyErr := copyBounded(io.MultiWriter(f, h), res.Body, bound)
	closeErr := f.Close()
	if copyErr != nil {
		return 0, copyErr
	}
	if closeErr != nil {
		return 0, closeErr
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != asset.SHA256 {
		return 0, fmt.Errorf("download checksum mismatch")
	}
	if err := root.Link(name, cache); err != nil && !errors.Is(err, fs.ErrExist) {
		return 0, err
	}
	return n, nil
}

func tempFile(root *os.Root) (*os.File, string, error) {
	f, err := os.CreateTemp(filepath.Join(root.Name(), cacheDir), ".acquire-")
	if err != nil {
		return nil, "", err
	}
	return f, filepath.Join(cacheDir, filepath.Base(f.Name())), nil
}

func publishReceipt(root *os.Root, name string, data []byte) error {
	f, temp, err := tempFile(root)
	if err != nil {
		return err
	}
	defer root.Remove(temp)
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	err = root.Link(temp, name)
	if !errors.Is(err, fs.ErrExist) {
		return err
	}
	existing, err := openRegular(root, name)
	if err != nil {
		return err
	}
	defer existing.Close()
	b, err := io.ReadAll(io.LimitReader(existing, int64(len(data))+1))
	if err != nil {
		return err
	}
	if !bytes.Equal(data, b) {
		return fmt.Errorf("existing provenance differs; preserve it and choose a distinct source name")
	}
	return nil
}

func openRegular(root *os.Root, name string) (*os.File, error) {
	before, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !before.Mode().IsRegular() {
		return nil, fmt.Errorf("expected a regular file at %q", name)
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	after, err := f.Stat()
	if err != nil || !os.SameFile(before, after) {
		f.Close()
		return nil, fmt.Errorf("file changed while opening %q", name)
	}
	return f, nil
}

func hashReader(r io.Reader, bound int64) (string, int64, error) {
	h := sha256.New()
	n, err := copyBounded(h, r, bound)
	return fmt.Sprintf("%x", h.Sum(nil)), n, err
}

func copyBounded(w io.Writer, r io.Reader, bound int64) (int64, error) {
	n, err := io.Copy(w, io.LimitReader(r, bound+1))
	if err == nil && n > bound {
		err = fmt.Errorf("content exceeded the %d-byte limit", bound)
	}
	return n, err
}
