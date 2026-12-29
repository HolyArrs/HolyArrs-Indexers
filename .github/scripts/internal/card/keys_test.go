package card

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// free, utc_offset and error_from need format 2, so older installs skip the
// card instead of refusing a key, and the list keeps them.
func TestFormat2ReaderKeys(t *testing.T) {
	card := func(format int, typ, extra, fields string) string {
		return fmt.Sprintf(`{"format":%d,"id":"x","name":"X","about":"x","languages":["en"],"kinds":["music"],"private":false,"addresses":["https://x.test"],"sign_in":{"type":"none"},"pacing":{"gap_ms":500,"per_hour":1,"timeout_ms":5000},"maintainers":["t"],"search":{"path":"/a?q={text}"},"reader":{"type":%q,"items":"tr"%s,"fields":{"title":"t","link":"u"%s}}}`, format, typ, extra, fields)
	}
	for _, c := range []struct {
		name, typ, extra, fields string
		format                   int
		ok                       bool
	}{
		{"all three", "json", `,"utc_offset":2,"error_from":"error"`, `,"free":"f"`, 2, true},
		{"free on 1", "json", "", `,"free":"f"`, 1, false},
		{"offset on 1", "json", `,"utc_offset":2`, "", 1, false},
		{"error_from on 1", "json", `,"error_from":"error"`, "", 1, false},
		{"offset too far", "json", `,"utc_offset":15`, "", 2, false},
		{"error_from on html", "html", `,"error_from":"error"`, "", 2, false},
	} {
		got, err := Parse([]byte(card(c.format, c.typ, c.extra, c.fields)))
		if (err == nil) != c.ok {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if !c.ok {
			continue
		}
		b, err := json.Marshal(got)
		for _, k := range []string{`"utc_offset":2`, `"error_from":"error"`, `"free":`} {
			if err != nil || !strings.Contains(string(b), k) {
				t.Errorf("the list loses %s: %s %v", k, b, err)
			}
		}
	}
}
