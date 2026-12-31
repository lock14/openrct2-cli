package gamedata

import (
	"strings"
	"testing"
)

var vdfFuzzSeeds = []string{
	"",
	`"libraryfolders" { "0" { "path" "/steam/lib" } }`,
	"  \"path\"  \"C:\\\\Program Files (x86)\\\\Steam\"\n",
	"\"path\" \"   \"\n",
	"\"other\" \"/ignored\"\n",
	strings.Repeat("\"path\" \"a\"\n", 300),
}

var winRegFuzzSeeds = []string{
	"",
	"    path    REG_SZ    C:\\GOG Games\\RollerCoaster Tycoon 2\n",
	"    InstallPath    REG_EXPAND_SZ    \"D:\\Games\\RCT2\"\n",
	"    Empty    REG_SZ    \"\"\n",
	"    NoMatch    REG_DWORD    0x1\n",
}

func FuzzParseVDFPaths(f *testing.F) {
	for _, s := range vdfFuzzSeeds {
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
	for _, s := range winRegFuzzSeeds {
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

func TestFuzzDiscover_SeedReachability(t *testing.T) {
	t.Parallel()

	var sawVDFParsed, sawVDFEmpty bool
	for _, raw := range vdfFuzzSeeds {
		if len(ParseVDFPaths(strings.NewReader(raw))) > 0 {
			sawVDFParsed = true
		} else {
			sawVDFEmpty = true
		}
	}
	if !sawVDFParsed || !sawVDFEmpty {
		t.Fatalf("vdfFuzzSeeds coverage incomplete: parsed=%v empty=%v", sawVDFParsed, sawVDFEmpty)
	}

	var sawRegParsed, sawRegEmpty bool
	for _, raw := range winRegFuzzSeeds {
		if len(parseWindowsRegPaths(raw)) > 0 {
			sawRegParsed = true
		} else {
			sawRegEmpty = true
		}
	}
	if !sawRegParsed || !sawRegEmpty {
		t.Fatalf("winRegFuzzSeeds coverage incomplete: parsed=%v empty=%v", sawRegParsed, sawRegEmpty)
	}
}
