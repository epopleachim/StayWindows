package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestEmptyReportFails(t *testing.T) {
	var out bytes.Buffer
	if code := reportTests(strings.NewReader(""), &out); code == 0 {
		t.Fatal("empty report passed")
	}
	if !strings.Contains(out.String(), "empty suite") && !strings.Contains(out.String(), "no test JSON") {
		t.Fatal(out.String())
	}
}

func TestPassingReportCounts(t *testing.T) {
	raw := `{"Action":"run","Package":"p","Test":"TestA"}` + "\n" +
		`{"Action":"pass","Package":"p","Test":"TestA"}` + "\n"
	var out bytes.Buffer
	if code := reportTests(strings.NewReader(raw), &out); code != 0 {
		t.Fatal(out.String())
	}
	if !strings.Contains(out.String(), "found 1 ran 1 skipped 0 failed 0") {
		t.Fatal(out.String())
	}
}

func TestFailedReportFails(t *testing.T) {
	raw := `{"Action":"run","Package":"p","Test":"TestA"}` + "\n" +
		`{"Action":"fail","Package":"p","Test":"TestA"}` + "\n"
	var out bytes.Buffer
	if code := reportTests(strings.NewReader(raw), &out); code == 0 {
		t.Fatal("failed report passed")
	}
}
