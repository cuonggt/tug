//go:build !race

// What a request costs, held to cost.json. The race detector allocates of
// its own, so this file isn't built under -race, and CI runs it without
// the flag; a guard that compiled away under the flag CI happens to use
// would watch nothing.

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// The benchmarks say how long a request takes and what it allocates. A
// time is of one machine on one day, and a count is of the build: the same
// build allocates the same number of times on every run, as M77 found,
// where its rate had fallen a fifth. So the counts are kept, and a change
// to one is a line of a diff rather than something found months later by
// hand.
//
//	go test -run Cost ./...              # the counts, against cost.json
//	go test -run Cost -update ./...      # cost.json again, for this platform
const costFile = "cost.json"

var update = flag.Bool("update", false, "write "+costFile+" for this platform from this run")

// A cost is what one request through one of the benchmarks' cases
// allocates: how many times, and how much. Its times aren't here; nothing
// is held to them.
type cost struct {
	Allocs int64 `json:"allocs"`
	Bytes  int64 `json:"bytes"`
}

// costs are the cases' costs by name, as cost.json keeps them under the
// platform they were measured on.
type costs map[string]cost

// platform is what a count is of, since the architecture and the Go can
// each move one: "darwin/arm64 go1.26". The Go's patch is left out, as a
// patch release rarely changes a count, and the file is written again when
// one does.
func platform() string {
	v := strings.TrimPrefix(runtime.Version(), "go")
	if major, rest, ok := strings.Cut(v, "."); ok {
		minor, _, _ := strings.Cut(rest, ".")
		v = major + "." + minor
	}
	return fmt.Sprintf("%s/%s go%s", runtime.GOOS, runtime.GOARCH, v)
}

// inCI says whether this is a run of CI's, which every runner says by
// `CI`, as GitHub's does: there, a platform the file doesn't have is a
// failure rather than a skip.
func inCI() bool { return os.Getenv("CI") != "" }

// A costCase is one case of the benchmarks, named as go test -bench names
// it, so that a failure says which line of which table moved.
type costCase struct {
	name    string
	handler http.Handler
	req     *http.Request
}

// costCases are the cases the benchmarks measure, through the same
// routers, adapters and requests, so the counts are of what the tables
// say.
func costCases(tb testing.TB) []costCase {
	tb.Helper()
	var cases []costCase
	for _, rt := range routers() {
		cases = append(cases, costCase{"Router/" + rt.name, rt.handler, httptest.NewRequest("GET", "/posts/42", nil)})
	}
	for _, a := range adapters(tb) {
		version := pageOf(tb, a.handler, firstVisit()).Version
		cases = append(cases,
			costCase{"Inertia/visit/" + a.name, a.handler, visit(version)},
			costCase{"Inertia/first visit/" + a.name, a.handler, firstVisit()})
	}
	return cases
}

func TestWhatARequestCosts(t *testing.T) {
	kept, err := readCosts()
	if err != nil {
		t.Fatal(err)
	}
	here := platform()

	// Measured before the platform is looked for, so that a run which has
	// nothing to hold its counts to still says what they are: a platform
	// tug isn't developed on, as CI's, is added from its own log.
	got := costs{}
	for _, c := range costCases(t) {
		r := testing.Benchmark(func(b *testing.B) { serve(b, c.handler, c.req) })
		got[c.name] = cost{Allocs: r.AllocsPerOp(), Bytes: r.AllocedBytesPerOp()}
		t.Logf("%-44s %3d allocations, %6d bytes, %8.1f ns", c.name, r.AllocsPerOp(), r.AllocedBytesPerOp(), float64(r.NsPerOp()))
	}

	want, ok := kept[here]
	if !ok && !*update {
		// Where CI measures, the file has to have the counts, or the guard
		// would go on skipping and watch nothing, which is what it's for; a
		// developer's own machine skips until it has an entry of its own.
		if inCI() {
			t.Fatalf("%s has no counts for %s, which CI holds to them: add them from the counts above", costFile, here)
		}
		t.Skipf("%s has no counts for %s, so this run holds nothing: add them from the counts above, or run go test -run Cost -update ./... here", costFile, here)
	}

	if *update {
		kept[here] = got
		if err := writeCosts(kept); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s for %s", costFile, here)
		return
	}
	for _, p := range moved(want, got) {
		t.Errorf("%s; run go test -run Cost -update ./... when the change is meant", p)
	}
}

// moved says how a run's counts differ from the ones kept: a request that
// allocates more is what the guard is for, and one that allocates less
// fails too, so the kept counts stay true and a later rise can't hide
// behind a fall nobody wrote down. Bytes are held within a fiftieth, since
// a byte count moves with a string's length where a count of allocations
// doesn't.
func moved(want, got costs) []string {
	var problems []string
	for _, name := range slices.Sorted(maps.Keys(got)) {
		g := got[name]
		w, ok := want[name]
		if !ok {
			problems = append(problems, fmt.Sprintf("%s is a case %s doesn't have, at %d allocations and %d bytes", name, costFile, g.Allocs, g.Bytes))
			continue
		}
		if g.Allocs != w.Allocs {
			problems = append(problems, fmt.Sprintf("%s allocates %d times a request, where %s has %d", name, g.Allocs, costFile, w.Allocs))
		}
		if d := g.Bytes - w.Bytes; d > w.Bytes/50 || -d > w.Bytes/50 {
			problems = append(problems, fmt.Sprintf("%s allocates %d bytes a request, where %s has %d", name, g.Bytes, costFile, w.Bytes))
		}
	}
	for _, name := range slices.Sorted(maps.Keys(want)) {
		if _, ok := got[name]; !ok {
			problems = append(problems, fmt.Sprintf("%s is a case %s has that the benchmarks no longer measure", name, costFile))
		}
	}
	return problems
}

func readCosts() (map[string]costs, error) {
	b, err := os.ReadFile(costFile)
	if os.IsNotExist(err) {
		return map[string]costs{}, nil
	}
	if err != nil {
		return nil, err
	}
	var kept map[string]costs
	if err := json.Unmarshal(b, &kept); err != nil {
		return nil, fmt.Errorf("%s: %w", costFile, err)
	}
	return kept, nil
}

func writeCosts(kept map[string]costs) error {
	b, err := json.MarshalIndent(kept, "", "\t")
	if err != nil {
		return err
	}
	return os.WriteFile(costFile, append(b, '\n'), 0o644)
}
