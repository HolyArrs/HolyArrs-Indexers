package card

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestListFollowsTheCards(t *testing.T) {
	t.Chdir(t.TempDir())
	c, err := Parse([]byte(good))
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join("indexers", c.ID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "card.json"), []byte(good), 0o644)
	// Windows line endings, as a checkout there has.
	os.WriteFile(readme, []byte("top\r\n<!-- sites:start -->\r\nold\r\n<!-- sites:end -->\r\nend\r\n"), 0o644)
	if err := CheckList(); err == nil || !strings.Contains(err.Error(), "cardcheck -list") {
		t.Fatalf("an old list must be refused: %v", err)
	}
	if err := WriteList(); err != nil {
		t.Fatal(err)
	}
	if err := CheckList(); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(readme)
	s := string(b)
	if !strings.HasPrefix(s, "top\n") || !strings.HasSuffix(s, "\nend\n") || strings.Contains(s, "old") || !strings.Contains(s, "](indexers/"+c.ID+"/card.json)") {
		t.Fatalf("list not rewritten in place:\n%s", s)
	}
}

func TestListCellsStayInTheirCell(t *testing.T) {
	got := table([]*Card{{ID: "x", Name: "A|B [C]", About: "one|two", Kinds: []string{"music", "movie"}, SignIn: SignIn{Type: "key"}}})
	if !strings.Contains(got, `| [A\|B \[C\]](indexers/x/card.json) | one\|two | Movies, Music | API key |`) {
		t.Fatal(got)
	}
}

func TestListCountsComeFromTheCards(t *testing.T) {
	cards := make([]*Card, 5)
	for i := range cards {
		cards[i] = &Card{ID: "x", Name: "x", SignIn: SignIn{Type: "none"}}
	}
	got := List(cards)
	if !strings.Contains(got, "See all 5 sites") || !strings.Contains(got, "<summary><sub>As a table</sub></summary>") {
		t.Fatal(got)
	}
	if strings.Contains(List(cards[:3]), "See all") {
		t.Fatal("three sites need no fold")
	}
	b := countBadge.ReplaceAllString(`badge/sites-2-24292f?style=flat-square" alt="sites: 2"`, `badge/sites-5-$1?style=flat-square" alt="sites: 5"`)
	if b != `badge/sites-5-24292f?style=flat-square" alt="sites: 5"` {
		t.Fatal(b)
	}
}
