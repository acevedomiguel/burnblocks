package main

import (
	"bytes"
	"strings"
	"testing"
)

// The demo must work on a machine with no credentials configured, so it never
// resolves a token, reads a real configuration file, or opens a connection.
func TestDemoPrintsBothReports(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"demo"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit = %d, stderr = %s", code, stderr.String())
	}

	out := stdout.String()
	for _, want := range []string{
		"Kimi Code",
		"limit_5h",
		"25%",
		"OpenRouter",
		"$87.50 remaining of $100.00 purchased",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("demo output is missing %q:\n%s", want, out)
		}
	}
}

// The demo must never exit 3, which is the missing-credentials code.
func TestDemoNeverReportsMissingCredentials(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"demo"}, &stdout, &stderr); code == exitCredentials {
		t.Fatalf("demo asked for credentials: %s", stderr.String())
	}
	if strings.Contains(stderr.String(), "no Kimi Code token") {
		t.Errorf("demo reached the credential path: %s", stderr.String())
	}
}

// The fixtures are fixed, so two runs must print identical output.
func TestDemoOutputIsDeterministic(t *testing.T) {
	var first, second, stderr bytes.Buffer
	if code := run([]string{"demo"}, &first, &stderr); code != exitOK {
		t.Fatalf("first run exit = %d", code)
	}
	stderr.Reset()
	if code := run([]string{"demo"}, &second, &stderr); code != exitOK {
		t.Fatalf("second run exit = %d", code)
	}
	if first.String() != second.String() {
		t.Error("demo output differs between runs")
	}
}

// There is nothing to configure, so any argument is a usage error.
func TestDemoRejectsArguments(t *testing.T) {
	for _, args := range [][]string{
		{"demo", "--json"},
		{"demo", "--no-cache"},
		{"demo", "kimi"},
	} {
		var stdout, stderr bytes.Buffer
		if code := run(args, &stdout, &stderr); code != exitUsage {
			t.Errorf("%v exit = %d, want %d", args, code, exitUsage)
		}
	}
}

func TestDemoHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"demo", "--help"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit = %d, want 0", code)
	}
	if !strings.Contains(stdout.String(), "burnblocks demo") {
		t.Errorf("help does not mention the demo command:\n%s", stdout.String())
	}
}
