//go:build !race

// The guard's own tests: what it says of a count that moved, and that it
// measures the cases the benchmarks do.

package main

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestACaseThatAllocatesMoreIsAProblem(t *testing.T) {
	want := costs{"Router/tug": {Allocs: 3, Bytes: 208}}
	for _, c := range []struct {
		why      string
		got      costs
		problems []string
	}{
		{"the same counts", costs{"Router/tug": {Allocs: 3, Bytes: 208}}, nil},
		{"an allocation more", costs{"Router/tug": {Allocs: 4, Bytes: 208}},
			[]string{"Router/tug allocates 4 times a request, where cost.json has 3"}},
		{"an allocation fewer", costs{"Router/tug": {Allocs: 2, Bytes: 208}},
			[]string{"Router/tug allocates 2 times a request, where cost.json has 3"}},
		{"bytes within a fiftieth", costs{"Router/tug": {Allocs: 3, Bytes: 212}}, nil},
		{"bytes past a fiftieth", costs{"Router/tug": {Allocs: 3, Bytes: 240}},
			[]string{"Router/tug allocates 240 bytes a request, where cost.json has 208"}},
		{"bytes a fiftieth lower", costs{"Router/tug": {Allocs: 3, Bytes: 160}},
			[]string{"Router/tug allocates 160 bytes a request, where cost.json has 208"}},
		{"a case that's new", costs{"Router/tug": {Allocs: 3, Bytes: 208}, "Router/other": {Allocs: 1, Bytes: 8}},
			[]string{"Router/other is a case cost.json doesn't have, at 1 allocations and 8 bytes"}},
		{"a case that's gone", costs{},
			[]string{"Router/tug is a case cost.json has that the benchmarks no longer measure"}},
	} {
		got := moved(want, c.got)
		if len(got) != len(c.problems) {
			t.Errorf("%s: %q, want %q", c.why, got, c.problems)
			continue
		}
		for i, p := range c.problems {
			if got[i] != p {
				t.Errorf("%s: %q, want %q", c.why, got[i], p)
			}
		}
	}
}

func TestAPlatformWithNoCountsFailsOnlyInCI(t *testing.T) {
	t.Setenv("CI", "")
	if inCI() {
		t.Error("a run with CI empty is taken for CI's, so a machine without an entry would fail")
	}
	t.Setenv("CI", "true")
	if !inCI() {
		t.Error("a run with CI set isn't taken for CI's, so a platform it doesn't hold would skip there")
	}
}

func TestEveryPlatformKeptAgreesOnWhatARequestAllocates(t *testing.T) {
	kept, err := readCosts()
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) < 2 {
		t.Skipf("%s has one platform; nothing to compare", costFile)
	}
	// The counts are the build's, not the machine's, so every platform in
	// the file should allocate the same number of times a request; the
	// bytes may differ, which is why they're held loosely.
	var first string
	for _, p := range slices.Sorted(maps.Keys(kept)) {
		if first == "" {
			first = p
			continue
		}
		for _, name := range slices.Sorted(maps.Keys(kept[first])) {
			a, b := kept[first][name], kept[p][name]
			if a.Allocs != b.Allocs {
				t.Errorf("%s allocates %d times on %s and %d on %s", name, a.Allocs, first, b.Allocs, p)
			}
		}
	}
}

func TestAPlatformIsItsOSArchitectureAndGo(t *testing.T) {
	p := platform()
	if strings.Count(p, "/") != 1 || !strings.Contains(p, " go1.") || strings.Count(p, ".") != 1 {
		t.Errorf("platform() = %q, want an OS/architecture and a Go of two numbers, as darwin/arm64 go1.26", p)
	}
}

func TestTheGuardMeasuresTheBenchmarksCases(t *testing.T) {
	var names []string
	for _, c := range costCases(t) {
		names = append(names, c.name)
	}
	want := []string{
		"Router/ServeMux", "Router/tug",
		"Inertia/visit/tug, App", "Inertia/first visit/tug, App",
		"Inertia/visit/tug's inertia, ServeMux", "Inertia/first visit/tug's inertia, ServeMux",
	}
	if len(names) != len(want) {
		t.Fatalf("the guard measures %q, want %q", names, want)
	}
	for i, n := range want {
		if names[i] != n {
			t.Errorf("case %d is %q, want %q", i, names[i], n)
		}
	}
}
