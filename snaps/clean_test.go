package snaps

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/gkampitakis/go-snaps/internal/test"
)

// loadMockSnap loads a mock snap from the testdata directory
func loadMockSnap(t *testing.T, name string) []byte {
	t.Helper()
	snap, err := os.ReadFile(fmt.Sprintf("testdata/%s", name))
	if err != nil {
		t.Fatal(err)
	}

	return snap
}

func setupTempExamineFiles(
	t *testing.T,
	mockSnap1, mockSnap2 []byte,
) (map[string]map[string]int, string, string) {
	t.Helper()
	dir1 := t.TempDir()
	dir2 := t.TempDir()

	files := []struct {
		name string
		data []byte
	}{
		{
			name: filepath.FromSlash(dir1 + "/test1.snap"),
			data: mockSnap1,
		},
		{
			name: filepath.FromSlash(dir2 + "/test2.snap"),
			data: mockSnap2,
		},
		{
			name: filepath.FromSlash(dir1 + "/obsolete1.snap"),
			data: []byte{},
		},
		{
			name: filepath.FromSlash(dir2 + "/obsolete2.snap"),
			data: []byte{},
		},
		{
			name: filepath.FromSlash(dir2 + "/should_not_delete.txt"),
			data: []byte{},
		},
		{
			name: filepath.FromSlash(dir1 + "TestSomething_my_test_1.snap"),
			data: []byte{},
		},
		{
			name: filepath.FromSlash(dir1 + "TestSomething_my_test_2.snap"),
			data: []byte{},
		},
		{
			name: filepath.FromSlash(dir1 + "TestSomething_my_test_3.snap"),
			data: []byte{},
		},
		{
			name: filepath.FromSlash(dir2 + "TestAnotherThing_my_test_1.snap"),
			data: []byte{},
		},
		{
			name: filepath.FromSlash(dir2 + "TestAnotherThing_my_simple_test_1.snap"),
			data: []byte{},
		},
		{
			name: filepath.FromSlash(dir2 + "TestAnotherThing_my_simple_test_2.snap"),
			data: []byte{},
		},
	}

	for _, file := range files {
		err := os.WriteFile(file.name, file.data, os.ModePerm)
		if err != nil {
			t.Fatal(err)
		}
	}

	tests := map[string]map[string]int{
		files[0].name: {
			"TestDir1_1/TestSimple": 1,
			"TestDir1_2/TestSimple": 1,
			"TestDir1_3/TestSimple": 2,
			"TestCat":               1,
			"TestAlpha":             2,
			"TestBeta":              1,
		},
		files[1].name: {
			"TestDir2_1/TestSimple": 3,
			"TestDir2_2/TestSimple": 1,
			"TestCat":               1,
			"TestAlpha":             2,
			"TestBeta":              1,
		},
	}

	return tests, dir1, dir2
}

func TestExamineFiles(t *testing.T) {
	t.Run("should parse files", func(t *testing.T) {
		tests, dir1, dir2 := setupTempExamineFiles(
			t,
			loadMockSnap(t, "mock-snap-1"),
			loadMockSnap(t, "mock-snap-2"),
		)
		obsolete, used, isDirty := examineFiles(tests, set{
			dir1 + "TestSomething_my_test_1.snap":           struct{}{},
			dir2 + "TestAnotherThing_my_simple_test_1.snap": struct{}{},
		}, "", false)

		obsoleteExpected := []string{
			filepath.FromSlash(dir1 + "/obsolete1.snap"),
			filepath.FromSlash(dir2 + "/obsolete2.snap"),
			filepath.FromSlash(dir1 + "TestSomething_my_test_2.snap"),
			filepath.FromSlash(dir1 + "TestSomething_my_test_3.snap"),
			filepath.FromSlash(dir2 + "TestAnotherThing_my_test_1.snap"),
			filepath.FromSlash(dir2 + "TestAnotherThing_my_simple_test_2.snap"),
		}
		usedExpected := []string{
			filepath.FromSlash(dir1 + "/test1.snap"),
			filepath.FromSlash(dir2 + "/test2.snap"),
		}

		// Parse files uses maps so order of strings cannot be guaranteed
		sort.Strings(obsoleteExpected)
		sort.Strings(usedExpected)
		sort.Strings(obsolete)
		sort.Strings(used)

		test.Equal(t, obsoleteExpected, obsolete)
		test.Equal(t, usedExpected, used)
		test.True(t, isDirty)
	})

	t.Run("should remove outdated files", func(t *testing.T) {
		shouldUpdate := true
		tests, dir1, dir2 := setupTempExamineFiles(
			t,
			loadMockSnap(t, "mock-snap-1"),
			loadMockSnap(t, "mock-snap-2"),
		)
		examineFiles(tests, set{
			dir1 + "TestSomething_my_test_1.snap":           struct{}{},
			dir2 + "TestAnotherThing_my_simple_test_1.snap": struct{}{},
		}, "", shouldUpdate)

		for _, obsoleteFilename := range []string{
			dir1 + "/obsolete1.snap",
			dir2 + "/obsolete2.snap",
			dir1 + "TestSomething_my_test_2.snap",
			dir1 + "TestSomething_my_test_3.snap",
			dir2 + "TestAnotherThing_my_test_1.snap",
			dir2 + "TestAnotherThing_my_simple_test_2.snap",
		} {
			if _, err := os.Stat(filepath.FromSlash(obsoleteFilename)); !errors.Is(
				err,
				os.ErrNotExist,
			) {
				t.Errorf("obsolete file %s not removed", obsoleteFilename)
			}
		}
	})
}

