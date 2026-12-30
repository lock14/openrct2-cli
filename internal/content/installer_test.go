package content

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/lock14/openrct2-cli/internal/catalog"
	"github.com/lock14/openrct2-cli/internal/config"
)

func makeZip(t *testing.T, files map[string]string) ([]byte, string) {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(body))
	}
	_ = zw.Close()
	raw := buf.Bytes()
	sum := sha256.Sum256(raw)
	return raw, hex.EncodeToString(sum[:])
}

func TestInstallUpgradePruneAndUninstallAddons(t *testing.T) {
	t.Parallel()

	jsPayload := []byte("registerPlugin({ name: 'benchwarmer' });")
	jsSumArr := sha256.Sum256(jsPayload)
	jsSum := hex.EncodeToString(jsSumArr[:])

	musicZipV1, musicSumV1 := makeZip(t, map[string]string{
		"assetpack/openrct2.music.alternative.parkap": "alt-pack-v1",
		"assetpack/openrct2.music.cover.parkap":       "cover-pack-v1",
		"object/official/music/legacy_v1.parkobj":     "legacy-obj",
	})
	musicZipV2, musicSumV2 := makeZip(t, map[string]string{
		"assetpack/openrct2.music.alternative.parkap": "alt-pack-v2",
		"assetpack/openrct2.music.cover.parkap":       "cover-pack-v2",
		"object/official/music/galaxy_v2.parkobj":     "galaxy-obj",
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/benchwarmer.js":
			_, _ = w.Write(jsPayload)
		case "/openmusic-v1.zip":
			_, _ = w.Write(musicZipV1)
		case "/openmusic-v2.zip":
			_, _ = w.Write(musicZipV2)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	root := t.TempDir()
	paths := config.ResolveFor("linux")
	paths.SetOpenRCT2Dir(filepath.Join(root, "openrct2"))
	paths.SetConfigDir(filepath.Join(root, "cfg"))
	paths.SetStateDir(filepath.Join(root, "state"))

	// Ensure upgrades and uninstalls preserve unrelated user objects.
	unrelatedObj := filepath.Join(paths.OpenRCT2Dir, "object", "custom", "myride.parkobj")
	if err := os.MkdirAll(filepath.Dir(unrelatedObj), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(unrelatedObj, []byte("keep-me"), 0o644); err != nil {
		t.Fatal(err)
	}

	fileAddon := catalog.Addon{
		ID:          "benchwarmer",
		DisplayName: "Benchwarmer",
		AddonType:   catalog.AddonTypePlugin,
		Version:     "v1.2.0",
		Source: catalog.AddonSource{
			URL:        srv.URL + "/benchwarmer.js",
			SHA256:     jsSum,
			Mode:       catalog.InstallModeFile,
			TargetPath: "plugin/benchwarmer.js",
		},
		Targets: []string{"plugin/benchwarmer.js"},
	}

	zipAddonV1 := catalog.Addon{
		ID:          "openmusic",
		DisplayName: "OpenMusic",
		AddonType:   catalog.AddonTypeAssetPack,
		Version:     "v1.6.0",
		Source: catalog.AddonSource{
			URL:       srv.URL + "/openmusic-v1.zip",
			SHA256:    musicSumV1,
			Mode:      catalog.InstallModeZip,
			TargetDir: ".",
		},
		Targets: []string{
			"assetpack/openrct2.music.alternative.parkap",
			"assetpack/openrct2.music.cover.parkap",
		},
	}

	var out bytes.Buffer
	ins := NewInstaller(paths, false, &out)
	ins.Client = srv.Client()

	if err := ins.InstallAll(t.Context(), []catalog.Addon{fileAddon, zipAddonV1}); err != nil {
		t.Fatalf("InstallAll: %v", err)
	}
	if !IsInstalled(paths.OpenRCT2Dir, fileAddon) || !IsInstalled(paths.OpenRCT2Dir, zipAddonV1) {
		t.Fatal("expected both addons installed")
	}

	// Upgrade openmusic with Force=true and verify legacy_v1 is pruned.
	zipAddonV2 := zipAddonV1
	zipAddonV2.Version = "v1.6.1"
	zipAddonV2.Source.URL = srv.URL + "/openmusic-v2.zip"
	zipAddonV2.Source.SHA256 = musicSumV2

	insForce := NewInstaller(paths, true, &out)
	insForce.Client = srv.Client()
	if err := insForce.InstallAddon(t.Context(), zipAddonV2); err != nil {
		t.Fatalf("upgrade InstallAddon: %v", err)
	}
	legacyFile := filepath.Join(paths.OpenRCT2Dir, "object", "official", "music", "legacy_v1.parkobj")
	if _, err := os.Stat(legacyFile); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("expected superseded legacy_v1.parkobj pruned on upgrade")
	}

	// Uninstall openmusic while preserving benchwarmer and unrelatedObj.
	removed, err := UninstallAddon(paths, zipAddonV2, &out)
	if err != nil || removed != 3 {
		t.Fatalf("UninstallAddon(openmusic) = (%d, %v), want (3, nil)", removed, err)
	}
	if _, err := os.Stat(unrelatedObj); err != nil {
		t.Fatalf("expected unrelated user object preserved: %v", err)
	}
	if !IsInstalled(paths.OpenRCT2Dir, fileAddon) {
		t.Fatal("expected benchwarmer to remain installed")
	}

	// Verify receipt uses kebab-case installed-at key.
	recRaw, err := os.ReadFile(paths.AddonReceiptsFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(recRaw, []byte(`"installed-at"`)) {
		t.Fatalf("expected kebab-case installed-at in receipt: %s", string(recRaw))
	}

	// Verify curated addons without a SHA-256 digest fail closed.
	curatedNoSum := fileAddon
	curatedNoSum.ID = "no-sum"
	curatedNoSum.Layer = catalog.LayerCurated
	curatedNoSum.Source.SHA256 = ""
	if err := insForce.InstallAddon(t.Context(), curatedNoSum); err == nil {
		t.Fatal("expected error for curated addon missing sha256 digest")
	}

	// Verify corrupt addon-receipts.json fails safely without clobbering.
	if err := os.WriteFile(paths.AddonReceiptsFile, []byte("{corrupt"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := insForce.InstallAddon(t.Context(), fileAddon); err == nil {
		t.Fatal("expected error when addon-receipts.json is corrupt")
	}
}

func TestInstallerAndUninstallEdgeCases(t *testing.T) {
	t.Parallel()

	addon := catalog.Addon{
		ID:      "sample",
		Targets: []string{"plugin/sample.js"},
	}
	if IsInstalled("", addon) {
		t.Fatal("expected IsInstalled false for blank directory")
	}
	if IsInstalled(t.TempDir(), catalog.Addon{ID: "empty"}) {
		t.Fatal("expected IsInstalled false for empty targets")
	}

	if got := formatFileCount(1); got != "1 file" {
		t.Fatalf("formatFileCount(1) = %q, want %q", got, "1 file")
	}
	if got := formatFileCount(2); got != "2 files" {
		t.Fatalf("formatFileCount(2) = %q, want %q", got, "2 files")
	}

	nilIns := NewInstaller(nil, false, nil)
	if err := nilIns.InstallAddon(t.Context(), addon); err == nil {
		t.Fatal("expected error for InstallAddon with nil paths")
	}
	if _, err := UninstallAddon(nil, addon, nil); err == nil {
		t.Fatal("expected error for UninstallAddon with nil paths")
	}

	jsPayload := []byte("registerPlugin({ name: 'user-plugin' });")
	zipBytes, zipSum := makeZip(t, map[string]string{"sub.js": "sub-plugin"})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/user.js":
			_, _ = w.Write(jsPayload)
		case "/sub.zip":
			_, _ = w.Write(zipBytes)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	root := t.TempDir()
	paths := config.ResolveFor("linux")
	paths.SetOpenRCT2Dir(filepath.Join(root, "openrct2"))
	paths.SetConfigDir(filepath.Join(root, "cfg"))
	paths.SetStateDir(filepath.Join(root, "state"))

	// User-layer addon without SHA-256 succeeds and nil out does not panic.
	ins := NewInstaller(paths, false, nil)
	ins.Client = srv.Client()

	userAddon := catalog.Addon{
		ID:          "user-plugin",
		DisplayName: "User Plugin",
		AddonType:   catalog.AddonTypePlugin,
		Layer:       catalog.LayerUser,
		Source: catalog.AddonSource{
			URL:        srv.URL + "/user.js",
			Mode:       catalog.InstallModeFile,
			TargetPath: "plugin/user.js",
		},
		Targets: []string{"plugin/user.js"},
	}
	if err := ins.InstallAddon(t.Context(), userAddon); err != nil {
		t.Fatalf("InstallAddon(user, no sha256): %v", err)
	}

	// Non-dot TargetDir extracts into subdirectory.
	subZipAddon := catalog.Addon{
		ID:          "sub-zip",
		DisplayName: "Sub Zip",
		AddonType:   catalog.AddonTypePlugin,
		Source: catalog.AddonSource{
			URL:       srv.URL + "/sub.zip",
			SHA256:    zipSum,
			Mode:      catalog.InstallModeZip,
			TargetDir: "plugin/subpack",
		},
		Targets: []string{"plugin/subpack/sub.js"},
	}
	if err := ins.InstallAddon(t.Context(), subZipAddon); err != nil {
		t.Fatalf("InstallAddon(non-dot TargetDir): %v", err)
	}
	if !IsInstalled(paths.OpenRCT2Dir, subZipAddon) {
		t.Fatal("expected sub-zip installed under plugin/subpack")
	}

	// Uninstall missing addon produces no output and 0 count.
	var emptyOut bytes.Buffer
	removed, err := UninstallAddon(paths, catalog.Addon{ID: "missing", Targets: []string{"plugin/none.js"}}, &emptyOut)
	if err != nil || removed != 0 || emptyOut.Len() != 0 {
		t.Fatalf("UninstallAddon(missing) = (%d, %v, %q), want (0, nil, \"\")", removed, err, emptyOut.String())
	}

	// Uninstall existing addon with nil out succeeds.
	removed, err = UninstallAddon(paths, userAddon, nil)
	if err != nil || removed != 1 {
		t.Fatalf("UninstallAddon(user, nil out) = (%d, %v), want (1, nil)", removed, err)
	}

	// Pre-cancelled context stops InstallAll immediately.
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := ins.InstallAll(ctx, []catalog.Addon{userAddon}); !errors.Is(err, context.Canceled) {
		t.Fatalf("InstallAll(cancelled) = %v, want context.Canceled", err)
	}
}
