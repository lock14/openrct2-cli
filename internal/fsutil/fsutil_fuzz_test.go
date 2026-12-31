package fsutil

import (
	"archive/zip"
	"bytes"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var cleanRelFuzzSeeds = []string{
	"",
	"plugin/benchwarmer.js",
	`assetpack\openrct2.sound.parkap`,
	"../escape.js",
	"plugin/../../escape.js",
	"/etc/passwd",
	`C:\Windows\System32`,
	"CON.js",
	"plugin/trailing.",
	"plugin/trailing ",
	"plugin/bad:colon.js",
	"plugin/\x00null.js",
	".",
	"..",
	"a//b",
}

var validateURLFuzzSeeds = []string{
	"",
	"https://github.com/OpenRCT2/OpenRCT2/releases/download/v0.5.7/app.AppImage",
	"http://127.0.0.1:8080/file.js",
	"http://localhost:9000/file.zip",
	"http://[::1]:8080/file.zip",
	"http://example.com/file.js",
	"ftp://example.com/file.js",
	"file:///etc/passwd",
	"https:///missing-host",
	"HTTPS://EXAMPLE.COM/a",
	"http://localhost.evil.com/a",
}

func makeZipSeed(name, body string, symlink bool) []byte {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	hdr := &zip.FileHeader{Name: name}
	if symlink {
		hdr.SetMode(os.ModeSymlink | 0o777)
	}
	w, err := zw.CreateHeader(hdr)
	if err == nil {
		_, _ = w.Write([]byte(body))
	}
	_ = zw.Close()
	return buf.Bytes()
}

var extractZipFuzzSeeds = []struct {
	data          []byte
	allowSymlinks bool
}{
	{makeZipSeed("plugin/test.js", "ok", false), false},
	{makeZipSeed("../escape.js", "bad", false), false},
	{makeZipSeed("link", "../../outside", true), true},
	{[]byte("not-a-zip"), false},
	{[]byte{}, true},
}

func FuzzCleanRelAndSafeJoin(f *testing.F) {
	for _, s := range cleanRelFuzzSeeds {
		f.Add(s)
	}

	root := f.TempDir()
	cleanRoot := filepath.Clean(root)
	prefix := cleanRoot
	if !strings.HasSuffix(prefix, string(filepath.Separator)) {
		prefix += string(filepath.Separator)
	}

	f.Fuzz(func(t *testing.T, rel string) {
		got, err := CleanRel(rel)
		joined, joinErr := SafeJoin(root, rel)
		if err != nil {
			if joinErr == nil {
				t.Fatalf("SafeJoin(%q) succeeded with %q after CleanRel failed: %v", rel, joined, err)
			}
			return
		}
		if joinErr != nil {
			t.Fatalf("SafeJoin(%q) failed after CleanRel returned %q: %v", rel, got, joinErr)
		}
		if strings.ContainsRune(got, 0) || strings.ContainsRune(got, '\\') {
			t.Fatalf("CleanRel(%q) returned invalid normalized path %q", rel, got)
		}
		if joined == cleanRoot || !strings.HasPrefix(joined, prefix) {
			t.Fatalf("SafeJoin(%q) = %q escaped root %q", rel, joined, cleanRoot)
		}
	})
}

func TestFuzzCleanRelAndSafeJoin_SeedReachability(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	var sawValid, sawRejected bool
	for _, rel := range cleanRelFuzzSeeds {
		got, err := CleanRel(rel)
		joined, joinErr := SafeJoin(root, rel)
		if err != nil {
			if joinErr == nil {
				t.Fatalf("SafeJoin(%q) succeeded (%q) after CleanRel failed: %v", rel, joined, err)
			}
			sawRejected = true
			continue
		}
		if joinErr != nil {
			t.Fatalf("SafeJoin(%q) failed after CleanRel returned %q: %v", rel, got, joinErr)
		}
		sawValid = true
	}
	if !sawValid || !sawRejected {
		t.Fatalf("cleanRelFuzzSeeds coverage incomplete: sawValid=%v sawRejected=%v", sawValid, sawRejected)
	}
}

func FuzzValidateDownloadURL(f *testing.F) {
	for _, u := range validateURLFuzzSeeds {
		f.Add(u)
	}

	f.Fuzz(func(t *testing.T, rawURL string) {
		if err := ValidateDownloadURL(rawURL); err != nil {
			return
		}
		parsed, err := url.Parse(rawURL)
		if err != nil {
			t.Fatalf("ValidateDownloadURL(%q) accepted unparseable URL: %v", rawURL, err)
		}
		if parsed.Host == "" {
			t.Fatalf("ValidateDownloadURL(%q) accepted URL with empty host", rawURL)
		}
		switch strings.ToLower(parsed.Scheme) {
		case "https":
		case "http":
			if !isLoopbackHost(parsed.Hostname()) {
				t.Fatalf("ValidateDownloadURL(%q) accepted non-loopback HTTP URL", rawURL)
			}
		default:
			t.Fatalf("ValidateDownloadURL(%q) accepted disallowed scheme %q", rawURL, parsed.Scheme)
		}
	})
}

func TestFuzzValidateDownloadURL_SeedReachability(t *testing.T) {
	t.Parallel()

	var sawHTTPS, sawLoopback, sawRejected bool
	for _, rawURL := range validateURLFuzzSeeds {
		if err := ValidateDownloadURL(rawURL); err != nil {
			sawRejected = true
			continue
		}
		parsed, err := url.Parse(rawURL)
		if err != nil || parsed.Host == "" {
			t.Fatalf("ValidateDownloadURL(%q) accepted invalid URL: err=%v", rawURL, err)
		}
		switch strings.ToLower(parsed.Scheme) {
		case "https":
			sawHTTPS = true
		case "http":
			if !isLoopbackHost(parsed.Hostname()) {
				t.Fatalf("ValidateDownloadURL(%q) accepted non-loopback HTTP URL", rawURL)
			}
			sawLoopback = true
		default:
			t.Fatalf("ValidateDownloadURL(%q) accepted disallowed scheme %q", rawURL, parsed.Scheme)
		}
	}
	if !sawHTTPS || !sawLoopback || !sawRejected {
		t.Fatalf(
			"validateURLFuzzSeeds coverage incomplete: sawHTTPS=%v sawLoopback=%v sawRejected=%v",
			sawHTTPS, sawLoopback, sawRejected,
		)
	}
}

func FuzzExtractZipFiles(f *testing.F) {
	for _, seed := range extractZipFuzzSeeds {
		f.Add(seed.data, seed.allowSymlinks)
	}

	f.Fuzz(func(t *testing.T, data []byte, allowSymlinks bool) {
		if len(data) > 64*1024 {
			return
		}
		zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return
		}
		parent := t.TempDir()
		dest := filepath.Join(parent, "dest")
		_, _ = ExtractZipFiles(zr.File, dest, ExtractZipOptions{
			MaxEntries:          32,
			MaxFileBytes:        16 * 1024,
			MaxTotalBytes:       64 * 1024,
			AllowBundleSymlinks: allowSymlinks,
		})

		entries, err := os.ReadDir(parent)
		if err != nil {
			return
		}
		for _, e := range entries {
			if e.Name() != "dest" {
				t.Fatalf("ExtractZipFiles created entry %q outside dest directory", e.Name())
			}
		}
	})
}

func TestFuzzExtractZipFiles_SeedReachability(t *testing.T) {
	t.Parallel()

	var sawExtracted, sawRejected, sawSymlink, sawInvalidZip bool
	for _, seed := range extractZipFuzzSeeds {
		zr, err := zip.NewReader(bytes.NewReader(seed.data), int64(len(seed.data)))
		if err != nil {
			sawInvalidZip = true
			continue
		}
		if seed.allowSymlinks {
			sawSymlink = true
		}
		dest := filepath.Join(t.TempDir(), "dest")
		_, exErr := ExtractZipFiles(zr.File, dest, ExtractZipOptions{
			MaxEntries:          32,
			MaxFileBytes:        16 * 1024,
			MaxTotalBytes:       64 * 1024,
			AllowBundleSymlinks: seed.allowSymlinks,
		})
		if exErr != nil {
			sawRejected = true
		} else {
			sawExtracted = true
		}
	}
	if !sawExtracted || !sawRejected || !sawSymlink || !sawInvalidZip {
		t.Fatalf(
			"extractZipFuzzSeeds coverage incomplete: extracted=%v rejected=%v symlink=%v invalidZip=%v",
			sawExtracted, sawRejected, sawSymlink, sawInvalidZip,
		)
	}
}