func TestExamineSnaps(t *testing.T) {
	t.Run("should report no obsolete snapshots", func(t *testing.T) {
		shouldUpdate, sort := false, false
		_, dir1, dir2 := setupTempExamineFiles(
			t,
			loadMockSnap(t, "mock-snap-1"),
			loadMockSnap(t, "mock-snap-2"),
		)
		used := []string{
			filepath.FromSlash(dir1 + "/test1.snap"),
			filepath.FromSlash(dir2 + "/test2.snap"),
		}

		obsolete, isDirty, err := examineSnaps(
			inEachFile(used, map[string]string{
				"TestDir1_3/TestSimple - 1": "TestDir1_3/TestSimple - 1",
				"TestDir1_2/TestSimple - 1": "TestDir1_2/TestSimple - 1",
				"TestDir1_3/TestSimple - 2": "TestDir1_3/TestSimple - 2",
				"TestDir1_1/TestSimple - 1": "TestDir1_1/TestSimple - 1",
				"TestDir2_2/TestSimple - 1": "TestDir2_2/TestSimple - 1",
				"TestDir2_1/TestSimple - 1": "TestDir2_1/TestSimple - 1",
				"TestDir2_1/TestSimple - 3": "TestDir2_1/TestSimple - 3",
				"TestDir2_1/TestSimple - 2": "TestDir2_1/TestSimple - 2",
				"TestCat - 1":               "TestCat - 1",
				"TestAlpha - 2":             "TestAlpha - 2",
				"TestBeta - 1":              "TestBeta - 1",
				"TestAlpha - 1":             "TestAlpha - 1",
			}),
			nil,
			used,
			"",
			shouldUpdate,
			sort,
		)

		test.Equal(t, []string{}, obsolete)
		test.NoError(t, err)
		test.False(t, isDirty)
	})

	t.Run("should report two obsolete snapshots and not change content", func(t *testing.T) {
		shouldUpdate, sort := false, false
		mockSnap1 := loadMockSnap(t, "mock-snap-1")
		mockSnap2 := loadMockSnap(t, "mock-snap-2")
		_, dir1, dir2 := setupTempExamineFiles(t, mockSnap1, mockSnap2)
		used := []string{
			filepath.FromSlash(dir1 + "/test1.snap"),
			filepath.FromSlash(dir2 + "/test2.snap"),
		}

		obsolete, isDirty, err := examineSnaps(
			inEachFile(used, map[string]string{
				"TestDir1_3/TestSimple - 1": "TestDir1_3/TestSimple - 1",
				"TestDir1_2/TestSimple - 1": "TestDir1_2/TestSimple - 1",
				// "TestDir1_3/TestSimple - 2": "TestDir1_3/TestSimple - 2",
				"TestDir1_1/TestSimple - 1": "TestDir1_1/TestSimple - 1",
				// "TestDir2_2/TestSimple - 1": "TestDir2_2/TestSimple - 1",
				"TestDir2_1/TestSimple - 1": "TestDir2_1/TestSimple - 1",
				"TestDir2_1/TestSimple - 3": "TestDir2_1/TestSimple - 3",
				"TestDir2_1/TestSimple - 2": "TestDir2_1/TestSimple - 2",
				"TestCat - 1":               "TestCat - 1",
				"TestAlpha - 2":             "TestAlpha - 2",
				"TestBeta - 1":              "TestBeta - 1",
				"TestAlpha - 1":             "TestAlpha - 1",
			}),
			nil,
			used,
			"",
			shouldUpdate,
			sort,
		)
		content1 := test.GetFileContent(t, used[0])
		content2 := test.GetFileContent(t, used[1])

		test.Equal(t, []string{"TestDir1_3/TestSimple - 2", "TestDir2_2/TestSimple - 1"}, obsolete)
		test.NoError(t, err)

		// Content of snaps is not changed
		test.Equal(t, mockSnap1, []byte(content1))
		test.Equal(t, mockSnap2, []byte(content2))

		// And thus we are dirty since the contents do need changing
		test.True(t, isDirty)
	})

	t.Run("should update the obsolete snap files", func(t *testing.T) {
		shouldUpdate, sort := true, false
		_, dir1, dir2 := setupTempExamineFiles(
			t,
			loadMockSnap(t, "mock-snap-1"),
			loadMockSnap(t, "mock-snap-2"),
		)
		used := []string{
			filepath.FromSlash(dir1 + "/test1.snap"),
			filepath.FromSlash(dir2 + "/test2.snap"),
		}

		obsolete, isDirty, err := examineSnaps(
			inEachFile(used, map[string]string{
				// "TestDir1_3/TestSimple - 1": "TestDir1_3/TestSimple - 1",
				"TestDir1_2/TestSimple - 1": "TestDir1_2/TestSimple - 1",
				// "TestDir1_3/TestSimple - 2": "TestDir1_3/TestSimple - 2",
				"TestDir1_1/TestSimple - 1": "TestDir1_1/TestSimple - 1",
				"TestDir2_2/TestSimple - 1": "TestDir2_2/TestSimple - 1",
				// "TestDir2_1/TestSimple - 1": "TestDir2_1/TestSimple - 1",
				// "TestDir2_1/TestSimple - 3": "TestDir2_1/TestSimple - 3",
				// "TestDir2_1/TestSimple - 2": "TestDir2_1/TestSimple - 2",
				"TestCat - 1":   "TestCat - 1",
				"TestAlpha - 2": "TestAlpha - 2",
				"TestBeta - 1":  "TestBeta - 1",
				"TestAlpha - 1": "TestAlpha - 1",
			}),
			nil,
			used,
			"",
			shouldUpdate,
			sort,
		)
		content1 := test.GetFileContent(t, used[0])
		content2 := test.GetFileContent(t, used[1])

		// !!unsorted
		expected1 := `
[TestDir1_2/TestSimple - 1]
int(10)
string hello world 1 2 1
---

[TestDir1_1/TestSimple - 1]

int(1)

string hello world 1 1 1

---
`
		expected2 := `
[TestDir2_2/TestSimple - 1]
int(1000)
string hello world 2 2 1
---
`

		test.Equal(
			t, []string{
				"TestDir1_3/TestSimple - 1",
				"TestDir1_3/TestSimple - 2",
				"TestDir2_1/TestSimple - 1",
				"TestDir2_1/TestSimple - 3",
				"TestDir2_1/TestSimple - 2",
			},
			obsolete,
		)
		test.NoError(t, err)

		// Content of snaps have been updated
		test.Equal(t, expected1, content1)
		test.Equal(t, expected2, content2)

		// And thus we are not dirty
		test.False(t, isDirty)
	})

	t.Run("should sort all tests when allowed to update", func(t *testing.T) {
		shouldUpdate, sort := true, true
		mockSnap1 := loadMockSnap(t, "mock-snap-sort-1")
		mockSnap2 := loadMockSnap(t, "mock-snap-sort-2")
		expectedMockSnap1 := loadMockSnap(t, "mock-snap-sort-1-sorted")
		expectedMockSnap2 := loadMockSnap(t, "mock-snap-sort-2-sorted")
		_, dir1, dir2 := setupTempExamineFiles(
			t,
			mockSnap1,
			mockSnap2,
		)
		used := []string{
			filepath.FromSlash(dir1 + "/test1.snap"),
			filepath.FromSlash(dir2 + "/test2.snap"),
		}

		obsolete, isDirty, err := examineSnaps(
			inEachFile(used, map[string]string{
				"TestDir1_3/TestSimple - 1": "TestDir1_3/TestSimple - 1",
				"TestDir1_2/TestSimple - 1": "TestDir1_2/TestSimple - 1",
				"TestDir1_3/TestSimple - 2": "TestDir1_3/TestSimple - 2",
				"TestDir1_1/TestSimple - 1": "TestDir1_1/TestSimple - 1",
				"TestDir2_2/TestSimple - 1": "TestDir2_2/TestSimple - 1",
				"TestDir2_1/TestSimple - 1": "TestDir2_1/TestSimple - 1",
				"TestDir2_1/TestSimple - 3": "TestDir2_1/TestSimple - 3",
				"TestDir2_1/TestSimple - 2": "TestDir2_1/TestSimple - 2",
				"TestCat - 1":               "TestCat - 1",
				"TestAlpha - 2":             "TestAlpha - 2",
				"TestBeta - 1":              "TestBeta - 1",
				"TestAlpha - 1":             "TestAlpha - 1",
			}),
			nil,
			used,
			"",
			shouldUpdate,
			sort,
		)

		test.NoError(t, err)
		test.Equal(t, 0, len(obsolete))

		content1 := test.GetFileContent(t, filepath.FromSlash(dir1+"/test1.snap"))
		content2 := test.GetFileContent(t, filepath.FromSlash(dir2+"/test2.snap"))

		// Content of snaps are now sorted
		test.Equal(t, string(expectedMockSnap1), content1)
		test.Equal(t, string(expectedMockSnap2), content2)

		// And thus we are not dirty
		test.False(t, isDirty)
	})

	t.Run(
		"should not update file if snaps are already sorted and shouldUpdate=false",
		func(t *testing.T) {
			shouldUpdate, sort := false, true
			mockSnap1 := loadMockSnap(t, "mock-snap-sort-1-sorted")
			mockSnap2 := loadMockSnap(t, "mock-snap-sort-2-sorted")
			_, dir1, dir2 := setupTempExamineFiles(
				t,
				mockSnap1,
				mockSnap2,
			)
			used := []string{
				filepath.FromSlash(dir1 + "/test1.snap"),
				filepath.FromSlash(dir2 + "/test2.snap"),
			}

			obsolete, isDirty, err := examineSnaps(
				inEachFile(used, map[string]string{
					// "TestDir1_3/TestSimple - 1": "TestDir1_3/TestSimple - 1",
					"TestDir1_2/TestSimple - 1": "TestDir1_2/TestSimple - 1",
					// "TestDir1_3/TestSimple - 2": "TestDir1_3/TestSimple - 2",
					"TestDir1_1/TestSimple - 1": "TestDir1_1/TestSimple - 1",
					"TestDir2_2/TestSimple - 1": "TestDir2_2/TestSimple - 1",
					// "TestDir2_1/TestSimple - 1": "TestDir2_1/TestSimple - 1",
					// "TestDir2_1/TestSimple - 3": "TestDir2_1/TestSimple - 3",
					// "TestDir2_1/TestSimple - 2": "TestDir2_1/TestSimple - 2",
					"TestCat - 1":   "TestCat - 1",
					"TestAlpha - 2": "TestAlpha - 2",
					"TestBeta - 1":  "TestBeta - 1",
					"TestAlpha - 1": "TestAlpha - 1",
				}),
				nil,
				used,
				"",
				shouldUpdate,
				sort,
			)

			test.NoError(t, err)
			test.Equal(
				t, []string{
					"TestDir1_3/TestSimple - 1",
					"TestDir1_3/TestSimple - 2",
					"TestDir2_1/TestSimple - 1",
					"TestDir2_1/TestSimple - 2",
					"TestDir2_1/TestSimple - 3",
				},
				obsolete,
			)

			content1 := test.GetFileContent(t, filepath.FromSlash(dir1+"/test1.snap"))
			content2 := test.GetFileContent(t, filepath.FromSlash(dir2+"/test2.snap"))

			// Content of snaps is not changed
			test.Equal(t, string(mockSnap1), content1)
			test.Equal(t, string(mockSnap2), content2)

			// And thus we are dirty, since there are obsolete snapshots that should be removed
			test.True(t, isDirty)
		},
	)
}

