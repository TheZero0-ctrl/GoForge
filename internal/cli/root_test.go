package cli

import (
	"bytes"
	"testing"

	"goforge/internal/app"
)

func TestStatusLabel(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		status string
		want   string
	}{
		{"INFO", "\x1b[36mINFO\x1b[0m"},
		{"PLAN", "\x1b[34mPLAN\x1b[0m"},
		{"CREATE", "\x1b[32mCREATE\x1b[0m"},
		{"UPDATE", "\x1b[33mUPDATE\x1b[0m"},
		{"SKIP", "\x1b[90mSKIP\x1b[0m"},
		{"RUN", "\x1b[35mRUN\x1b[0m"},
		{"DONE", "\x1b[1;32mDONE\x1b[0m"},
		{"ERROR", "\x1b[1;31mERROR\x1b[0m"},
		{"OTHER", "OTHER"},
	} {
		t.Run(tc.status, func(t *testing.T) {
			if got := statusLabel(tc.status, true); got != tc.want {
				t.Fatalf("colored label = %q, want %q", got, tc.want)
			}
			if got := statusLabel(tc.status, false); got != tc.status {
				t.Fatalf("plain label = %q, want %q", got, tc.status)
			}
		})
	}
}

func TestPrintResultKeepsRedirectedOutputPlain(t *testing.T) {
	t.Parallel()

	var stdout, stderr bytes.Buffer
	printResult(&stdout, &stderr, app.Result{Entries: []app.Entry{
		{Status: "PLAN", Message: "create app"},
		{Status: "ERROR", Message: "already exists"},
	}})

	if got, want := stdout.String(), "PLAN create app\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
	if got, want := stderr.String(), "ERROR already exists\n"; got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
}
