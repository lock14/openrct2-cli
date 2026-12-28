package catalog

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadCuratedQueriesAndDefensiveCopies(t *testing.T) {
	t.Parallel()
	cat, err := LoadCurated()
	if err != nil {
		t.Fatalf("LoadCurated: %v", err)
	}
	if len(cat.Channels) != 2 {
		t.Fatalf("channels = %d, want 2", len(cat.Channels))
	}
	if len(cat.Addons) < 10 {
		t.Fatalf("addons = %d, want >= 10", len(cat.Addons))
	}

	ch := cat.FindChannel("stable")
	if ch == nil || ch.ID != "release" {
		t.Fatalf("FindChannel(stable) = %v, want release", ch)
	}
	// Mutating returned ChannelConfig must not mutate Catalog internals.
	ch.Aliases[0] = "mutated-alias"
	if plat, ok := ch.Platforms["linux/amd64"]; ok {
		plat.Assets[0] = "mutated"
		if plat.Pinned != nil {
			plat.Pinned.Version = "mutated"
		}
		ch.Platforms["linux/amd64"] = plat
	}
	refreshedCh := cat.FindChannel("stable")
	if refreshedCh == nil || refreshedCh.Aliases[0] == "mutated-alias" {
		t.Fatal("expected FindChannel to deep-copy Aliases")
	}
	if plat, ok := refreshedCh.Platforms["linux/amd64"]; ok {
		if plat.Assets[0] == "mutated" || (plat.Pinned != nil && plat.Pinned.Version == "mutated") {
			t.Fatal("expected FindChannel to deep-copy PlatformRecipe Assets and Pinned")
		}
	}

	if dev := cat.FindChannel("nightly"); dev == nil || dev.ID != "develop" {
		t.Fatalf("FindChannel(nightly) = %v, want develop", dev)
	}

	cases := []struct {
		query  string
		wantID string
	}{
		{"openmusic", "openmusic"},
		{"music", "openmusic"},
		{"Ride Vehicle Editor", "ride-vehicle-editor"},
		{"rve", "ride-vehicle-editor"},
		{"RideVehicleEditor.js", "ride-vehicle-editor"},
		{"benchwarmer", "benchwarmer"},
	}
	for _, tc := range cases {
		got := cat.FindAddon(tc.query)
		if got == nil || got.ID != tc.wantID {
			t.Errorf("FindAddon(%q) = %v, want %q", tc.query, got, tc.wantID)
		}
	}

	// FindAddonExact rejects aliases and acronyms.
	if got := cat.FindAddonExact("rve"); got != nil {
		t.Fatalf("FindAddonExact(rve) = %v, want nil", got)
	}
	if got := cat.FindAddonExact("music"); got != nil {
		t.Fatalf("FindAddonExact(music) = %v, want nil", got)
	}
	if got := cat.FindAddonExact("Ride Vehicle Editor"); got == nil || got.ID != "ride-vehicle-editor" {
		t.Fatalf("FindAddonExact(Ride Vehicle Editor) = %v, want ride-vehicle-editor", got)
	}
	if got := cat.FindAddonExact("RideVehicleEditor"); got == nil || got.ID != "ride-vehicle-editor" {
		t.Fatalf("FindAddonExact(RideVehicleEditor) = %v, want ride-vehicle-editor", got)
	}

	// Mutating returned Addon slice must not mutate Catalog internals
	rve := cat.FindAddon("rve")
	rve.Targets[0] = "mutated.js"
	if cat.FindAddon("rve").Targets[0] == "mutated.js" {
		t.Fatal("expected FindAddon to return a defensive copy")
	}
}