func TestExamineSnaps_WithLabels(t *testing.T) {
	t.Run("should report no obsolete snapshots", func(t *testing.T) {
		shouldUpdate, sort := false, false
		_, dir1, dir2 := setupTempExamineFiles(
			t,
			loadMockSnap(t, "mock-snap-1-labeled"),
			loadMockSnap(t, "mock-snap-2-labeled"),
		)
		used := []string{
			filepath.FromSlash(dir1 + "/test1.snap"),
			filepath.FromSlash(dir2 + "/test2.snap"),
		}

		obsolete, isDirty, err := examineSnaps(
			inEachFile(used, map[string]string{
				"TestDir1_3/TestSimple - 1": "TestDir1_3/TestSimple - 1",
				"TestDir1_2/TestSimple - 1": "TestDir1_2/TestSimple - 1 - my snapshot",
				"TestDir1_3/TestSimple - 2": "TestDir1_3/TestSimple - 2",
				"TestDir1_1/TestSimple - 1": "TestDir1_1/TestSimple - 1 - this is another snapshot",

				"TestDir2_2/TestSimple - 1": "TestDir2_2/TestSimple - 1",
				"TestDir2_1/TestSimple - 1": "TestDir2_1/TestSimple - 1 - stdout",
				"TestDir2_1/TestSimple - 3": "TestDir2_1/TestSimple - 3",
				"TestDir2_1/TestSimple - 2": "TestDir2_1/TestSimple - 2 - stderr",
			}),
			nil,
			used,
			"",
			shouldUpdate,
			sort,
		)

		test.Equal(t, []string{}, obsolete)
		test.NoError(t, err)
		test.False(t, isDirty)
	})

	t.Run("should report two obsolete snapshots and not change content", func(t *testing.T) {
		shouldUpdate, sort := false, false
		mockSnap1 := loadMockSnap(t, "mock-snap-1-labeled-renamed")
		mockSnap2 := loadMockSnap(t, "mock-snap-2-labeled")
		_, dir1, dir2 := setupTempExamineFiles(t, mockSnap1, mockSnap2)
		used := []string{
			filepath.FromSlash(dir1 + "/test1.snap"),
			filepath.FromSlash(dir2 + "/test2.snap"),
		}

		obsolete, isDirty, err := examineSnaps(
			inEachFile(used, map[string]string{
				"TestDir1_3/TestSimple - 1": "TestDir1_3/TestSimple - 1",
				"TestDir1_2/TestSimple - 1": "TestDir1_2/TestSimple - 1 - my snapshot",
				// "TestDir1_3/TestSimple - 2": "TestDir1_3/TestSimple - 2",
				"TestDir1_1/TestSimple - 1": "TestDir1_1/TestSimple - 1 - this is another snapshot",

				// "TestDir2_2/TestSimple - 1": "TestDir2_2/TestSimple - 1",
				"TestDir2_1/TestSimple - 1": "TestDir2_1/TestSimple - 1 - stdout",
				"TestDir2_1/TestSimple - 3": "TestDir2_1/TestSimple - 3",
				"TestDir2_1/TestSimple - 2": "TestDir2_1/TestSimple - 2 - stderr",
			}),
			nil,
			used,
			"",
			shouldUpdate,
			sort,
		)
		content1 := test.GetFileContent(t, used[0])
		content2 := test.GetFileContent(t, used[1])

		test.Equal(
			t,
			[]string{
				"TestDir1_2/TestSimple - 1",
				"TestDir1_3/TestSimple - 2",
				"TestDir2_2/TestSimple - 1",
			},
			obsolete,
		)
		test.NoError(t, err)

		// Content of snaps is not changed
		test.Equal(t, mockSnap1, []byte(content1))
		test.Equal(t, mockSnap2, []byte(content2))

		// And thus we are dirty since the contents do need changing
		test.True(t, isDirty)
	})

	t.Run("should update the obsolete snap files", func(t *testing.T) {
		shouldUpdate, sort := true, false
		_, dir1, dir2 := setupTempExamineFiles(
			t,
			loadMockSnap(t, "mock-snap-1-labeled-renamed"),
			loadMockSnap(t, "mock-snap-2-labeled"),
		)
		used := []string{
			filepath.FromSlash(dir1 + "/test1.snap"),
			filepath.FromSlash(dir2 + "/test2.snap"),
		}

		obsolete, isDirty, err := examineSnaps(
			inEachFile(used, map[string]string{
				// "TestDir1_3/TestSimple - 1": "TestDir1_3/TestSimple - 1",
				"TestDir1_2/TestSimple - 1": "TestDir1_2/TestSimple - 1 - my snapshot",
				// "TestDir1_3/TestSimple - 2": "TestDir1_3/TestSimple - 2",
				"TestDir1_1/TestSimple - 1": "TestDir1_1/TestSimple - 1 - this is another snapshot",

				"TestDir2_2/TestSimple - 1": "TestDir2_2/TestSimple - 1",
				"TestDir2_1/TestSimple - 1": "TestDir2_1/TestSimple - 1 - stdout",
				"TestDir2_1/TestSimple - 3": "TestDir2_1/TestSimple - 3",
				"TestDir2_1/TestSimple - 2": "TestDir2_1/TestSimple - 2 - stderr",
			}),
			nil,
			used,
			"",
			shouldUpdate,
			sort,
		)
		content1 := test.GetFileContent(t, used[0])
		content2 := test.GetFileContent(t, used[1])

		// !!unsorted
		expected1 := `
[TestDir1_2/TestSimple - 1 - my snapshot]
int(10)
string hello world 1 2 1
---

[TestDir1_1/TestSimple - 1 - this is another snapshot]

int(1)

string hello world 1 1 1

---
`
		expected2 := `
[TestDir2_2/TestSimple - 1]
int(1000)
string hello world 2 2 1
---

[TestDir2_1/TestSimple - 1 - stdout]
int(1)
string hello world 2 1 1
---

[TestDir2_1/TestSimple - 3]
int(100)
string hello world 2 1 3
---

[TestDir2_1/TestSimple - 2 - stderr]
int(10)
string hello world 2 1 2
---
`

		test.Equal(
			t,
			[]string{
				"TestDir1_3/TestSimple - 1",
				"TestDir1_2/TestSimple - 1",
				"TestDir1_3/TestSimple - 2",
			},
			obsolete,
		)
		test.NoError(t, err)

		// Content of snaps have been updated
		test.Equal(t, expected1, content1)
		test.Equal(t, expected2, content2)

		// And thus we are not dirty
		test.False(t, isDirty)
	})
}

