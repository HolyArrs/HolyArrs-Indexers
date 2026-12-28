package card

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A card must not take the id of a site written into HolyArrs.
func TestOpenFolderRefusesAppSiteIDs(t *testing.T) {
	t.Chdir(t.TempDir())
	write := func(path, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(builtinList, `[{"id": "1337x"}]`)
	c, err := Parse([]byte(good))
	if err != nil {
		t.Fatal(err)
	}
	open := func(id string) error {
		dir := filepath.Join("indexers", id)
		write(filepath.Join(dir, "card.json"), strings.Replace(good, `"`+c.ID+`"`, `"`+id+`"`, 1))
		_, err := OpenFolder(dir)
		return err
	}
	for _, id := range []string{"1337x", "unit3d"} {
		if err := open(id); err == nil || !strings.Contains(err.Error(), "written into HolyArrs") {
			t.Errorf("%s must be refused: %v", id, err)
		}
	}
	for _, id := range []string{c.ID, "1337x-mirror"} {
		if err := open(id); err != nil {
			t.Errorf("%s must be allowed: %v", id, err)
		}
	}
	// Without the list the guard cannot work, so the check fails.
	if err := os.Remove(builtinList); err != nil {
		t.Fatal(err)
	}
	if err := open(c.ID); err == nil {
		t.Error("a missing list must fail the check")
	}
}
