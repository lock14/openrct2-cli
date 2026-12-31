package rctcfg

import (
	"strings"
	"testing"
)

var iniStringFuzzSeeds = []string{
	"",
	"simple",
	`with "quotes"`,
	`with \backslash\`,
	`C:\Program Files\RCT2\Data`,
	"multi\nline",
	"  padded  ",
}

var iniOverlayFuzzSeeds = []struct {
	baseText string
	liveText string
}{
	{
		baseText: "[general]\nuncap_fps = true\ngame_path = \"__GAME_PATH__\"\n" +
			"[network]\nplayer_name = \"__USER__\"\n",
		liveText: "[general]\nuncap_fps = false\nwindow_width = 1920\ngame_path = \"/secret/path\"\n" +
			"[network]\nplayer_name = \"alice\"\n[sound]\naudio_device = \"Pulse\"\n",
	},
	{"", "[general]\nfullscreen_width = 2560\nwindow_scale = 2\n"},
	{"[general]\na = 1\n", "[general]\r\na = 1\r\n; comment\r\n# hash\r\nb = 2\r\n"},
	{"[section]", "orphan = value\n[section]\nkey = val\nkey = val2\n"},
	{"[general]\na = 1\n", "[general]\na = 1\n"},
}

func FuzzINIStringRoundTrip(f *testing.F) {
	for _, s := range iniStringFuzzSeeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, s string) {
		quoted := FormatINIString(s)
		if !strings.HasPrefix(quoted, `"`) || !strings.HasSuffix(quoted, `"`) {
			t.Fatalf("FormatINIString(%q) = %q missing surrounding quotes", s, quoted)
		}
		got := UnquoteINIString(quoted)
		if got != s {
			t.Fatalf("UnquoteINIString(FormatINIString(%q)) = %q", s, got)
		}
	})
}

func FuzzINIOverlaysAndDiff(f *testing.F) {
	for _, seed := range iniOverlayFuzzSeeds {
		f.Add(seed.baseText, seed.liveText)
	}

	f.Fuzz(func(t *testing.T, baseText, liveText string) {
		_, _ = ParseINISections(liveText)
		overlay, count := extractConfigINIOverlay(baseText, liveText)
		if count > 0 {
			ovSecs, ovEntries := ParseINISections(overlay)
			for _, sec := range ovSecs {
				for _, entry := range ovEntries[sec] {
					if isMachineINIKey(sec, entry.Key) {
						t.Fatalf("extractConfigINIOverlay leaked machine key [%s] %s", sec, entry.Key)
					}
				}
			}
		}

		sanitized := SanitizeConfigINI(liveText)
		if v, ok := GetINIValue(sanitized, "general", "game_path"); !ok || v != `"__GAME_PATH__"` {
			t.Fatalf("SanitizeConfigINI game_path = (%q, %v), want placeholder", v, ok)
		}
		if v, ok := GetINIValue(sanitized, "general", "fullscreen_width"); !ok || v != "__FULLSCREEN_WIDTH__" {
			t.Fatalf("SanitizeConfigINI fullscreen_width = (%q, %v), want placeholder", v, ok)
		}
		if v, ok := GetINIValue(sanitized, "network", "player_name"); !ok || v != `"__USER__"` {
			t.Fatalf("SanitizeConfigINI player_name = (%q, %v), want placeholder", v, ok)
		}
	})
}

func TestFuzzRctcfg_SeedReachability(t *testing.T) {
	t.Parallel()

	var sawEmpty, sawQuote, sawBackslash, sawNewline bool
	for _, s := range iniStringFuzzSeeds {
		if s == "" {
			sawEmpty = true
		}
		if strings.Contains(s, `"`) {
			sawQuote = true
		}
		if strings.Contains(s, `\`) {
			sawBackslash = true
		}
		if strings.Contains(s, "\n") {
			sawNewline = true
		}
		if got := UnquoteINIString(FormatINIString(s)); got != s {
			t.Fatalf("INI round-trip failed for %q: got %q", s, got)
		}
	}
	if !sawEmpty || !sawQuote || !sawBackslash || !sawNewline {
		t.Fatalf(
			"iniStringFuzzSeeds coverage incomplete: empty=%v quote=%v backslash=%v newline=%v",
			sawEmpty, sawQuote, sawBackslash, sawNewline,
		)
	}

	var sawOverlay, sawNoOverlay, sawSanitized bool
	for _, seed := range iniOverlayFuzzSeeds {
		overlay, count := extractConfigINIOverlay(seed.baseText, seed.liveText)
		if count > 0 {
			sawOverlay = true
			ovSecs, ovEntries := ParseINISections(overlay)
			for _, sec := range ovSecs {
				for _, entry := range ovEntries[sec] {
					if isMachineINIKey(sec, entry.Key) {
						t.Fatalf("extractConfigINIOverlay leaked machine key [%s] %s", sec, entry.Key)
					}
				}
			}
		} else {
			sawNoOverlay = true
		}
		sanitized := SanitizeConfigINI(seed.liveText)
		if v, ok := GetINIValue(sanitized, "general", "game_path"); ok && v == `"__GAME_PATH__"` {
			sawSanitized = true
		}
	}
	if !sawOverlay || !sawNoOverlay || !sawSanitized {
		t.Fatalf(
			"iniOverlayFuzzSeeds coverage incomplete: overlay=%v noOverlay=%v sanitized=%v",
			sawOverlay, sawNoOverlay, sawSanitized,
		)
	}
}
