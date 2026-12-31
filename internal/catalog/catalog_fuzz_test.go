package catalog

import (
	"strings"
	"testing"

	"github.com/lock14/openrct2-cli/internal/fsutil"
)

var decodeEntityFuzzSeeds = [][]byte{
	[]byte(`{
		"schema-version": 1,
		"kind": "channel",
		"id": "release",
		"display-name": "Release"
	}`),
	[]byte(`{
		"schema-version": 1,
		"kind": "addon",
		"id": "benchwarmer",
		"display-name": "Benchwarmer",
		"addon-type": "plugin",
		"version": "1.0.0",
		"source": {
			"url": "https://example.com/benchwarmer.js",
			"sha256": "` + strings.Repeat("a", 64) + `",
			"mode": "file",
			"target-path": "plugin/benchwarmer.js"
		},
		"targets": ["plugin/benchwarmer.js"]
	}`),
	[]byte(`{}`),
	[]byte(`{"schema-version": 1, "kind": "addon"} trailing`),
	[]byte("\xef\xbb\xbfinvalid"),
}

func FuzzDecodeEntityBytes(f *testing.F) {
	for _, s := range decodeEntityFuzzSeeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		ch, ad, err := DecodeEntityBytes(data, "fuzz.json", LayerUser)
		if err != nil {
			return
		}
		switch {
		case ch != nil:
			encoded, encErr := fsutil.EncodeJSONIndent(ch)
			if encErr != nil {
				t.Fatalf("EncodeJSONIndent(channel) failed: %v", encErr)
			}
			ch2, _, decErr := DecodeEntityBytes(encoded, "fuzz2.json", LayerUser)
			if decErr != nil {
				t.Fatalf("round-trip DecodeEntityBytes(channel) failed: %v", decErr)
			}
			if ch2.ID != ch.ID {
				t.Fatalf("round-trip channel ID mismatch: got %q, want %q", ch2.ID, ch.ID)
			}
		case ad != nil:
			encoded, encErr := fsutil.EncodeJSONIndent(ad)
			if encErr != nil {
				t.Fatalf("EncodeJSONIndent(addon) failed: %v", encErr)
			}
			_, ad2, decErr := DecodeEntityBytes(encoded, "fuzz2.json", LayerUser)
			if decErr != nil {
				t.Fatalf("round-trip DecodeEntityBytes(addon) failed: %v", decErr)
			}
			if ad2.ID != ad.ID {
				t.Fatalf("round-trip addon ID mismatch: got %q, want %q", ad2.ID, ad.ID)
			}
		default:
			t.Fatal("DecodeEntityBytes returned nil channel, nil addon, and nil error")
		}
	})
}

func TestFuzzDecodeEntityBytes_SeedReachability(t *testing.T) {
	t.Parallel()

	var sawChannel, sawAddon, sawRejected bool
	for _, data := range decodeEntityFuzzSeeds {
		ch, ad, err := DecodeEntityBytes(data, "seed.json", LayerUser)
		if err != nil {
			sawRejected = true
			continue
		}
		switch {
		case ch != nil:
			sawChannel = true
		case ad != nil:
			sawAddon = true
		default:
			t.Fatal("DecodeEntityBytes returned nil channel, nil addon, and nil error")
		}
	}
	if !sawChannel || !sawAddon || !sawRejected {
		t.Fatalf(
			"decodeEntityFuzzSeeds coverage incomplete: channel=%v addon=%v rejected=%v",
			sawChannel, sawAddon, sawRejected,
		)
	}
}

func FuzzFindAddonConsistency(f *testing.F) {
	cat, err := LoadCurated()
	if err != nil {
		f.Fatalf("LoadCurated: %v", err)
	}
	seeds := []string{
		"",
		"   ",
		"openmusic",
		"opensound",
		"benchwarmer",
		"rve",
		"nonexistent",
	}
	for _, ad := range cat.Addons {
		seeds = append(seeds, ad.ID, ad.DisplayName)
		seeds = append(seeds, ad.Aliases...)
		seeds = append(seeds, ad.Targets...)
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, query string) {
		_ = NormalizeQuery(query)
		exact := cat.FindAddonExact(query)
		if exact == nil {
			return
		}
		found := cat.FindAddon(exact.ID)
		if found == nil || found.ID != exact.ID {
			t.Fatalf("FindAddonExact(%q) returned %q, but FindAddon(%q) returned %v",
				query, exact.ID, exact.ID, found)
		}
	})
}

func TestFuzzFindAddonConsistency_SeedReachability(t *testing.T) {
	t.Parallel()

	cat, err := LoadCurated()
	if err != nil {
		t.Fatalf("LoadCurated: %v", err)
	}
	seeds := []string{"", "   ", "openmusic", "opensound", "benchwarmer", "rve", "nonexistent"}
	for _, ad := range cat.Addons {
		seeds = append(seeds, ad.ID, ad.DisplayName)
	}
	var sawFound, sawMiss bool
	for _, q := range seeds {
		exact := cat.FindAddonExact(q)
		if exact == nil {
			sawMiss = true
			continue
		}
		found := cat.FindAddon(exact.ID)
		if found == nil || found.ID != exact.ID {
			t.Fatalf("FindAddonExact(%q) = %q, FindAddon(%q) = %v", q, exact.ID, exact.ID, found)
		}
		sawFound = true
	}
	if !sawFound || !sawMiss {
		t.Fatalf("FindAddon seed coverage incomplete: found=%v miss=%v", sawFound, sawMiss)
	}
}
