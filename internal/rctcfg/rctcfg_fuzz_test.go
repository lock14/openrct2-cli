package rctcfg

import (
	"strings"
	"testing"
)

func FuzzINIStringRoundTrip(f *testing.F) {
	seeds := []string{
		"",
		"simple",
		`with "quotes"`,
		`with \backslash\`,
		`C:\Program Files\RCT2\Data`,
		"multi\nline",
		"  padded  ",
	}
	for _, s := range seeds {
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
	base := "[general]\nuncap_fps = true\ngame_path = \"__GAME_PATH__\"\n[network]\nplayer_name = \"__USER__\"\n"
	live := "[general]\nuncap_fps = false\nwindow_width = 1920\ngame_path = \"/secret/path\"\n" +
		"[network]\nplayer_name = \"alice\"\n[sound]\naudio_device = \"Pulse\"\n"
	f.Add(base, live)
	f.Add("", "[general]\nfullscreen_width = 2560\nwindow_scale = 2\n")
	f.Add("[general]\na = 1\n", "[general]\r\na = 1\r\n; comment\r\n# hash\r\nb = 2\r\n")
	f.Add("[section]", "orphan = value\n[section]\nkey = val\nkey = val2\n")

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
