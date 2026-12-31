package flaky

import (
	"os"
	"testing"
)

func TestStable(t *testing.T) {}

// Fails the first time and passes when it is run again.
func TestConnects(t *testing.T) {
	seen := os.Getenv("RUNNER_TEMP") + "/seen"
	if _, err := os.Stat(seen); err != nil {
		if err := os.WriteFile(seen, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		t.Error("connection reset")
	}
}
