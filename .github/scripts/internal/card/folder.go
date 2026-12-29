package card

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"

	"github.com/HolyArrs/HolyArrs-Indexers/scripts/internal/readers"
)

// A site folder holds card.json, one saved answer (sample.json, sample.xml
// or sample.html) and expected.json, what the reader must find in it. A card
// with "uses" has no reader of its own, so its folder holds card.json only.

// SampleExt is the sample file's extension for each reader.
var SampleExt = map[string]string{"json": ".json", "rss": ".xml", "html": ".html"}

// Expected is what a sample must give.
type Expected struct {
	Count int            `json:"count"`
	First []readers.Item `json:"first"`
}

// builtinList names the sites written into HolyArrs, for the indexers page.
// unit3d is written in too, but is a kind of site, so the page doesn't list it.
const builtinList = ".github/worker/builtin.json"

// checkOwnID refuses the id of a site written into HolyArrs: up to 1.4.15
// such a card takes that site over, later versions ignore it.
func checkOwnID(dir, id string) error {
	b, err := os.ReadFile(filepath.Join(dir, "..", "..", builtinList))
	if err != nil {
		return err
	}
	var sites []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(b, &sites); err != nil {
		return fmt.Errorf("%s: %w", builtinList, err)
	}
	ids := []string{"unit3d"}
	for _, s := range sites {
		ids = append(ids, s.ID)
	}
	if has(ids, id) {
		return fmt.Errorf("id %q belongs to a site written into HolyArrs, so a card can't use it", id)
	}
	return nil
}

// Folder is a loaded site folder.
type Folder struct {
	Dir    string
	Card   *Card
	Sample string
}

// EnterRepo moves to the top of the repo, so paths such as indexers/nyaa work
// when a tool is started in .github/scripts, as "go run -C" does.
func EnterRepo() error {
	for _, dir := range []string{".", filepath.Join("..", "..")} {
		if st, err := os.Stat(filepath.Join(dir, "indexers")); err == nil && st.IsDir() {
			return os.Chdir(dir)
		}
	}
	return errors.New("no indexers folder here; run this from the top of the repo")
}

// OpenFolder loads a site folder and checks its file names.
func OpenFolder(dir string) (*Folder, error) {
	c, err := Load(filepath.Join(dir, "card.json"))
	if err != nil {
		return nil, err
	}
	if c.ID != filepath.Base(dir) {
		return nil, fmt.Errorf("the folder is %q but the card's id is %q; they must match", filepath.Base(dir), c.ID)
	}
	if err := checkOwnID(dir, c.ID); err != nil {
		return nil, err
	}
	f := &Folder{Dir: dir, Card: c, Sample: filepath.Join(dir, "sample"+SampleExt[c.Reader.Type])}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	allowed := map[string]bool{"card.json": true, "expected.json": true, filepath.Base(f.Sample): true}
	if c.Uses != "" {
		allowed = map[string]bool{"card.json": true}
		f.Sample = ""
	}
	for _, e := range ents {
		if !allowed[e.Name()] {
			if c.Uses != "" {
				return nil, fmt.Errorf("%s: a card with uses has only card.json", e.Name())
			}
			return nil, fmt.Errorf("%s: only card.json, %s and expected.json belong here", e.Name(), filepath.Base(f.Sample))
		}
	}
	return f, nil
}

// ReadSample runs the card's reader on its saved answer.
func (f *Folder) ReadSample() ([]readers.Item, error) {
	raw, err := os.ReadFile(f.Sample)
	if err != nil {
		return nil, fmt.Errorf("no saved answer: add %s (cardtry -save makes it)", filepath.Base(f.Sample))
	}
	r, err := readers.Compile(f.Card.Reader, f.Card.Addresses[0])
	if err != nil {
		return nil, err
	}
	return r.Read(raw)
}

// ExpectedOf is what expected.json holds for these items: the count and the first three.
func ExpectedOf(items []readers.Item) Expected {
	n := min(3, len(items))
	return Expected{Count: len(items), First: items[:n]}
}

// Verify compares the sample with expected.json.
func (f *Folder) Verify() error {
	if f.Card.Uses != "" {
		return nil
	}
	items, err := f.ReadSample()
	if err != nil {
		return err
	}
	if len(items) == 0 {
		return errors.New("the saved answer gives no results; save one that has some")
	}
	b, err := os.ReadFile(filepath.Join(f.Dir, "expected.json"))
	if err != nil {
		return errors.New("no expected.json (cardcheck -write makes it from the saved answer)")
	}
	var want Expected
	if err := json.Unmarshal(b, &want); err != nil {
		return fmt.Errorf("expected.json: %w", err)
	}
	got := ExpectedOf(items)
	// Compare through JSON, the way the file is written.
	gb, _ := json.Marshal(got)
	var g Expected
	_ = json.Unmarshal(gb, &g)
	if g.Count != want.Count {
		return fmt.Errorf("the reader finds %d results; expected.json says %d", g.Count, want.Count)
	}
	for i := range want.First {
		if i >= len(g.First) || !reflect.DeepEqual(g.First[i], want.First[i]) {
			wb, _ := json.Marshal(want.First[i])
			var hb []byte
			if i < len(g.First) {
				hb, _ = json.Marshal(g.First[i])
			}
			return fmt.Errorf("result %d differs\n  expected: %s\n  read:     %s", i+1, wb, hb)
		}
	}
	return nil
}

// KeepsUses refuses another "uses" than the card has in the commit base. An
// Indexer someone added stays the type it was added as, so a card that
// changes it would stop that Indexer or no longer fit it.
func (f *Folder) KeepsUses(base string) error {
	if err := exec.Command("git", "rev-parse", "--verify", "--quiet", "--end-of-options", base+"^{commit}").Run(); err != nil {
		return fmt.Errorf("commit %q is not here, so \"uses\" can't be compared", base)
	}
	b, err := exec.Command("git", "show", base+":indexers/"+f.Card.ID+"/card.json").Output()
	if err != nil {
		return nil // a new site
	}
	var old struct {
		Uses string `json:"uses"`
	}
	if err := json.Unmarshal(b, &old); err != nil {
		return fmt.Errorf("the card in %s: %w", base, err)
	}
	if old.Uses != f.Card.Uses {
		return fmt.Errorf("uses was %q and is now %q; a published card keeps it, so make a new card with a new id", old.Uses, f.Card.Uses)
	}
	return nil
}

// WriteExpected saves expected.json from the sample.
func (f *Folder) WriteExpected() error {
	if f.Card.Uses != "" {
		return nil
	}
	items, err := f.ReadSample()
	if err != nil {
		return err
	}
	b, _ := json.MarshalIndent(ExpectedOf(items), "", "  ")
	return os.WriteFile(filepath.Join(f.Dir, "expected.json"), append(b, '\n'), 0o644)
}