func TestExamineSnaps_WithLabelsContainingSeparator(t *testing.T) {
	const mockSnap = `
[TestA - 1 - GET /users - admin]
int(1)
---

[TestB - 1]
int(2)
---
`

	t.Run("should keep the snapshot when updating", func(t *testing.T) {
		snapPath := test.CreateTempFile(t, mockSnap)

		obsolete, isDirty, err := examineSnaps(
			inEachFile([]string{snapPath}, map[string]string{
				"TestA - 1": "TestA - 1 - GET /users - admin",
				"TestB - 1": "TestB - 1",
			}),
			nil,
			[]string{snapPath},
			"",
			true,
			false,
		)

		test.NoError(t, err)
		test.Equal(t, []string{}, obsolete)
		test.False(t, isDirty)
		test.Equal(t, mockSnap, test.GetFileContent(t, snapPath))
	})

	t.Run("should report the snapshot as obsolete", func(t *testing.T) {
		snapPath := test.CreateTempFile(t, mockSnap)

		obsolete, isDirty, err := examineSnaps(
			inEachFile([]string{snapPath}, map[string]string{
				"TestB - 1": "TestB - 1",
			}),
			nil,
			[]string{snapPath},
			"",
			false,
			false,
		)

		test.NoError(t, err)
		test.Equal(t, []string{"TestA - 1"}, obsolete)
		test.True(t, isDirty)
	})
}

