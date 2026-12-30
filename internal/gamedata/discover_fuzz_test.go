package gamedata

import (
	"strings"
	"testing"
)

func FuzzParseVDFPaths(f *testing.F) {
	seeds := []string{
		"",
		`"libraryfolders" { "0" { "path" "/steam/lib" } }`,
		"  \"path\"  \"C:\\\\Program Files (x86)\\\\Steam\"\n",
		"\"path\" \"   \"\n",
		"\"other\" \"/ignored\"\n",
		strings.Repeat("\"path\" \"a\"\n", 300),
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, raw string) {
		paths := ParseVDFPaths(strings.NewReader(raw))
		for _, p := range paths {
			if strings.TrimSpace(p) == "" {
				t.Fatalf("ParseVDFPaths returned blank path for input %q", raw)
			}
		}
	})
}

func FuzzParseWindowsRegPaths(f *testing.F) {
	seeds := []string{
		"",
		"    path    REG_SZ    C:\\GOG Games\\RollerCoaster Tycoon 2\n",
		"    InstallPath    REG_EXPAND_SZ    \"D:\\Games\\RCT2\"\n",
		"    Empty    REG_SZ    \"\"\n",
		"    NoMatch    REG_DWORD    0x1\n",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, raw string) {
		paths := parseWindowsRegPaths(raw)
		for _, p := range paths {
			if strings.TrimSpace(p) == "" {
				t.Fatalf("parseWindowsRegPaths returned blank path for input %q", raw)
			}
		}
	})
}
