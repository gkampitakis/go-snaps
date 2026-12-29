package snaps

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestUpdateSeveralInlineCallsOnOneLineEndToEnd runs the real update path in a
// separate package, because a call is located through the file and line of its
// caller and only a compiled test package produces those.
//
// Two calls on one source line must each record their own value. On main the
// first call takes the second call's value and the second call is left empty,
// and the update still exits zero, so only the file contents show it.
func TestUpdateSeveralInlineCallsOnOneLineEndToEnd(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go command not available")
	}

	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	gomod := fmt.Sprintf(`module fixture

go 1.23

require github.com/gkampitakis/go-snaps v0.0.0

replace github.com/gkampitakis/go-snaps => %s
`, filepath.ToSlash(root))

	// two MatchInlineSnapshot calls share one line on purpose
	source := `package fixture

import (
	"testing"

	"github.com/gkampitakis/go-snaps/snaps"
)

func TestCalls(t *testing.T) {
	snaps.MatchInlineSnapshot(t, "first", nil); snaps.MatchInlineSnapshot(t, "second", nil)
}
`

	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(dir, "fixture_test.go"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	// reuse the checksums of this module so the fixture resolves offline
	sums, err := os.ReadFile(filepath.Join(root, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(dir, "go.sum"), sums, 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("go", "test", "./...", "-count=1")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "UPDATE_SNAPS=true", "GOFLAGS=-mod=mod")

	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("update run failed: %v\n%s", err, out)
	}

	content, err := os.ReadFile(filepath.Join(dir, "fixture_test.go"))
	if err != nil {
		t.Fatal(err)
	}

	updated := string(content)
	for _, want := range []string{
		`"first", snaps.Inline("first")`,
		`"second", snaps.Inline("second")`,
	} {
		if !strings.Contains(updated, want) {
			t.Fatalf("updated file is missing %s, got:\n%s", want, updated)
		}
	}
}