func TestExamineSnaps_SortsAddedSnaps(t *testing.T) {
	// TestB, TestD, and TestF existed before this run (with TestF now being obsolete),
	// while TestE, TestA, and TestC were appended during this run
	const mockSnap = `
[TestB - 1]
int(2)
---

[TestD - 1]
int(4)
---

[TestF - 1]
int(6)
---

[TestE - 1]
int(5)
---

[TestA - 1]
int(1)
---

[TestC - 1]
int(3)
---
`

	labels := map[string]string{
		"TestA - 1": "TestA - 1",
		"TestB - 1": "TestB - 1",
		"TestC - 1": "TestC - 1",
		"TestD - 1": "TestD - 1",
		"TestE - 1": "TestE - 1",
	}

	t.Run("should sort added snapshots into place when not updating", func(t *testing.T) {
		snapPath := test.CreateTempFile(t, mockSnap)

		obsolete, isDirty, err := examineSnaps(
			inEachFile([]string{snapPath}, labels),
			map[string]map[string]struct{}{
				snapPath: {"TestE - 1": {}, "TestA - 1": {}, "TestC - 1": {}},
			},
			[]string{snapPath},
			"",
			false,
			true,
		)

		test.NoError(t, err)
		test.Equal(t, []string{"TestF - 1"}, obsolete)

		// still dirty since the obsolete snapshot has not been removed
		test.True(t, isDirty)
		test.Equal(t, `
[TestA - 1]
int(1)
---

[TestB - 1]
int(2)
---

[TestC - 1]
int(3)
---

[TestD - 1]
int(4)
---

[TestE - 1]
int(5)
---

[TestF - 1]
int(6)
---
`, test.GetFileContent(t, snapPath))
	})

	// these use more than 12 snapshots because slices.SortFunc uses a different
	// algorithm for small slices, which can hide comparator bugs
	t.Run("should sort added snapshots into place in large files", func(t *testing.T) {
		existing, added := largeSnapIDs()

		snapPath := test.CreateTempFile(t, buildMockSnap(slices.Concat(existing, added)))

		_, _, err := examineSnaps(
			inEachFile([]string{snapPath}, labelsFor(existing, added)),
			map[string]map[string]struct{}{snapPath: setOf(added)},
			[]string{snapPath},
			"",
			false,
			true,
		)

		test.NoError(t, err)

		expected := slices.Concat(existing, added)
		slices.SortFunc(expected, naturalSort)

		test.Equal(t, expected, readSnapIDs(t, snapPath))
	})

	t.Run("should not reorder existing snapshots in large files", func(t *testing.T) {
		existing, added := largeSnapIDs()

		// existing snapshots are deliberately out of order
		slices.Reverse(existing)

		snapPath := test.CreateTempFile(t, buildMockSnap(slices.Concat(existing, added)))

		_, _, err := examineSnaps(
			inEachFile([]string{snapPath}, labelsFor(existing, added)),
			map[string]map[string]struct{}{snapPath: setOf(added)},
			[]string{snapPath},
			"",
			false,
			true,
		)

		test.NoError(t, err)

		got := readSnapIDs(t, snapPath)

		// every snapshot is still present...
		test.Equal(t, len(existing)+len(added), len(got))

		// ...and the existing ones are still in their original relative order
		addedSet := setOf(added)
		gotExisting := slices.DeleteFunc(slices.Clone(got), func(id string) bool {
			_, ok := addedSet[id]
			return ok
		})

		test.Equal(t, existing, gotExisting)
	})

	t.Run("should not change anything when sorting is disabled", func(t *testing.T) {
		snapPath := test.CreateTempFile(t, mockSnap)

		_, _, err := examineSnaps(
			inEachFile([]string{snapPath}, labels),
			map[string]map[string]struct{}{
				snapPath: {"TestE - 1": {}, "TestA - 1": {}, "TestC - 1": {}},
			},
			[]string{snapPath},
			"",
			false,
			false,
		)

		test.NoError(t, err)
		test.Equal(t, mockSnap, test.GetFileContent(t, snapPath))
	})

	t.Run("should not change anything when no snapshots were added", func(t *testing.T) {
		// the extra blank lines would be normalized away if the file was rewritten
		const unsortedSnap = `

[TestB - 1]
int(2)
---


[TestA - 1]
int(1)
---

`

		snapPath := test.CreateTempFile(t, unsortedSnap)

		_, isDirty, err := examineSnaps(
			inEachFile([]string{snapPath}, labels),
			map[string]map[string]struct{}{
				"some/other/file.snap": {"TestA - 1": {}},
			},
			[]string{snapPath},
			"",
			false,
			true,
		)

		test.NoError(t, err)

		// still dirty, since the existing snapshots are not sorted
		test.True(t, isDirty)
		test.Equal(t, unsortedSnap, test.GetFileContent(t, snapPath))
	})
}

