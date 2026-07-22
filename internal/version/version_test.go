package version

import "testing"

func TestString(t *testing.T) {
	origVersion, origCommit, origDate := Version, Commit, Date
	t.Cleanup(func() {
		Version, Commit, Date = origVersion, origCommit, origDate
	})

	Version = "v0.1.0"
	Commit = "abc1234"
	Date = "2026-07-22T17:32:01Z"

	want := "ate-tui v0.1.0 commit abc1234 built 2026-07-22T17:32:01Z"
	if got := String(); got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}
