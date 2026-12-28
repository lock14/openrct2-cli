package gamedata

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func BenchmarkParseVDFPaths(b *testing.B) {
	sample := `"libraryfolders"
{
	"0" { "path" "/var/games/Steam" }
	"1" { "path" "/mnt/games/SteamLibrary" }
}`
	b.ReportAllocs()
	for b.Loop() {
		_ = ParseVDFPaths(strings.NewReader(sample))
	}
}

func BenchmarkDiscover(b *testing.B) {
	tmp := b.TempDir()
	rct2Dir := filepath.Join(tmp, "steamapps", "common", "Roller Coaster Tycoon 2")
	_ = os.MkdirAll(filepath.Join(rct2Dir, "Data"), 0o755)
	_ = os.MkdirAll(filepath.Join(rct2Dir, "ObjData"), 0o755)
	_ = os.WriteFile(filepath.Join(rct2Dir, "Data", "g1.dat"), []byte("g1"), 0o644)

	roots := []string{tmp}
	b.ReportAllocs()
	for b.Loop() {
		_ = Discover(roots)
	}
}
