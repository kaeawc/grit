package m2local

import (
	"testing"

	"github.com/kaeawc/grit/internal/catalog"
)

func TestFamilyModulePrefix(t *testing.T) {
	cases := map[string]string{
		"kotlinx-coroutines-core":     "kotlinx-coroutines",
		"kotlinx-coroutines-jdk9":     "kotlinx-coroutines",
		"kotlinx-serialization-json":  "kotlinx-serialization",
		"kotlinx-coroutines-test-jvm": "kotlinx-coroutines",
		"coil-compose":                "", // only two segments
		"guava":                       "", // one segment
		"":                            "",
	}
	for module, want := range cases {
		if got := familyModulePrefix(module); got != want {
			t.Errorf("familyModulePrefix(%q): got %q want %q", module, got, want)
		}
	}
}

func TestBuildFamilyPinsConfirmsLockstepFamily(t *testing.T) {
	cat := &catalog.Catalog{Libraries: map[string]catalog.Library{
		// 3 coroutines members all at 1.9.0 -> confirmed family.
		"a": {Group: "org.jetbrains.kotlinx", Name: "kotlinx-coroutines-core", Version: "1.9.0"},
		"b": {Group: "org.jetbrains.kotlinx", Name: "kotlinx-coroutines-android", Version: "1.9.0"},
		"c": {Group: "org.jetbrains.kotlinx", Name: "kotlinx-coroutines-test", Version: "1.9.0"},
		// A lone serialization member -> not enough evidence (< 2).
		"d": {Group: "org.jetbrains.kotlinx", Name: "kotlinx-serialization-json", Version: "1.7.0"},
	}}
	pins := buildFamilyPins(cat)
	if got, ok := pins["org.jetbrains.kotlinx:kotlinx-coroutines"]; !ok || got != "1.9.0" {
		t.Fatalf("coroutines family: got %q ok=%v want 1.9.0", got, ok)
	}
	if _, ok := pins["org.jetbrains.kotlinx:kotlinx-serialization"]; ok {
		t.Fatalf("single-member family must not be confirmed")
	}
}

func TestBuildFamilyPinsSkipsMixedVersionFamily(t *testing.T) {
	// The project itself uses two different versions of the family, so it
	// is NOT lockstep — do not invent a pin.
	cat := &catalog.Catalog{Libraries: map[string]catalog.Library{
		"a": {Group: "g", Name: "widget-core", Version: "1.0.0"},
		"b": {Group: "g", Name: "widget-extra", Version: "2.0.0"},
	}}
	if pins := buildFamilyPins(cat); len(pins) != 0 {
		t.Fatalf("mixed-version family must not be pinned, got %v", pins)
	}
}

func TestBuildFamilyPinsSkipsPlatformAndVersionless(t *testing.T) {
	cat := &catalog.Catalog{Libraries: map[string]catalog.Library{
		"bom1": {Group: "g", Name: "widget-bom", Version: "1.0.0", Platform: true},
		"bom2": {Group: "g", Name: "widget-platform", Version: "1.0.0", Platform: true},
		"v1":   {Group: "g", Name: "thing-core", Version: ""},
		"v2":   {Group: "g", Name: "thing-extra", Version: ""},
	}}
	if pins := buildFamilyPins(cat); len(pins) != 0 {
		t.Fatalf("platform/versionless libs must not form a family, got %v", pins)
	}
}

func TestFamilyPinsVersionForMatchesSiblings(t *testing.T) {
	pins := familyPins{"org.jetbrains.kotlinx:kotlinx-coroutines": "1.9.0"}
	cases := []struct {
		group, module string
		want          string
		ok            bool
	}{
		{"org.jetbrains.kotlinx", "kotlinx-coroutines-jdk9", "1.9.0", true},
		{"org.jetbrains.kotlinx", "kotlinx-coroutines-reactive", "1.9.0", true},
		{"org.jetbrains.kotlinx", "kotlinx-coroutines-core-jvm", "1.9.0", true},
		{"org.jetbrains.kotlinx", "kotlinx-serialization-json", "", false}, // different family
		{"com.other", "kotlinx-coroutines-jdk9", "", false},                // different group
		{"org.jetbrains.kotlinx", "coil-compose", "", false},               // no family prefix
	}
	for _, tc := range cases {
		got, ok := pins.versionFor(tc.group, tc.module)
		if ok != tc.ok || got != tc.want {
			t.Errorf("versionFor(%s, %s): got (%q,%v) want (%q,%v)", tc.group, tc.module, got, ok, tc.want, tc.ok)
		}
	}
}
