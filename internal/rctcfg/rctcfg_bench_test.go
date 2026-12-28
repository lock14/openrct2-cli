package rctcfg

import (
	"testing"

	"github.com/lock14/openrct2-cli/internal/display"
)

func BenchmarkRenderConfigINI(b *testing.B) {
	opts := RenderOptions{
		Display:    display.BuildInfo(2560, 1440),
		RCT2Path:   "/games/RCT2",
		RCT1Path:   "/games/RCT1",
		SaveDir:    "/saves",
		PlayerName: "Builder",
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := RenderConfigINI(opts); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSetINIValues(b *testing.B) {
	base := "[general]\nuncap_fps = true\ngame_path = \"\"\nrct1_path = \"\"\n[network]\nplayer_name = \"Player\"\n"
	updates := map[string]string{
		"game_path":    `"/games/RCT2"`,
		"rct1_path":    `"/games/RCT1"`,
		"window_scale": "1.500000",
	}
	b.ReportAllocs()
	for b.Loop() {
		_ = SetINIValues(base, "general", updates)
	}
}

func BenchmarkComputeLineDiff(b *testing.B) {
	exp := []string{"[general]", "a = 1", "b = 2", "c = 3", "d = 4", "e = 5"}
	act := []string{"[general]", "a = 1", "b = 9", "c = 3", "extra = true", "d = 4", "e = 5"}
	b.ReportAllocs()
	for b.Loop() {
		_ = computeLineDiff(exp, act)
	}
}
