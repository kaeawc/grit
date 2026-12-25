package m2local

import (
	"strings"

	"github.com/kaeawc/grit/internal/catalog"
)

// familyPins maps a confirmed lockstep library family — keyed by
// "<group>:<module-prefix>" — to the version every member should resolve
// at. See buildFamilyPins for how a family is confirmed.
type familyPins map[string]string

// buildFamilyPins infers version-lockstep library families from the
// project's version catalog.
//
// Library families like org.jetbrains.kotlinx:kotlinx-coroutines-* and
// kotlinx-serialization-* publish every member at the same version in the
// same release. A project that pins the umbrella members it uses (e.g.
// kotlinx-coroutines-core / -android / -test) is implicitly pinning the
// whole family — but a transitive dependency can still drag in a sibling
// the project never names (kotlinx-coroutines-jdk9, -reactive, -slf4j,
// -swing) at a higher version. For Kotlin libraries that higher version
// usually carries a newer .kotlin_module metadata version than the
// project's pinned compiler can read, aborting the whole compile.
//
// A family is only recorded when the catalog declares two or more members
// sharing the same (group, two-segment module prefix) all at the same
// version. Requiring multiple agreeing members is deliberately
// conservative: it confirms the family really does move in lockstep at
// that version before we extend the pin to undeclared siblings, and it
// avoids over-grouping unrelated libraries that merely share a prefix.
func buildFamilyPins(cat *catalog.Catalog) familyPins {
	if cat == nil || len(cat.Libraries) == 0 {
		return nil
	}
	candidates := map[string]map[string]int{} // familyKey -> version -> count
	for _, lib := range cat.Libraries {
		if lib.Platform || lib.Group == "" || lib.Name == "" || lib.Version == "" {
			continue
		}
		prefix := familyModulePrefix(lib.Name)
		if prefix == "" {
			continue
		}
		key := lib.Group + ":" + prefix
		if candidates[key] == nil {
			candidates[key] = map[string]int{}
		}
		candidates[key][lib.Version]++
	}

	pins := familyPins{}
	for key, versions := range candidates {
		// A confirmed family has a single version shared by >= 2 members.
		if len(versions) != 1 {
			continue
		}
		for version, count := range versions {
			if count >= 2 {
				pins[key] = version
			}
		}
	}
	if len(pins) == 0 {
		return nil
	}
	return pins
}

// familyModulePrefix returns the first two dash-separated segments of a
// module name, which identifies its coordinate family (e.g.
// "kotlinx-coroutines-core" -> "kotlinx-coroutines",
// "kotlinx-serialization-json" -> "kotlinx-serialization"). A module with
// fewer than three segments has no distinguishable family prefix and
// returns "" so it never groups with unrelated modules.
func familyModulePrefix(module string) string {
	segments := strings.Split(module, "-")
	if len(segments) < 3 {
		return ""
	}
	return segments[0] + "-" + segments[1]
}

// versionFor returns the family-pinned version for coord, if coord belongs
// to a confirmed lockstep family. coord belongs to family (group, prefix)
// when it shares the group and its module is the prefix or begins with
// "<prefix>-".
func (f familyPins) versionFor(group, module string) (string, bool) {
	if len(f) == 0 {
		return "", false
	}
	prefix := familyModulePrefix(module)
	if prefix == "" {
		return "", false
	}
	v, ok := f[group+":"+prefix]
	return v, ok
}
