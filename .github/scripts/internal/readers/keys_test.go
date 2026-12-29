package readers

import (
	"errors"
	"testing"
	"time"
)

func TestFreeOffsetAndSiteReason(t *testing.T) {
	s := spec(t, `{"type":"json","items":"r","utc_offset":2,"error_from":"error","signed_out_if":["bad credentials"],"fields":{"title":"t","link":"u","date":"d","free":"f"}}`)
	items := read(t, s, `{"r":[{"t":"bad credentials","u":"/1","d":"2026-01-02 03:00:00","f":"true"},{"t":"b","u":"/2","d":"2026-01-02T03:00:00Z","f":"false false"}]}`)
	if len(items) != 2 || !items[0].Free || items[1].Free ||
		items[0].Published.Hour() != 1 || !items[1].Published.Equal(time.Date(2026, 1, 2, 3, 0, 0, 0, time.UTC)) {
		t.Fatalf("got %+v", items)
	}
	r, err := Compile(s, "https://x.test/")
	if err != nil {
		t.Fatal(err)
	}
	var site *SiteError
	if _, err := r.Read([]byte(`{"error":"rate limit"}`)); !errors.As(err, &site) || site.Reason != "rate limit" {
		t.Fatalf("got %v", err)
	}
	// The words count in the reason, and on a page that is not json.
	for _, raw := range []string{`{"error":"bad credentials"}`, `<html>Bad credentials</html>`} {
		if _, err := r.Read([]byte(raw)); !errors.Is(err, ErrSignedOut) {
			t.Errorf("%s: got %v", raw, err)
		}
	}
}

// Only a whole &name; escape is read: "Salt&section" must stay as written.
func TestEscapedJSONNames(t *testing.T) {
	s := spec(t, `{"type":"json","items":"*","fields":{"title":"t","link":"u"}}`)
	items := read(t, s, `[{"t":"Tom &amp; Jerry &quot;Hi&quot; &#39;x&#x27; Salt&section &amp","u":"/1"}]`)
	if want := `Tom & Jerry "Hi" 'x' Salt&section &amp`; len(items) != 1 || items[0].Title != want {
		t.Fatalf("got %+v, want %q", items, want)
	}
}
