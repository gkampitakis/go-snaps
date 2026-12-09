package snaps

import (
	"os"
	"strings"
	"testing"

	"github.com/gkampitakis/go-snaps/internal/colors"
	"github.com/gkampitakis/go-snaps/internal/test"
)

func TestMain(m *testing.M) {
	previousNoColor := colors.NOCOLOR
	colors.NOCOLOR = false

	code := m.Run()

	colors.NOCOLOR = previousNoColor
	os.Exit(code)
}

var a = `Proin justo libero, pellentesque sit amet scelerisque ut, sollicitudin non tortor. 
		Sed velit elit, accumsan sed porttitor nec, elementum quis sapien. 
		Phasellus mattis purus in dui pretium, eu euismod metus feugiat. 
		Morbi turpis tellus, tincidunt mollis rutrum at, mattis laoreet lacus. 
		Donec in quam tempus, eleifend erat sit amet, aliquet metus. 
		Sed ullamcorper velit a est efficitur, et tempus ante rhoncus. 
		Aliquam diam sapien, vulputate sit amet elit sit amet, commodo eleifend sapien. 
		Donec consequat at nibh id mattis. Quisque vitae sagittis eros, convallis consectetur ante. 
		Duis finibus suscipit mi sed consectetur. Nulla libero neque, sagittis vel nulla vel,
		 vestibulum sagittis mauris. Ut laoreet urna lectus. 
		 Sed lorem felis, condimentum eget vehicula non, sagittis sit amet diam. 
		 Vivamus ut sapien at erat imperdiet suscipit id a lectus.`

var b = `Proin justo libero, pellentesque sit amet scelerisque ut, sollicitudin non tortor. 
		Sed velit elit, accumsan sed Ipsum nec, elementum quis sapien. 
		Phasellus mattis purus in dui pretium, eu euismod metus feugiat. 
		Morbi turpis Lorem, tincidunt mollis rutrum at, mattis laoreet lacus. 
		Donec in quam tempus, eleifend erat sit amet, aliquet metus. 
		Sed ullamcorper velit a est efficitur, et tempus ante rhoncus. 
		Aliquam diam sapien, vulputate sit amet elit sit amet, commodo eleifend sapien. 
		Donec consequat at nibh id mattis. Quisque vitae sagittis eros, convallis consectetur ante. 
		Duis finibus suscipit mi sed consectetur. Nulla libero neque, sagittis vel nulla vel,
		vestibulum sagittis mauris. Ut laoreet urna lectus. 
		Sed lorem felis, condimentum eget vehicula non, sagittis sit amet diam. 
		Vivamus ut sapien at erat imperdiet suscipit id a lectus.
		Another Line added.`

func TestStringUtils(t *testing.T) {
	t.Run("splitNewlines", func(t *testing.T) {
		for _, v := range []struct {
			input    string
			expected []string
		}{
			{"foo", []string{"foo\n"}},
			{"foo\nbar", []string{"foo\n", "bar\n"}},
			{"foo\nbar\n", []string{"foo\n", "bar\n", "\n"}},
			{`abc
			efg
			hello \n world`, []string{"abc\n", "\t\t\tefg\n", "\t\t\thello \\n world\n"}},
		} {
			v := v
			t.Run(v.input, func(t *testing.T) {
				t.Parallel()
				test.Equal(t, v.expected, splitNewlines(v.input))
			})
		}
	})

	t.Run("isSingleLine", func(t *testing.T) {
		test.True(t, isSingleline("hello world"))
		test.True(t, isSingleline("hello world\n"))
		test.False(t, isSingleline(`hello 
		 world
		 `))
		test.False(t, isSingleline("hello \n world\n"))
		test.False(t, isSingleline("hello \n world"))
	})
}

