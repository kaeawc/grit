package m2local

import (
	"testing"

	"github.com/kaeawc/grit/internal/catalog"
)

// TestResolveClosureFamilyPinDowngradesUndeclaredSibling is the
// kotlinx-coroutines regression: the catalog pins coroutines-core and
// -android at 1.9.0, a module pulls in coroutines-jdk9 transitively at
// 1.11.0 (never declared), and the family pin must downgrade jdk9 to
// 1.9.0 so its Kotlin metadata stays compatible with the project's
// compiler.
func TestResolveClosureFamilyPinDowngradesUndeclaredSibling(t *testing.T) {
	cacheRoot := t.TempDir()
	group := "org.jetbrains.kotlinx"

	// Declared family members (also staged on disk).
	writeFixtureModuleAndJar(t, cacheRoot, group, "kotlinx-coroutines-core", "1.9.0", nil)
	writeFixtureModuleAndJar(t, cacheRoot, group, "kotlinx-coroutines-android", "1.9.0", nil)
	// Undeclared sibling at the catalog version (the one the pin should pick).
	writeFixtureModuleAndJar(t, cacheRoot, group, "kotlinx-coroutines-jdk9", "1.9.0", nil)
	// Higher transitive version of the sibling (what a dep wants).
	writeFixtureModuleAndJar(t, cacheRoot, group, "kotlinx-coroutines-jdk9", "1.11.0", nil)
	// A library that transitively requires the higher jdk9.
	writeFixtureModuleAndJar(t, cacheRoot, "com.example", "uses-coroutines", "1.0.0",
		[]dep{{group, "kotlinx-coroutines-jdk9", "1.11.0"}})

	cat := &catalog.Catalog{Libraries: map[string]catalog.Library{
		"core":    {Group: group, Name: "kotlinx-coroutines-core", Version: "1.9.0"},
		"android": {Group: group, Name: "kotlinx-coroutines-android", Version: "1.9.0"},
	}}
	resolver := New(cacheRoot, t.TempDir(), nil, cat)
	resolver.resetReport()

	jars, _, err := resolver.resolveClosure([]Coordinate{
		{Group: group, Module: "kotlinx-coroutines-core", Version: "1.9.0"},
		{Group: "com.example", Module: "uses-coroutines", Version: "1.0.0"},
	})
	if err != nil {
		t.Fatalf("resolveClosure: %v", err)
	}

	if containsJar(jars, "kotlinx-coroutines-jdk9-1.11.0.jar") {
		t.Fatalf("undeclared sibling must be downgraded; got 1.11.0 in %v", jars)
	}
	if !containsJar(jars, "kotlinx-coroutines-jdk9-1.9.0.jar") {
		t.Fatalf("expected family-pinned jdk9 1.9.0 in %v", jars)
	}

	var familyPinned *ResolutionConflict
	for i := range resolver.snapshotReport().Conflicts {
		c := &resolver.snapshotReport().Conflicts[i]
		if c.Module == group+":kotlinx-coroutines-jdk9" && c.Reason == "family_pin" {
			familyPinned = c
			break
		}
	}
	if familyPinned == nil {
		t.Fatalf("expected a family_pin conflict for jdk9, got %#v", resolver.snapshotReport().Conflicts)
	}
	if familyPinned.Selected != "1.9.0" || familyPinned.Discarded != "1.11.0" {
		t.Fatalf("unexpected family_pin conflict: %#v", familyPinned)
	}
}
