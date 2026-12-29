package card

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// The README lists every site. The list is written from the cards, between
// these two marks, so it always matches them.
const (
	readme    = "README.md"
	listStart = "<!-- sites:start -->\n"
	listEnd   = "<!-- sites:end -->"
)

var kindNames = map[string]string{"movie": "Movies", "tv": "Shows", "music": "Music", "book": "Books"}
var accessNames = map[string]string{"none": "Open", "key": "Closed", "cookie": "Closed", "password": "Closed"}

// The pictures above the table: the first three sites, then the rest behind
// a fold. They are drawn ahead of time and kept in docs/assets.
func picture(name, alt string) string {
	a := "docs/assets/" + name
	return `<a href="indexers/"><picture><source media="(max-width: 600px) and (prefers-color-scheme: light)" srcset="` + a + `-light-narrow.svg"><source media="(max-width: 600px)" srcset="` + a + `-dark-narrow.svg"><source media="(prefers-color-scheme: light)" srcset="` + a + `-light.svg"><img src="` + a + `-dark.svg" width="100%" alt="` + alt + `"></picture></a>` + "\n"
}

// countBadge is the site count at the top of the README.
var countBadge = regexp.MustCompile(`badge/sites-\d+-([0-9a-f]+)\?style=flat-square" alt="sites: \d+"`)

// List is the README's site list: the pictures, the "See all" fold and the
// table, one row a card, in folder order.
func List(cards []*Card) string {
	var b strings.Builder
	b.WriteString(picture("indexers", "Sites you can search"))
	if len(cards) > 3 {
		fmt.Fprintf(&b, "\n<details>\n<summary><b>See all %d sites</b></summary>\n\n%s\n</details>\n", len(cards), picture("indexers-more", "More sites"))
	}
	b.WriteString("\n<details>\n<summary><sub>As a table</sub></summary>\n\n")
	b.WriteString(table(cards))
	b.WriteString("\n</details>\n")
	return b.String()
}

// table is the plain table inside the "As a table" fold.
func table(cards []*Card) string {
	var b strings.Builder
	b.WriteString("| Site | What's on it | For | Access | Reader |\n|---|---|---|---|---|\n")
	cell := strings.NewReplacer("|", `\|`, "[", `\[`, "]", `\]`, "\n", " ").Replace
	for _, c := range cards {
		var kinds []string
		for _, k := range Kinds {
			if has(c.Kinds, k) {
				kinds = append(kinds, kindNames[k])
			}
		}
		fmt.Fprintf(&b, "| [%s](indexers/%s/card.json) | %s | %s | %s | `%s` |\n", cell(c.Name), c.ID, cell(c.About), strings.Join(kinds, ", "), accessNames[c.SignIn.Type], cmp.Or(c.Uses, c.Reader.Type))
	}
	return b.String()
}

// CheckList says whether the README's site list matches the cards.
func CheckList() error {
	have, want, err := lists()
	if err == nil && have != want {
		err = errors.New("the site list in README.md does not match the cards; run cardcheck -list")
	}
	return err
}

// WriteList rewrites the README's site list from the cards.
func WriteList() error {
	have, want, err := lists()
	if err != nil || have == want {
		return err
	}
	return os.WriteFile(readme, []byte(want), 0o644)
}

// lists gives the README as it is and as it should be.
func lists() (have, want string, err error) {
	raw, err := os.ReadFile(readme)
	if err != nil {
		return "", "", err
	}
	have = strings.ReplaceAll(string(raw), "\r\n", "\n")
	before, rest, ok := strings.Cut(have, listStart)
	_, after, ok2 := strings.Cut(rest, listEnd)
	if !ok || !ok2 {
		return "", "", errors.New("README.md has lost its sites:start and sites:end marks")
	}
	ents, err := os.ReadDir("indexers")
	if err != nil {
		return "", "", err
	}
	var cards []*Card
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		c, err := Load(filepath.Join("indexers", e.Name(), "card.json"))
		if err != nil {
			return "", "", fmt.Errorf("indexers/%s: %w", e.Name(), err)
		}
		cards = append(cards, c)
	}
	before = countBadge.ReplaceAllString(before, fmt.Sprintf(`badge/sites-%d-$1?style=flat-square" alt="sites: %d"`, len(cards), len(cards)))
	return have, before + listStart + List(cards) + listEnd + after, nil
}
