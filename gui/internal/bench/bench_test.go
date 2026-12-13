package bench

import (
	"testing"
)

// The comm field can contain spaces and parentheses, so parseStat must find the last one.
const testStat = "1287 (some process (1)) R 1 1287 1287 0 -1 4194560 100 0 0 3 5 6 7 0 0 0 0"

func TestParseStat(t *testing.T) {
	pid, ppid, ticks, ok := parseStat(testStat)
	if !ok {
		t.Fatal("parseStat failed")
	}
	if pid != 1287 {
		t.Errorf("pid = %d, want 1287", pid)
	}
	if ppid != 1 {
		t.Errorf("ppid = %d, want 1", ppid)
	}
	if ticks != 11 {
		t.Errorf("ticks = %v, want 11", ticks)
	}
}

func TestParseStatErrors(t *testing.T) {
	for _, stat := range []string{
		"",
		"no parenthesis",
		"1287 (a b) R 1 2",
	} {
		if _, _, _, ok := parseStat(stat); ok {
			t.Errorf("parseStat(%q) succeeded, want failure", stat)
		}
	}
}

func TestReadRSS(t *testing.T) {
	// Pid 0 never exists, so the read must fail.
	if _, ok := readRSS(0); ok {
		t.Error("readRSS(0) succeeded, want failure")
	}
}

func TestDescendants(t *testing.T) {
	ppids := map[int32]int32{
		2: 1,
		3: 1,
		4: 2,
		5: 9, // Unrelated branch.
	}
	tree := descendants(1, ppids)
	for _, pid := range []int32{1, 2, 3, 4} {
		if _, ok := tree[pid]; !ok {
			t.Errorf("pid %d missing from descendants", pid)
		}
	}
	if len(tree) != 4 {
		t.Errorf("len(descendants) = %d, want 4", len(tree))
	}
}