func TestUserCatalogLayerAndQuarantine(t *testing.T) {
	t.Parallel()
	userDir := t.TempDir()

	// Write one malformed JSON file to verify quarantine.
	badPath := filepath.Join(userDir, "addon.broken.json")
	if err := os.WriteFile(badPath, []byte(`{"schema-version": 999}`), 0o644); err != nil {
		t.Fatal(err)
	}

	// Reject user entity shadowing curated addon ID or alias.
	shadowPath := filepath.Join(userDir, "addon.openmusic.json")
	shadowDoc := `{"schema-version":1,"kind":"addon","id":"openmusic","addon-type":"assetpack",` +
		`"source":{"url":"https://example.com/a.zip","mode":"zip"},"targets":["assetpack/a.parkap"]}`
	if err := os.WriteFile(shadowPath, []byte(shadowDoc), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveUserAddon(userDir, Addon{
		ID:        "openmusic",
		AddonType: AddonTypeAssetPack,
		Source: AddonSource{
			URL:  "https://example.com/a.zip",
			Mode: InstallModeZip,
		},
		Targets: []string{"assetpack/a.parkap"},
	}); err == nil {
		t.Fatal("expected SaveUserAddon to reject shadowing curated addon id")
	}
	if _, err := SaveUserAddon(userDir, Addon{
		ID:        "my-music",
		Aliases:   []string{"music"},
		AddonType: AddonTypeAssetPack,
		Source: AddonSource{
			URL:  "https://example.com/a.zip",
			Mode: InstallModeZip,
		},
		Targets: []string{"assetpack/a.parkap"},
	}); err == nil {
		t.Fatal("expected SaveUserAddon to reject shadowing curated addon alias")
	}

	// Reject custom addon with invalid SHA-256 digest
	if _, err := SaveUserAddon(userDir, Addon{
		ID:        "bad-hash",
		AddonType: AddonTypePlugin,
		Source: AddonSource{
			URL:        "https://example.com/mod.js",
			SHA256:     "short-hash",
			Mode:       InstallModeFile,
			TargetPath: "plugin/mod.js",
		},
	}); err == nil {
		t.Fatal("expected SaveUserAddon to reject malformed sha256")
	}

	// Add one valid custom plugin
	savedPath, err := SaveUserAddon(userDir, Addon{
		ID:          "custom-helper",
		DisplayName: "Custom Helper",
		AddonType:   AddonTypePlugin,
		Source: AddonSource{
			URL:        "https://example.com/custom-helper.js",
			Mode:       InstallModeFile,
			TargetPath: "plugin/custom-helper.js",
		},
	})
	if err != nil {
		t.Fatalf("SaveUserAddon: %v", err)
	}
	if _, err := os.Stat(savedPath); err != nil {
		t.Fatalf("expected saved file: %v", err)
	}

	cat, err := LoadLayered(userDir, false)
	if err != nil {
		t.Fatalf("LoadLayered non-strict: %v", err)
	}
	if len(cat.Diagnostics) != 2 {
		t.Fatalf("Diagnostics = %d, want 2 (broken + shadow)", len(cat.Diagnostics))
	}
	if got := cat.FindAddon("openmusic"); got == nil || got.Layer != LayerCurated {
		t.Fatalf("expected curated openmusic preserved, got %v", got)
	}
	if got := cat.FindAddon("custom-helper"); got == nil || got.Layer != LayerUser {
		t.Fatalf("expected custom-helper in LayerUser, got %v", got)
	}

	if _, err := LoadLayered(userDir, true); err == nil {
		t.Fatal("expected strict LoadLayered to fail on broken user file")
	}

	removed, err := RemoveUserAddon(userDir, "custom-helper")
	if err != nil || !removed {
		t.Fatalf("RemoveUserAddon = (%v, %v), want (true, nil)", removed, err)
	}

	// Verify DecodeEntityBytes schema, traversal, and personal-path checks.
	badDocs := [][]byte{
		[]byte(``),
		[]byte(`{"schema-version":1,"kind":"addon"}{"extra":1}`),
		[]byte(`{"schema-version":1,"kind":"unknown","id":"x"}`),
		[]byte(`{"schema-version":1,"kind":"addon","id":"BAD_ID","addon-type":"plugin",` +
			`"source":{"url":"https://x","mode":"file","target-path":"plugin/a.js"},"targets":["plugin/a.js"]}`),
		[]byte(`{"schema-version":1,"kind":"addon","id":"x","addon-type":"plugin",` +
			`"source":{"url":"https://x","mode":"file","target-path":"../evil.js"},"targets":["plugin/a.js"]}`),
		[]byte(`{"schema-version":1,"kind":"addon","id":"x","addon-type":"plugin",` +
			`"source":{"url":"https://x","sha256":"bad","mode":"file",` +
			`"target-path":"plugin/a.js"},"targets":["plugin/a.js"]}`),
		[]byte(`{"schema-version":1,"kind":"addon","id":"x","addon-type":"plugin",` +
			`"source":{"url":"http://example.com/mod.js","mode":"file",` +
			`"target-path":"plugin/a.js"},"targets":["plugin/a.js"]}`),
		[]byte(`{"schema-version":1,"kind":"addon","id":"x","addon-type":"plugin",` +
			`"source":{"url":"https://example.com` + `/Users/` + `alice/x","mode":"file",` +
			`"target-path":"plugin/a.js"},"targets":["plugin/a.js"]}`),
	}
	for i, doc := range badDocs {
		if _, _, err := DecodeEntityBytes(doc, "test.json", LayerCurated); err == nil {
			t.Fatalf("case %d: expected DecodeEntityBytes error", i)
		}
	}
}