// largeSnapIDs returns 20 sorted "existing" snapshot ids, and 6 unsorted "added"
// snapshot ids that belong in between them
func largeSnapIDs() ([]string, []string) {
	existing := make([]string, 0, 20)
	for i := 2; i <= 40; i += 2 {
		existing = append(existing, fmt.Sprintf("TestSnap%d - 1", i))
	}

	added := []string{
		"TestSnap33 - 1",
		"TestSnap1 - 1",
		"TestSnap41 - 1",
		"TestSnap17 - 1",
		"TestSnap9 - 1",
		"TestSnap25 - 1",
	}

	return existing, added
}

func buildMockSnap(ids []string) string {
	var b strings.Builder

	for i, id := range ids {
		fmt.Fprintf(&b, "\n[%s]\nint(%d)\n---\n", id, i)
	}

	return b.String()
}

func readSnapIDs(t *testing.T, snapPath string) []string {
	t.Helper()

	var ids []string

	for _, line := range strings.Split(test.GetFileContent(t, snapPath), "\n") {
		if id, _, ok := getTestID([]byte(line)); ok {
			ids = append(ids, id)
		}
	}

	return ids
}

func labelsFor(idSets ...[]string) map[string]string {
	labels := map[string]string{}

	for _, ids := range idSets {
		for _, id := range ids {
			labels[id] = id
		}
	}

	return labels
}

