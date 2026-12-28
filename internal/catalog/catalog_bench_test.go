package catalog

import "testing"

func BenchmarkLoadCurated(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, err := LoadCurated(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFindAddon(b *testing.B) {
	cat, err := LoadCurated()
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		_ = cat.FindAddon("Ride Vehicle Editor")
		_ = cat.FindAddon("rve")
		_ = cat.FindAddon("openmusic")
	}
}

func BenchmarkFindAddonExact(b *testing.B) {
	cat, err := LoadCurated()
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		_ = cat.FindAddonExact("ride-vehicle-editor")
		_ = cat.FindAddonExact("Ride Vehicle Editor")
		_ = cat.FindAddonExact("openmusic")
	}
}

func BenchmarkNormalizeQuery(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		_ = NormalizeQuery("Soft Guest Cap Calculator (v2.0.3)")
	}
}