func TestJSONDiffPaths(t *testing.T) {
	previous := colors.NOCOLOR
	t.Cleanup(func() { colors.NOCOLOR = previous })
	colors.NOCOLOR = true
	expected, received := "{\n  \"a\": 1\n}", "{\n  \"a\": 2\n}"
	report := prettyDiff(expected, received, "", -1)
	test.Contains(t, report, "+ Received + 1\nPath: a\n\n")
	for _, pair := range [][2]string{
		{"a: 1", "a: 2"},
		{"plain\ntext", "other\ntext"},
		{"{", "{}"},
		{"null\n", "true\n"},
		{"[\n1]", "[\n2]"},
		{"[\n1]", "[\n1,2]"},
	} {
		diff, i, d := getUnifiedDiff(pair[0], pair[1])
		test.Equal(
			t,
			buildDiffReport(i, d, diff, "", -1, nil),
			prettyDiff(pair[0], pair[1], "", -1),
		)
	}
	expected = `{"a":1,"b":1,"c":1,"d":1,"e":1,"f":1,"g":1,"h":1,"i":1,"j":1,"k":1,"l":1}`
	received = strings.ReplaceAll(expected, ":1", ":2")
	test.Equal(t, 12, len(differingJSONPaths(expected, received)))
	report = prettyDiff(expected, received, "", -1)
	test.Contains(
		t,
		report,
		"Paths:\n  a\n  b\n  c\n  d\n  e\n  f\n  g\n  h\n  i\n  j\n... and 2 more\n\n",
	)
	test.False(t, strings.Contains(report, "\n  k\n"))
	colors.NOCOLOR = false
	test.Contains(
		t,
		prettyDiff("{\n\"a\":1}", "{\n\"a\":2}", "", -1),
		colors.Sprint(colors.Dim, "Path: a\n"),
	)
	expected, received = `{"a":1}`, `{"a":2}`
	diff, i, d := singlelineDiff(expected, received)
	test.Equal(t, buildDiffReport(i, d, diff, "", -1, nil), prettyDiff(expected, received, "", -1))
}

func TestDiff(t *testing.T) {
	t.Run("should return empty string if no diffs", func(t *testing.T) {
		t.Run("single line", func(t *testing.T) {
			expected, received := "Hello World\n", "Hello World\n"

			diff, deleted, inserted := singlelineDiff(expected, received)
			test.Equal(t, "", diff)
			test.Equal(t, -1, deleted)
			test.Equal(t, -1, inserted)
			test.Equal(t, "", prettyDiff(expected, received, "", -1))
		})

		t.Run("multiline", func(t *testing.T) {
			expected := `one snapshot
			containing new lines
			`
			received := expected

			if diff := prettyDiff(expected, received, "", -1); diff != "" {
				t.Errorf("found diff between same string %s", diff)
			}
		})
	})

	t.Run("should build diff report consistently", func(t *testing.T) {
		MatchSnapshot(t, buildDiffReport(10000, 20, "mock-diff", "snap/path", 10, nil))
		MatchSnapshot(t, buildDiffReport(20, 10000, "mock-diff", "snap/path", 20, nil))
	})

	t.Run("should not print diff report if no diffs", func(t *testing.T) {
		test.Equal(t, "", buildDiffReport(0, 0, "", "", -1, nil))
	})

	t.Run("should not print snapshot line if not provided", func(t *testing.T) {
		MatchSnapshot(t, buildDiffReport(10, 2, "there is a diff here", "", -1, nil))
	})

	t.Run("with color", func(t *testing.T) {
		colors.NOCOLOR = false

		t.Run("should apply highlights on single line diff", func(t *testing.T) {
			a := strings.Repeat("abcd", 20)
			b := strings.Repeat("abcf", 20)

			MatchSnapshot(t, prettyDiff(a, b, "snap/path", 10))
		})

		t.Run("multiline diff", func(t *testing.T) {
			MatchSnapshot(t, prettyDiff(a, b, "snap/path", 10))
		})
	})

	t.Run("no color", func(t *testing.T) {
		t.Cleanup(func() {
			colors.NOCOLOR = false
		})
		colors.NOCOLOR = true

		t.Run("should apply highlights on single line diff", func(t *testing.T) {
			a := strings.Repeat("abcd", 20)
			b := strings.Repeat("abcf", 20)

			d := prettyDiff(a, b, "snap/path", 10)
			MatchSnapshot(t, d)
		})

		t.Run("multiline diff", func(t *testing.T) {
			MatchSnapshot(t, prettyDiff(a, b, "snap/path", 20))
		})
	})

	t.Run("should print newline diffs", func(t *testing.T) {
		t.Run("multiline", func(t *testing.T) {
			a := `snapshot
			with multiple lines
			`
			b := `snapshot

			with multiple lines

			diff
			`

			MatchSnapshot(t, prettyDiff(a, b, "snap/path", 10))
			MatchSnapshot(t, prettyDiff(b, a, "snap/path", 10))
		})

		t.Run("singleline", func(t *testing.T) {
			a := "single line snap"
			b := "single line snap \n"
			c := "single line snap\n"

			MatchSnapshot(t, prettyDiff(a, b, "snap/path", 10))
			MatchSnapshot(t, prettyDiff(a, b, "snap/path", 10))
			MatchSnapshot(t, prettyDiff(a, c, "snap/path", 10))
			MatchSnapshot(t, prettyDiff(c, a, "snap/path", 10))
		})
	})
}
