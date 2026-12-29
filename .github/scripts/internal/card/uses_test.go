package card

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func usesCard(id, head string) string {
	return fmt.Sprintf(`{%s,"id":%q,"name":"X","about":"x","languages":["en"],"kinds":["movie"],"private":false,"addresses":["https://x.test"],"pacing":{"gap_ms":500,"per_hour":1,"timeout_ms":5000},"maintainers":["t"]}`, head, id)
}

const withKey = `,"sign_in":{"type":"key"}`

// The same cases as HolyArrs' own check, and the unknown keys only this repo refuses.
func TestUsesCheck(t *testing.T) {
	for head, ok := range map[string]bool{
		`"format":2,"uses":"torznab"` + withKey:                                       true,
		`"format":2,"uses":"newznab"` + withKey:                                       true,
		`"format":2,"uses":"unit3d"` + withKey:                                        true,
		`"format":2,"uses":"torznab","sign_in":{"type":"none"}`:                       true,
		`"format":2,"uses":"rss","feed":"/a?k={key}"` + withKey:                       true,
		`"format":2,"uses":"rss","feed":"/a","sign_in":{"type":"none"}`:               true,
		`"format":2,"uses":"torznab","sign_in":{"type":"key","where":"Profile, API"}`: true,
		`"format":1,"uses":"newznab"` + withKey:                                       false,
		`"format":3,"uses":"newznab"` + withKey:                                       false,
		`"format":2,"uses":"gazelle"` + withKey:                                       false,
		`"format":2,"uses":"avistaz","sign_in":{"type":"password","where":"Profile"}`: true,
		`"format":2,"uses":"avistaz","sign_in":{"type":"password","name":"Email"}`:    false,
		`"format":2,"uses":"avistaz","sign_in":{"type":"cookie"}`:                     false,
		`"format":2,"uses":"avistaz"` + withKey:                                       false,
		`"format":1,"uses":"avistaz","sign_in":{"type":"password"}`:                   false,
		`"format":2,"uses":"newznab","sign_in":{"type":"password"}`:                   false,
		`"format":2` + withKey:                                                        false,
		`"format":2,"uses":"newznab","sign_in":{"type":"cookie"}`:                     false,
		`"format":2,"uses":"unit3d","sign_in":{"type":"none"}`:                        false,
		`"format":2,"uses":"newznab","search":{"path":"/a?q={text}"}` + withKey:       false,
		`"format":2,"uses":"newznab","reader":{"type":"rss"}` + withKey:               false,
		`"format":2,"uses":"newznab","feed":"/a"` + withKey:                           false,
		`"format":2,"uses":"rss"` + withKey:                                           false,
		`"format":2,"uses":"rss","feed":"/{key}/a?b=1"` + withKey:                     false,
		`"format":2,"uses":"rss","feed":"/a?k={cookie}"` + withKey:                    false,
		`"format":2,"uses":"rss","feed":"/a?k={key}","sign_in":{"type":"none"}`:       false,
		`"format":2,"uses":"torznab","sign_in":{"type":"none","name":"API key"}`:      false,
		`"format":2,"uses":"torznab","later":{"server":"irc.x.test"}` + withKey:       false,
	} {
		if _, err := Parse([]byte(usesCard("x", head))); (err == nil) != ok {
			t.Errorf("%s: %v", head, err)
		}
	}
}

// A card with uses is its card.json alone, ships without an empty search or
// reader (HolyArrs refuses them), and shows its type in the README.
func TestUsesFolderAndBundle(t *testing.T) {
	t.Chdir(t.TempDir())
	dir := filepath.Join("indexers", "x")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "card.json"), []byte(usesCard("x", `"format":2,"uses":"newznab"`+withKey)), 0o644)
	f, err := OpenFolder(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Verify(); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(f.Card)
	if s := string(b); strings.Contains(s, `"search"`) || strings.Contains(s, `"reader"`) {
		t.Fatal(s)
	}
	if _, err := Parse(b); err != nil {
		t.Fatal(err)
	}
	if got := table([]*Card{f.Card}); !strings.Contains(got, "| `newznab` |") {
		t.Fatal(got)
	}
	os.WriteFile(filepath.Join(dir, "sample.xml"), nil, 0o644)
	if _, err := OpenFolder(dir); err == nil || !strings.Contains(err.Error(), "only card.json") {
		t.Fatal(err)
	}
}

// People's Indexers stay the type they were added as and keep their saved
// secret, so a published card keeps its uses and its sign-in type.
func TestKeepsPromises(t *testing.T) {
	t.Chdir(t.TempDir())
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	path := filepath.Join("indexers", "x", "card.json")
	os.MkdirAll(filepath.Dir(path), 0o755)
	os.WriteFile(path, []byte(usesCard("x", `"format":2,"uses":"newznab"`+withKey)), 0o644)
	for id, typ := range map[string]string{"c": "cookie", "p": "password"} {
		os.MkdirAll(filepath.Join("indexers", id), 0o755)
		os.WriteFile(filepath.Join("indexers", id, "card.json"), []byte(`{"sign_in":{"type":"`+typ+`"}}`), 0o644)
	}
	git("init", "-q")
	git("add", ".")
	git("-c", "user.name=t", "-c", "user.email=t@x.test", "commit", "-qm", "x")
	for _, c := range []struct {
		id, uses, signIn, base string
		ok                     bool
	}{
		{"x", "newznab", "key", "HEAD", true},
		{"x", "torznab", "key", "HEAD", false},
		{"x", "", "key", "HEAD", false},
		{"x", "newznab", "none", "HEAD", false},
		{"new", "torznab", "key", "HEAD", true},
		{"x", "newznab", "key", "no-such-commit", false},
		{"c", "", "password", "HEAD", true},
		{"c", "", "key", "HEAD", false},
		{"p", "", "cookie", "HEAD", false},
	} {
		f := &Folder{Card: &Card{ID: c.id, Uses: c.uses, SignIn: SignIn{Type: c.signIn}}}
		if err := f.KeepsPromises(c.base); (err == nil) != c.ok {
			t.Errorf("%+v: %v", c, err)
		}
	}
}