// inEachFile registers the same test ids for every one of the given snapshot files
func inEachFile(snapPaths []string, labels map[string]string) map[string]map[string]string {
	perFile := make(map[string]map[string]string, len(snapPaths))

	for _, snapPath := range snapPaths {
		perFile[snapPath] = labels
	}

	return perFile
}

func setOf(ids []string) map[string]struct{} {
	set := make(map[string]struct{}, len(ids))

	for _, id := range ids {
		set[id] = struct{}{}
	}

	return set
}

func TestOccurrences(t *testing.T) {
	t.Run("when count 1", func(t *testing.T) {
		tests := map[string]int{
			"add_%d":      3,
			"subtract_%d": 1,
			"divide_%d":   2,
		}

		expected := set{
			"add_%d - 1":      {},
			"add_%d - 2":      {},
			"add_%d - 3":      {},
			"subtract_%d - 1": {},
			"divide_%d - 1":   {},
			"divide_%d - 2":   {},
		}

		expectedStandalone := set{
			"add_1":      {},
			"add_2":      {},
			"add_3":      {},
			"subtract_1": {},
			"divide_1":   {},
			"divide_2":   {},
		}

		test.Equal(t, expected, occurrences(tests, 1, snapshotOccurrenceFMT))
		test.Equal(t, expectedStandalone, occurrences(tests, 1, standaloneOccurrenceFMT))
	})

	t.Run("when count 3", func(t *testing.T) {
		tests := map[string]int{
			"add_%d":      12,
			"subtract_%d": 3,
			"divide_%d":   9,
		}

		expected := set{
			"add_%d - 1":      {},
			"add_%d - 2":      {},
			"add_%d - 3":      {},
			"add_%d - 4":      {},
			"subtract_%d - 1": {},
			"divide_%d - 1":   {},
			"divide_%d - 2":   {},
			"divide_%d - 3":   {},
		}

		expectedStandalone := set{
			"add_1":      {},
			"add_2":      {},
			"add_3":      {},
			"add_4":      {},
			"subtract_1": {},
			"divide_1":   {},
			"divide_2":   {},
			"divide_3":   {},
		}

		test.Equal(t, expected, occurrences(tests, 3, snapshotOccurrenceFMT))
		test.Equal(t, expectedStandalone, occurrences(tests, 3, standaloneOccurrenceFMT))
	})
}

func TestSummary(t *testing.T) {
	for _, v := range []struct {
		name     string
		snapshot string
	}{
		{
			name:     "should print obsolete file",
			snapshot: summary([]string{"test0.snap"}, nil, 0, nil, false),
		},
		{
			name: "should print obsolete tests",
			snapshot: summary(
				nil,
				[]string{"TestMock/should_pass - 1", "TestMock/should_pass - 2"},
				0,
				nil,
				false,
			),
		},
		{
			name:     "should print updated file",
			snapshot: summary([]string{"test0.snap"}, nil, 0, nil, true),
		},
		{
			name:     "should print updated test",
			snapshot: summary(nil, []string{"TestMock/should_pass - 1"}, 0, nil, true),
		},
		{
			name:     "should return empty string",
			snapshot: summary(nil, nil, 0, nil, false),
		},
		{
			name: "should print events",
			snapshot: summary(nil, nil, 0, map[uint8]int{
				added:   5,
				erred:   100,
				updated: 3,
				passed:  10,
			}, false),
		},
		{
			name:     "should print number of skipped tests",
			snapshot: summary(nil, nil, 1, nil, true),
		},
		{
			name: "should print all summary",
			snapshot: summary(
				[]string{"test0.snap"},
				[]string{"TestMock/should_pass - 1"},
				5,
				map[uint8]int{
					added:   5,
					erred:   100,
					updated: 3,
					passed:  10,
				},
				false,
			),
		},
	} {
		// capture v
		v := v
		t.Run(v.name, func(t *testing.T) {
			t.Parallel()

			MatchSnapshot(t, v.snapshot)
		})
	}
}

