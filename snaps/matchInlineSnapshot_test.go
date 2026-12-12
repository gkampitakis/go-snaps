package snaps

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gkampitakis/go-snaps/internal/test"
)

func TestMatchInlineSnapshot(t *testing.T) {
	t.Run("printer", func(t *testing.T) {
		t.Run("should use default printer", func(t *testing.T) {
			testEvents = newTestEvents()
			mockT := test.NewMockTestingT(t)

			MatchInlineSnapshot(mockT, []string{"1", "2", "3"}, Inline(`[]string{"1", "2", "3"}`))

			test.Equal(t, 1, testEvents.items[passed])
		})

		t.Run("should pass when printer output matches inline snapshot", func(t *testing.T) {
			testEvents = newTestEvents()
			mockT := test.NewMockTestingT(t)

			WithConfig(Serializer(func(v any) string {
				return fmt.Sprintf("serialized:%v", v)
			})).MatchInlineSnapshot(mockT, "hello world", Inline("serialized:hello world"))

			test.Equal(t, 1, testEvents.items[passed])
		})

		t.Run("should fail when printer output does not match inline snapshot", func(t *testing.T) {
			testEvents = newTestEvents()
			mockT := test.NewMockTestingT(t)
			mockT.MockError = func(args ...any) {}

			WithConfig(Serializer(func(v any) string {
				return fmt.Sprintf("serialized:%v", v)
			})).MatchInlineSnapshot(mockT, "hello world", Inline("hello world"))

			test.Equal(t, 1, testEvents.items[erred])
		})
	})

	t.Run("should error in case of different input from inline snapshot", func(t *testing.T) {
		testEvents = newTestEvents()
		mockT := test.NewMockTestingT(t)

		mockT.MockError = func(a ...any) {
			test.Equal(
				t,
				"\n\x1b[38;5;52m\x1b[48;5;225m- Snapshot - 1\x1b[0m\n\x1b[38;5;22m\x1b[48;5;159m+ Received + 0\x1b[0m\n\n\x1b[48;5;225m\x1b"+
					"[38;5;52m- \x1b[0m\x1b[48;5;127m\x1b[38;5;255mdifferent \x1b[0m\x1b[48;5;225m\x1b[38;5;52mvalue\x1b[0m\n\x1b[48;5;159m\x1b"+
					"[38;5;22m+ \x1b[0m\x1b[48;5;159m\x1b[38;5;22mvalue\x1b[0m\n\n",
				a[0].(string),
			)
		}

		MatchInlineSnapshot(mockT, "value", Inline("different value"))

		test.Equal(t, 1, testEvents.items[erred])
	})
}

