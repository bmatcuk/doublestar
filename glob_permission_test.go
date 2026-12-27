package doublestar

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

// A searchable directory need not be readable. Stat of a known child still
// succeeds, while listing the directory returns fs.ErrPermission.
type searchOnlyFS struct {
	fstest.MapFS
}

func (f searchOnlyFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if name == "base/locked" || name == "base/locked/subdir" {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrPermission}
	}
	return f.MapFS.ReadDir(name)
}

func TestGlobSearchOnlyDirectory(t *testing.T) {
	fsys := searchOnlyFS{fstest.MapFS{
		"base/locked/subdir/file": {Data: []byte("data")},
		"base/locked/subdir/f*":   {Data: []byte("escaped")},
	}}
	for _, tt := range []struct {
		name, pattern string
		opts          []GlobOption
		want          []string
		wantErr       error
	}{
		{"file", "base/*/subdir/file", nil, []string{"base/locked/subdir/file"}, nil},
		{"io-errors", "base/*/subdir/file", []GlobOption{WithFailOnIOErrors()}, []string{"base/locked/subdir/file"}, nil},
		{"files-only", "base/*/subdir/file", []GlobOption{WithFilesOnly()}, []string{"base/locked/subdir/file"}, nil},
		{"directory", "base/*/subdir", nil, []string{"base/locked/subdir"}, nil},
		{"exclude-directory", "base/*/subdir", []GlobOption{WithFilesOnly()}, nil, nil},
		{"escaped", `base/*/subdir/f\*`, nil, []string{"base/locked/subdir/f*"}, nil},
		{"missing", "base/*/subdir/missing", []GlobOption{WithFailOnIOErrors(), WithFailOnPatternNotExist()}, nil, nil},
		{"wildcard", "base/*/subdir/*", []GlobOption{WithFailOnIOErrors()}, nil, fs.ErrPermission},
		{"case-insensitive", "base/*/subdir/file", []GlobOption{WithCaseInsensitive(), WithFailOnIOErrors()}, nil, fs.ErrPermission},
		{"no-follow", "base/*/subdir/file", []GlobOption{WithNoFollow(), WithFailOnIOErrors()}, nil, fs.ErrPermission},
	} {
		t.Run(tt.name, func(t *testing.T) {
			matches, err := Glob(fsys, tt.pattern, tt.opts...)
			if !compareSlices(matches, tt.want) || !errors.Is(err, tt.wantErr) {
				t.Errorf("Glob(%q) = %v, %v; want %v, %v", tt.pattern, matches, err, tt.want, tt.wantErr)
			}
			var walked []string
			err = GlobWalk(fsys, tt.pattern, func(p string, d fs.DirEntry) error {
				info, err := d.Info()
				if err != nil || d.Name() != filepath.Base(p) || info.IsDir() != d.IsDir() {
					t.Errorf("invalid directory entry for %q: %v, %v", p, d, err)
				}
				walked = append(walked, p)
				return nil
			}, tt.opts...)
			if !compareSlices(walked, tt.want) || !errors.Is(err, tt.wantErr) {
				t.Errorf("GlobWalk(%q) = %v, %v; want %v, %v", tt.pattern, walked, err, tt.want, tt.wantErr)
			}
		})
	}

	stop := errors.New("stop")
	for _, wantErr := range []error{nil, stop} {
		err := GlobWalk(fsys, "base/*/subdir/file", func(string, fs.DirEntry) error {
			if wantErr == nil {
				return SkipDir
			}
			return wantErr
		})
		if !errors.Is(err, wantErr) {
			t.Errorf("GlobWalk callback error = %v; want %v", err, wantErr)
		}
	}
}

func TestFilepathGlobSearchOnlyDirectory(t *testing.T) {
	if onWindows {
		t.Skip("requires Unix directory search permissions")
	}
	root := t.TempDir()
	locked := filepath.Join(root, "base", "locked")
	if err := os.MkdirAll(filepath.Join(locked, "subdir"), 0755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(locked, "subdir", "file")
	if err := os.WriteFile(file, []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0111); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(locked, 0755)
	if _, err := os.ReadDir(locked); !errors.Is(err, fs.ErrPermission) {
		t.Skip("directory read permissions are not enforced")
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatal(err)
	}
	pattern := filepath.Join(root, "base", "*", "subdir", "file")
	matches, err := FilepathGlob(pattern, WithFailOnIOErrors())
	if !compareSlices(matches, []string{file}) || err != nil {
		t.Fatalf("FilepathGlob(%q) = %v, %v; want [%s], nil", pattern, matches, err, file)
	}
}