func TestGetTestID(t *testing.T) {
	testCases := []struct {
		input      string
		expectedID string
		valid      bool
	}{
		{"[Test/something - 10]", "Test/something - 10", true},
		{"[Test/something - 10 - my label]", "Test/something - 10 - my label", true},
		{"[Test/something - 10 - my - label]", "Test/something - 10 - my - label", true},
		{"[Test/something - 10 - retry - 2]", "Test/something - 10 - retry - 2", true},
		{input: "[Test/something - 100231231dsada]", expectedID: "", valid: false},
		{input: "[Test/something - 100231231 ]", expectedID: "", valid: false},
		{input: "[Test/something -100231231 ]", expectedID: "", valid: false},
		{input: "[Test/something- 100231231]", expectedID: "", valid: false},
		{input: "[Test/something - a ]", expectedID: "", valid: false},
		{input: "[Test/something - 100231231dsada - my label]", expectedID: "", valid: false},
		// todo: decide if this should actually be considered valid
		//  (if not, we should probably always string.Trim labels)
		{
			input:      "[Test/something - 100231231 - my label ]",
			expectedID: "Test/something - 100231231 - my label ",
			valid:      true,
		},
		{input: "[Test/something -100231231 - my label ]", expectedID: "", valid: false},
		{input: "[Test/something - 100231231 -my label]", expectedID: "", valid: false},
		{input: "[Test/something - 100231231-my label]", expectedID: "", valid: false},
		{input: "[Test/something - 100231231- my label]", expectedID: "", valid: false},
		{input: "[Test/something- 100231231 - my label]", expectedID: "", valid: false},
		{input: "[Test/something - a ]", expectedID: "", valid: false},
		{input: "[Test/something - a]", expectedID: "", valid: false},
		{input: "[Test/something - a - my label]", expectedID: "", valid: false},
		{input: "[Test/something - a - my label ]", expectedID: "", valid: false},
		{input: "[Test/something - - my label]", expectedID: "", valid: false},
		{"[Test123 - Some Test]", "", false},
		{"[Test123 - 1 - Some Test]", "Test123 - 1 - Some Test", true},
		{"", "", false},
		{"Invalid input", "", false},
		{"[Test - Missing Closing Bracket", "", false},
		{"[TesGetTestID- No Space]", "", false},
		// must have [
		{"Test something 10]", "", false},
		// must have Test at the start
		{"TesGetTestID -   ]", "", false},
		// must have dash between test name and number
		{"[Test something 10]", "", false},
		{"[Test/something - not a number]", "", false},
		{"s", "", false},
	}

	for _, tc := range testCases {
		tc := tc

		t.Run(tc.input, func(t *testing.T) {
			t.Parallel()

			// make sure that the capacity of b is len(tc.input), this way
			// indexing beyond the capacity will cause test to panic
			b := make([]byte, 0, len(tc.input))
			b = append(b, []byte(tc.input)...)
			id, _, ok := getTestID(b)

			test.Equal(t, tc.valid, ok)
			test.Equal(t, tc.expectedID, id)
		})
	}
}

func TestNaturalSort(t *testing.T) {
	t.Run("should sort in descending order", func(t *testing.T) {
		items := []string{
			"[TestExample/Test_Case_1#74 - 1]",
			"[TestExample/Test_Case_2#01 - 1 - b]",
			"[TestExample/Test_Case_1#05 - 1]",
			"[TestExample/Test_Case_1#09 - 1]",
			"[TestExample/Test_Case_2#01 - 2 - a]",
			"[TestExample/Test_Case_1#74 - 1 - my label]",
			"[TestExample - 1]",
			"[TestExample/Test_Case_1#71 - 1]",
			"[TestExample/Test_Case_2#01 - 3 - c]",
			"[TestExample/Test_Case_1#100 - 1 - another label]",
			"[TestExample/Test_Case_1#7 - 1]",
		}
		expected := []string{
			"[TestExample - 1]",
			"[TestExample/Test_Case_1#05 - 1]",
			"[TestExample/Test_Case_1#7 - 1]",
			"[TestExample/Test_Case_1#09 - 1]",
			"[TestExample/Test_Case_1#71 - 1]",
			"[TestExample/Test_Case_1#74 - 1 - my label]",
			"[TestExample/Test_Case_1#74 - 1]",
			"[TestExample/Test_Case_1#100 - 1 - another label]",
			"[TestExample/Test_Case_2#01 - 1 - b]",
			"[TestExample/Test_Case_2#01 - 2 - a]",
			"[TestExample/Test_Case_2#01 - 3 - c]",
		}

		slices.SortFunc(items, naturalSort)

		test.Equal(t, expected, items)
	})
}

func TestExamineSnapsSameTestInMultipleFiles(t *testing.T) {
	write := func(t *testing.T, name, content string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), name)
		test.NoError(t, os.WriteFile(path, []byte(content), 0o644))

		return path
	}

	t.Run("should keep snapshots that have a different label in each file", func(t *testing.T) {
		stdout := "\n[TestCmd - 1 - stdout]\nout\n---\n"
		stderr := "\n[TestCmd - 1 - stderr]\nerr\n---\n"
		stdoutPath := write(t, "stdout.snap", stdout)
		stderrPath := write(t, "stderr.snap", stderr)

		registry := newRegistry()
		registry.getTestID(stdoutPath, "TestCmd", "stdout")
		registry.getTestID(stderrPath, "TestCmd", "stderr")

		obsolete, isDirty, err := examineSnaps(
			registry.labeled, nil, []string{stdoutPath, stderrPath}, "", true, false,
		)

		test.NoError(t, err)
		test.Equal(t, []string{}, obsolete)
		test.False(t, isDirty)
		test.Equal(t, stdout, test.GetFileContent(t, stdoutPath))
		test.Equal(t, stderr, test.GetFileContent(t, stderrPath))
	})

	t.Run("should report a snapshot that moved to another file", func(t *testing.T) {
		oldPath := write(
			t, "old.snap", "\n[TestMoved - 1]\nvalue\n---\n\n[TestStays - 1]\nvalue\n---\n",
		)
		newPath := write(t, "new.snap", "\n[TestMoved - 1]\nvalue\n---\n")

		registry := newRegistry()
		registry.getTestID(newPath, "TestMoved", "")
		registry.getTestID(oldPath, "TestStays", "")

		obsolete, isDirty, err := examineSnaps(
			registry.labeled, nil, []string{oldPath, newPath}, "", false, false,
		)

		test.NoError(t, err)
		test.Equal(t, []string{"TestMoved - 1"}, obsolete)
		test.True(t, isDirty)
	})
}
