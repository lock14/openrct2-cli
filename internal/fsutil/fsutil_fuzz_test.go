package fsutil

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func FuzzCleanRelAndSafeJoin(f *testing.F) {
	seeds := []string{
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
	for _, s := range seeds {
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

func FuzzValidateDownloadURL(f *testing.F) {
	seeds := []string{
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
	for _, u := range seeds {
		f.Add(u)
	}

	f.Fuzz(func(_ *testing.T, rawURL string) {
		_ = ValidateDownloadURL(rawURL)
	})
}

func FuzzExtractZipFiles(f *testing.F) {
	makeSeed := func(name, body string, symlink bool) []byte {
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

	f.Add(makeSeed("plugin/test.js", "ok", false), false)
	f.Add(makeSeed("../escape.js", "bad", false), false)
	f.Add(makeSeed("link", "../../outside", true), true)
	f.Add([]byte("not-a-zip"), false)
	f.Add([]byte{}, true)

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
