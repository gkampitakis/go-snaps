package snaps

import (
	"strings"

	"github.com/tidwall/gjson"
)

func differingJSONPaths(expected, received string) []string {
	if !gjson.Valid(expected) || !gjson.Valid(received) {
		return nil
	}
	var paths []string
	seen := make(map[string]bool)
	var walk func(gjson.Result, gjson.Result, string)
	walk = func(a, b gjson.Result, path string) {
		if a.Type == b.Type && (a.Raw == b.Raw || a.Type == gjson.String && a.Str == b.Str) {
			return
		}
		if a.IsObject() && b.IsObject() {
			am, bm := a.Map(), b.Map()
			a.ForEach(func(key, value gjson.Result) bool {
				walk(value, bm[key.Str], path+"."+gjson.Escape(key.Str))
				return true
			})
			b.ForEach(func(key, value gjson.Result) bool {
				if _, ok := am[key.Str]; !ok {
					walk(gjson.Result{}, value, path+"."+gjson.Escape(key.Str))
				}
				return true
			})
			return
		}
		if a.IsArray() && b.IsArray() {
			aa, bb := a.Array(), b.Array()
			for i := range min(len(aa), len(bb)) {
				walk(aa[i], bb[i], path+".#")
			}
			if len(aa) == len(bb) {
				return
			}
		}
		if path == "" || path == ".#" || strings.Contains(path, ".#.#") ||
			strings.HasPrefix(path, ".#.") && strings.Contains(path[3:], ".#") {
			return
		}
		if !seen[path] {
			seen[path] = true
			paths = append(paths, strings.TrimPrefix(path, "."))
		}
	}
	walk(gjson.Parse(expected), gjson.Parse(received), "")
	return paths
}
