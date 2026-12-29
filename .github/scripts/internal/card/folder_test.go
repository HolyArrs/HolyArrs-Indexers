package card

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A card must not take the id of a type HolyArrs reads itself.
func TestOpenFolderRefusesTypeID(t *testing.T) {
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
	if err := open("unit3d"); err == nil || !strings.Contains(err.Error(), "a type HolyArrs reads itself") {
		t.Errorf("unit3d must be refused: %v", err)
	}
	for _, id := range []string{c.ID, "1337x"} {
		if err := open(id); err != nil {
			t.Errorf("%s must be allowed: %v", id, err)
		}
	}
}
