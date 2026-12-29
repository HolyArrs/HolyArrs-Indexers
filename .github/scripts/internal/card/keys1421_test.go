package card

import (
	"path/filepath"
	"strings"
	"testing"
)

const siteCard = `{"format":2,"id":"x","name":"X","about":"x","languages":["en"],"kinds":["movie"],"private":false,"addresses":["https://x.test"],"sign_in":{"type":"none"},"pacing":{"gap_ms":500,"per_hour":1,"timeout_ms":5000},"search":{"path":"/s?q={text}&c={categories}"},"categories":{"movie":["1","2"]},"reader":{"type":"html","items":"tr","fields":{"title":"a","link":"a"}},"maintainers":["t"]}`

// The keys HolyArrs 1.4.21 added, and what each may stand with.
func TestNewKeys(t *testing.T) {
	key := []string{`{"type":"none"}`, `{"type":"key","user":"user id","refused_404":true}`, `q={text}`, `q={text}&k={key}&u={user}`}
	for name, c := range map[string]struct {
		swap []string
		ok   bool
	}{
		"plain":                 {nil, true},
		"moved_from":            {[]string{`"sign_in"`, `"moved_from":["https://old.test"],"sign_in"`}, true},
		"moved_from, bad":       {[]string{`"sign_in"`, `"moved_from":["http://old.test"],"sign_in"`}, false},
		"moved_from, same":      {[]string{`"sign_in"`, `"moved_from":["https://x.test"],"sign_in"`}, false},
		"moved_from with a key": {append([]string{`"sign_in"`, `"moved_from":["https://old.test"],"sign_in"`}, key...), false},
		"user":                  {key, true},
		"slot, no user":         {[]string{`{"type":"none"}`, `{"type":"key"}`, `q={text}`, `q={text}&k={key}&u={user}`}, false},
		"name, no slot":         {[]string{`{"type":"none"}`, `{"type":"key","user":"user id"}`, `q={text}`, `q={text}&k={key}`}, false},
		"refused_404, no key":   {[]string{`{"type":"none"}`, `{"type":"none","refused_404":true}`}, false},
		"category_join":         {[]string{`"categories":{`, `"category_join":";","categories":{`}, true},
		"category_join, unused": {[]string{`&c={categories}`, ``, `"categories":{`, `"category_join":";","categories":{`}, false},
		"imdb_then_title":       {[]string{`"reader"`, `"search_text":"imdb_then_title","reader"`}, true},
		"episode_plain":         {[]string{`"reader"`, `"search_text":"episode_plain","reader"`}, true},
		"charset":               {[]string{`"items"`, `"charset":"windows-1251","items"`}, true},
		"charset, other":        {[]string{`"items"`, `"charset":"koi8-r","items"`}, false},
		"page_link, need_size":  {[]string{`"items"`, `"page_link":true,"need_size":true,"items"`}, true},
		"prefix":                {[]string{`"link":"a"`, `"link":{"from":"a","prefix":"/d"}`}, true},
		"nth-last-child":        {[]string{`"link":"a"`, `"link":"td:nth-last-child(2)"`}, true},
		"-cookie id":            {[]string{`"id":"x"`, `"id":"x-cookie"`}, false},
	} {
		s := siteCard
		for i := 0; i < len(c.swap); i += 2 {
			s = strings.Replace(s, c.swap[i], c.swap[i+1], 1)
		}
		if _, err := Parse([]byte(s)); (err == nil) != c.ok {
			t.Errorf("%s: %v", name, err)
		}
		// Not one of them is allowed on a format 1 card: older versions would skip it.
		if name == "plain" || !c.ok {
			continue
		}
		if _, err := Parse([]byte(strings.Replace(s, `"format":2`, `"format":1`, 1))); err == nil || !strings.Contains(err.Error(), "needs format 2") && !strings.Contains(err.Error(), "need format 2") {
			t.Errorf("%s in format 1: %v", name, err)
		}
	}
}

// The requests of the cards that use the new keys, as HolyArrs sends them.
func TestNewKeysBuild(t *testing.T) {
	c, err := Load(filepath.Join("..", "..", "..", "..", "indexers", "iptorrents", "card.json"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := c.Build(&c.Search, c.Addresses[0], Query{Text: "a b", Kind: "tv", Key: "k", User: "5"})
	if err != nil || b.URL != "https://iptorrents.com/t.rss?u=5;tp=k;73;60;download;q=a+b" {
		t.Fatal(b.URL, err)
	}
}
