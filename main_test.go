package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunRejectsUnknownStage(t *testing.T) {
	var stderr bytes.Buffer
	code := run([]string{"frobnicate"}, &stderr)
	if code == 0 {
		t.Fatal("run accepted an unknown stage")
	}
	if !strings.Contains(stderr.String(), "frobnicate") {
		t.Errorf("error did not name the unknown stage; stderr was:\n%s", stderr.String())
	}
}

func TestRunWithoutArgsPrintsUsage(t *testing.T) {
	var stderr bytes.Buffer
	code := run(nil, &stderr)
	if code == 0 {
		t.Fatal("run with no args succeeded")
	}
	if !strings.Contains(stderr.String(), "usage") {
		t.Errorf("no usage printed; stderr was:\n%s", stderr.String())
	}
}

func TestRunFetchRequiresSnapshot(t *testing.T) {
	var stderr bytes.Buffer
	code := run([]string{"fetch"}, &stderr)
	if code == 0 {
		t.Fatal("fetch succeeded without -snapshot")
	}
	if !strings.Contains(stderr.String(), "snapshot") {
		t.Errorf("error did not mention -snapshot; stderr was:\n%s", stderr.String())
	}
}

func TestRunFetchValidatesSnapshotWithoutNetwork(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "dumps")
	var stderr bytes.Buffer
	code := run([]string{"fetch", "-snapshot", "december", "-dir", dir}, &stderr)
	if code == 0 {
		t.Fatal("fetch accepted a malformed snapshot")
	}
	if !strings.Contains(stderr.String(), "december") {
		t.Errorf("error did not name the bad snapshot; stderr was:\n%s", stderr.String())
	}
}

func TestRunBuildAndImportAreNotImplemented(t *testing.T) {
	for _, stage := range []string{"build", "import"} {
		var stderr bytes.Buffer
		code := run([]string{stage}, &stderr)
		if code == 0 {
			t.Errorf("%s succeeded despite not being implemented", stage)
		}
		if !strings.Contains(stderr.String(), "not implemented") {
			t.Errorf("%s did not report not-implemented; stderr was:\n%s", stage, stderr.String())
		}
	}
}
