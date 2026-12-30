package apply

import (
	"strings"
	"testing"
)

func TestMutationEdit(t *testing.T) {
	empty := ""
	edit := mutation{File: "src/a.go", Find: "aa", Replace: &empty}
	if err := edit.validateEdit(); err != nil {
		t.Fatal(err)
	}
	if result, err := edit.editText([]byte("aab")); err != nil || string(result) != "b" {
		t.Fatalf("explicit deletion = %q, %v", result, err)
	}
	for _, source := range []string{"missing", "aaa", "aa aa", "aa\x00", "aa\xff"} {
		if _, err := edit.editText([]byte(source)); err == nil {
			t.Errorf("accepted a non-text or non-unique edit in %q", source)
		}
	}
	for _, path := range []string{"", ".", "/outside", "../outside", "dir/../file", "x/.Git/index", "a\x00b"} {
		bad := edit
		bad.File = path
		if bad.validateEdit() == nil {
			t.Errorf("accepted mutation path %q", path)
		}
	}
	for _, bad := range []mutation{
		{File: edit.File, Find: "aa"},
		{File: edit.File, Find: "aa", Replace: &edit.Find},
		{File: edit.File, Replace: &edit.Find},
	} {
		if bad.validateEdit() == nil {
			t.Errorf("accepted invalid edit %+v", bad)
		}
	}
}

func TestExperimentPaths(t *testing.T) {
	oid := strings.Repeat("a", 40)
	for _, entry := range []string{
		"160000 commit " + oid + "\tmodule",
		"100644 blob " + oid + "\t../outside",
		"100644 blob " + oid + "\t.git/index",
	} {
		if _, err := experimentFiles(entry+"\x00", nil); err == nil {
			t.Errorf("accepted %q", entry)
		}
	}
	list := "120000 blob " + oid + "\talias\x00100644 blob " + oid + "\tsrc/file\x00"
	for _, path := range []string{"alias", "alias/file", "unknown"} {
		if _, err := experimentFiles(list, &mutation{File: path}); err == nil {
			t.Errorf("accepted non-regular mutation target %q", path)
		}
	}
	if !experimentLink(".agents/skills/tool", "../../src/skills/tool") {
		t.Fatal("rejected internal relative symlink")
	}
	// If src/redirect points to "..", traversing it before ".." escapes
	// the snapshot despite filepath.Clean("src/redirect/../outside").
	for _, link := range []string{"../../outside", "/outside", "redirect/../outside"} {
		if experimentLink("src/alias", link) {
			t.Errorf("accepted unsafe symlink %q", link)
		}
	}
}
