package card

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func passwordCard(format int, login string) []byte {
	return fmt.Appendf(nil, `{"format":%d,"id":"x","name":"X","about":"x","languages":["en"],"kinds":["movie"],"private":true,"addresses":["https://x.test"],"pacing":{"gap_ms":500,"per_hour":1,"timeout_ms":5000},"maintainers":["t"],
"sign_in":{"type":"password","login":{%s}},"search":{"path":"/s?q={text}","headers":{"Cookie":"{cookie}"}},"reader":{"type":"json","items":"*","fields":{"title":"n","link":"l"}}}`, format, login)
}

const goodLogin = `"path":"/login.php","user":"u","password":"p","signed_in":"a.out"`

// The same cases as HolyArrs' own check.
func TestPasswordCardCheck(t *testing.T) {
	for login, ok := range map[string]bool{
		goodLogin: true,
		goodLogin + `,"form":"form#in","submit":"/take.php","check":"/","fields":{"keep":"1"},"code":"c","error":".no"`: true,
		goodLogin + `,"picture":"img.c","picture_field":"x"`:                                                            true,
		goodLogin + `,"second":"pin","second_name":"PIN"`:                                                               true,
		goodLogin + `,"picture":"img.c"`:                                                                                false,
		goodLogin + `,"second":"pin"`:                                                                                   false,
		goodLogin + `,"submit":"//other.test/in"`:                                                                       false,
		goodLogin + `,"submit":"https://other.test/in"`:                                                                 false,
		goodLogin + `,"check":"/{cookie}"`:                                                                              false,
		goodLogin + `,"error":"p:hover"`:                                                                                false,
		goodLogin + `,"unknown":"x"`:                                                                                    false,
		`"path":"/login.php","user":"u","password":"p"`:                                                                 false,
		`"user":"u","password":"p","signed_in":"a"`:                                                                     false,
	} {
		for format, fine := range map[int]bool{1: false, 2: ok} {
			if _, err := Parse(passwordCard(format, login)); (err == nil) != fine {
				t.Errorf("format %d %s: %v", format, login, err)
			}
		}
	}
}

// What the bundle writes must still hold the sign-in page.
func TestPasswordCardKeepsLogin(t *testing.T) {
	c, err := Parse(passwordCard(2, goodLogin))
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(c)
	if err != nil || !strings.Contains(string(b), `"login":{"path":"/login.php"`) {
		t.Fatalf("%v %s", err, b)
	}
}
