package doublestar

import (
	"log"
	"syscall"
	"testing"
)

func TestCouldUnintentionallyMatchHidden(t *testing.T) {
	cases := []struct {
		pattern string
		want    bool
	}{
		{"*", true},
		{"?", true},
		{"\\*", false},
		{"[*]", false},
		{"[?]", false},
		{"[]*]", false},
		{"[^]*]", false},
		{"[!]*]", false},
		{"[]?]", false},
		{"[]a]*", true},
		{"[^]a]?", true},
		{"[!]]*", true},
		{"[a\\]]*", true},
		{"[a\\]*]", false},
	}

	for _, tc := range cases {
		if got := couldUnintentionallyMatchHidden(tc.pattern); got != tc.want {
			t.Errorf("couldUnintentionallyMatchHidden(%#q) = %v, want %v", tc.pattern, got, tc.want)
		}
	}
}

func mkdirpHidden(parts ...string) string {
	dir := mkdirp(parts...)
	return makeHidden(dir)
}

func touchHidden(parts ...string) string {
	file := touch(parts...)
	return makeHidden(file)
}

func makeHidden(path string) string {
	pointer, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		log.Fatalf("Could not make %v hidden: %v\n", path, err)
		return path
	}

	attributes, err := syscall.GetFileAttributes(pointer)
	if err != nil {
		log.Fatalf("Could not make %v hidden: %v\n", path, err)
		return path
	}

	if attributes&syscall.FILE_ATTRIBUTE_HIDDEN == 0 {
		err = syscall.SetFileAttributes(pointer, attributes|syscall.FILE_ATTRIBUTE_HIDDEN)
		if err != nil {
			log.Fatalf("Could not make %v hidden: %v\n", path, err)
		}
	}

	return path
}
