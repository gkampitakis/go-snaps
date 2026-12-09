package snaps

import (
	"testing"

	"github.com/gkampitakis/go-snaps/internal/test"
	"github.com/gkampitakis/go-snaps/match"
)

func TestDifferingJSONPaths(t *testing.T) {
	for _, tt := range []struct {
		name, expected, received string
		paths                    []string
	}{
		{"equal", `{"a":1}`, `{"a":1}`, nil},
		{"reordered", `{"a":1,"b":"x"}`, ` {"b":"\u0078", "a":1}`, nil},
		{"nested", `{"a":{"b":1}}`, `{"a":{"b":2}}`, []string{"a.b"}},
		{
			"array",
			`{"items":[{"id":1},{"id":2}]}`,
			`{"items":[{"id":3},{"id":4}]}`,
			[]string{"items.#.id"},
		},
		{"missing", `{"a":null}`, `{"b":{"c":1}}`, []string{"a", "b"}},
		{"length", `{"items":[1]}`, `{"items":[1,2]}`, []string{"items"}},
		{"length and leaf", `{"items":[1,2]}`, `{"items":[3]}`, []string{"items.#", "items"}},
		{"type", `{"a":1}`, `{"a":"1"}`, []string{"a"}},
		{"container type", `{"a":[]}`, `{"a":{}}`, []string{"a"}},
		{"primitive array", `{"items":[1,2]}`, `{"items":[3,4]}`, []string{"items.#"}},
		{
			"nested arrays",
			`{"a":[{"b":[{"c":1},{"c":2}]}]}`,
			`{"a":[{"b":[{"c":3},{"c":4}]}]}`,
			[]string{"a.#.b.#.c"},
		},
		{"root array", `[{"id":1}]`, `[{"id":2}]`, []string{"#.id"}},
		{"root value", `null`, `true`, nil},
		{"root primitives", `[1,2]`, `[3,4]`, nil},
		{"root length", `[1]`, `[1,2]`, nil},
		{"root nested primitives", `[[1]]`, `[[2]]`, nil},
		{"root nested objects", `[[{"id":1}]]`, `[[{"id":2}]]`, nil},
		{"root object array", `[{"items":[1,2]}]`, `[{"items":[1,3]}]`, nil},
		{"consecutive arrays", `{"items":[[1]]}`, `{"items":[[2]]}`, nil},
		{
			"mixed root",
			`[1,{"id":1,"name":"a"}]`,
			`[2,{"id":2,"name":"b"}]`,
			[]string{"#.id", "#.name"},
		},
		{"precision", `{"n":9007199254740992}`, `{"n":9007199254740993}`, []string{"n"}},
		{"invalid expected", `{`, `{}`, nil},
		{"invalid received", `{}`, `{`, nil},
		{"yaml", "a: 1", "a: 2", nil},
		{"escaped", `{"a.*?#|\\@![]":1}`, `{"a.*?#|\\@![]":2}`, []string{`a\.\*\?\#\|\\\@\!\[\]`}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			paths := differingJSONPaths(tt.expected, tt.received)
			test.Equal(t, tt.paths, paths)
			test.Equal(t, paths, differingJSONPaths(tt.expected, tt.received))
			for _, path := range paths {
				a, aErrs := match.Any(path).JSON([]byte(tt.expected))
				b, bErrs := match.Any(path).JSON([]byte(tt.received))
				test.False(
					t,
					(len(aErrs) > 0 || string(a) == tt.expected) &&
						(len(bErrs) > 0 || string(b) == tt.received),
				)
			}
		})
	}
}