func TestUpsertInlineSnapshotSeveralCallsOnOneLine(t *testing.T) {
	const source = `package inline

import "testing"

func TestCalls(t *testing.T) {
	snaps.MatchInlineSnapshot(t, "first", nil); snaps.MatchInlineSnapshot(t, "second", nil)
}
`

	filename := filepath.Join(t.TempDir(), "inline_test.go")
	if err := os.WriteFile(filename, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := registerInlineCallIdx(filename); err != nil {
		t.Fatal(err)
	}

	// both calls sit on line 6, so the second update must not land on the first call
	const line = 6
	if err := upsertInlineSnapshot(filename, line, "first", nil); err != nil {
		t.Fatal(err)
	}

	if err := upsertInlineSnapshot(filename, line, "second", nil); err != nil {
		t.Fatal(err)
	}

	content := readFileString(t, filename)
	if !strings.Contains(content, `"first", snaps.Inline("first")`) {
		t.Fatalf("first call should record its own snapshot, got:\n%s", content)
	}

	if !strings.Contains(content, `"second", snaps.Inline("second")`) {
		t.Fatalf("second call should record its own snapshot, got:\n%s", content)
	}

	// a test running again in the same process starts from its first call
	inlineSnapshotLineMapping.ResetOccurrences(filename, line)

	if err := upsertInlineSnapshot(filename, line, "first again", Inline("first")); err != nil {
		t.Fatal(err)
	}

	content = readFileString(t, filename)
	if !strings.Contains(content, `"first", snaps.Inline("first again")`) {
		t.Fatalf("first call should be updated again, got:\n%s", content)
	}

	if !strings.Contains(content, `"second", snaps.Inline("second")`) {
		t.Fatalf("second call should be left alone, got:\n%s", content)
	}
}

func TestUpsertInlineSnapshotSeveralCallsOnOneLineRefusesToGuess(t *testing.T) {
	const source = `package inline

import "testing"

func TestCalls(t *testing.T) {
	snaps.MatchInlineSnapshot(t, "first", nil); snaps.MatchInlineSnapshot(t, "second", nil)
}
`

	filename := filepath.Join(t.TempDir(), "inline_test.go")
	if err := os.WriteFile(filename, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := registerInlineCallIdx(filename); err != nil {
		t.Fatal(err)
	}

	// the call holding "second" is asked for the snapshot of "first", which means
	// the updates did not line up with the calls; that must fail rather than write
	const line = 6
	if err := upsertInlineSnapshot(filename, line, "first", nil); err != nil {
		t.Fatal(err)
	}

	if err := upsertInlineSnapshot(filename, line, "second", nil); err != nil {
		t.Fatal(err)
	}

	inlineSnapshotLineMapping.ResetOccurrences(filename, line)

	if err := upsertInlineSnapshot(filename, line, "first", Inline("second")); err == nil {
		t.Fatal("expected an error for a call that does not hold the given snapshot")
	}
}

func readFileString(t *testing.T, filename string) string {
	t.Helper()

	content, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	return string(content)
}

func TestGetInlineStringValue(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "simple string",
			input:    "hello",
			expected: "\"hello\"",
		},
		{
			name:     "string with double quotes",
			input:    "quotes: \"test\"",
			expected: "`quotes: \"test\"`",
		},
		{
			name:     "string with single quotes",
			input:    "quotes: 'test'",
			expected: `"quotes: 'test'"`,
		},
		{
			name:     "string with backticks",
			input:    "backtick: `test`",
			expected: `"backtick: ` + "`test`" + `"`,
		},
		{
			name:     "multiline string",
			input:    "line1\nline2",
			expected: "`line1\nline2`",
		},
		{
			name:     "string with special characters",
			input:    "special chars: \t\n\r",
			expected: "`special chars: \t\n\r`",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "\"\"",
		},
		{
			name:     "string with both backticks and newlines",
			input:    "code: `test`\nline2",
			expected: "`code: `test`\nline2`",
		},
		{
			name:     "string with both backticks and double quotes",
			input:    "mixed: `backtick` and \"quote\"",
			expected: "`mixed: `backtick` and \"quote\"`",
		},
		{
			name:     "string with backslashes",
			input:    "path: C:\\Users\\test",
			expected: "`path: C:\\Users\\test`",
		},
		{
			name:     "string with unicode emoji",
			input:    "emoji: 🎉",
			expected: `"emoji: 🎉"`,
		},
		{
			name:     "string with windows line endings",
			input:    "line1\r\nline2",
			expected: "`line1\r\nline2`",
		},
		{
			name:     "string starting with quote",
			input:    "\"starts with quote",
			expected: "`\"starts with quote`",
		},
		{
			name:     "string ending with backtick",
			input:    "ends with backtick`",
			expected: "\"ends with backtick`\"",
		},
		{
			name:     "string with multiple consecutive backticks",
			input:    "code: ``` test ```",
			expected: "\"code: ``` test ```\"",
		},
		{
			name:     "string with only whitespace",
			input:    "   ",
			expected: `"   "`,
		},
		{
			name:     "string with carriage return only",
			input:    "line1\rline2",
			expected: "`line1\rline2`",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getInlineStringValue(tt.input)
			test.Equal(t, tt.expected, got)
		})
	}
}
