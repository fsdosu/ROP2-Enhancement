package handler

import (
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"os"
	"rop2-api/model"
	"rop2-api/utils"
	"strings"
	"testing"
)

// Local opt-in integration test against the demo fixtures.
func TestPrivateScheduleNotes(t *testing.T) {
	configDir := os.Getenv("ROP_REVIEW_FIXTURE_DIR")
	if configDir == "" {
		t.Skip("requires local demo database")
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(configDir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(cwd)
	utils.Init()
	if !strings.Contains(utils.Cfg.DSN, "@tcp(127.0.0.1:13306)/rop2?") {
		t.Fatal("expected local demo")
	}
	utils.Cfg.MigrateDb = false
	utils.IdentityKey = []byte("local-test-only")
	model.Init()
	r := gin.New()
	interviewInit(r.Group(""))
	a, b := "testNoteA", "testNoteB"
	call := func(user, method, path, body string, level model.PermLevel, code int) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set(TOKEN_KEY, tokenForAdmin(model.Admin{ZjuId: user, At: model.TestOrgId, Nickname: user, Level: level}))
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != code {
			t.Fatalf("%s: %d", path, w.Code)
		}
		return w.Body.String()
	}
	read := func(user string) model.ScheduleNote {
		var v struct{ Schedules []model.ScheduleNote }
		data := call(user, "GET", "/interview/schedule?id=1&withNotes=true", "", model.Maintainer, 200)
		if json.Unmarshal([]byte(data), &v) != nil || len(v.Schedules) == 0 {
			t.Fatal("missing fixtures")
		}
		return v.Schedules[0]
	}
	row := read(a)
	if row.Note != "" || read(b).Note != "" {
		t.Fatal("expected empty notes")
	}
	save := func(user, account, note string, iv, code int, level model.PermLevel) {
		call(user, "POST", "/interview/schedule/note", fmt.Sprintf(`{"id":%d,"scheduleId":%d,"account":%q,"note":%q}`, iv, row.Id, account, note), level, code)
	}
	m := model.Maintainer
	rate := func(user, account, note, pref string, code int) {
		call(user, "POST", "/interview/schedule/note", fmt.Sprintf(`{"id":1,"scheduleId":%d,"account":%q,"note":%q,"preference":%q}`, row.Id, account, note, pref), m, code)
	}
	defer rate(a, a, "", "", 200)
	defer rate(b, b, "", "", 200)
	rate(a, a, "", "推荐", 200)
	if read(a).Preference != "推荐" || read(b).Preference != "" {
		t.Fatal("preference isolation")
	}
	rate(b, a, "", "待定", 403)
	rate(b, b, "", "invalid", 400)
	rate(a, a, "first", "待定", 200)
	if read(b).Note != "" {
		t.Fatal("leak")
	}
	rate(b, b, "second", "不推荐", 200)
	save(a, a, "edited", 1, 200, m)
	save(b, a, "wrong", 1, 403, m)
	save(b, b, "wrong", 2, 404, m)
	save(a, a, "wrong", 1, 403, model.Observer)
	if read(a).Preference != "待定" || read(b).Preference != "不推荐" || read(a).Note != "edited" || read(b).Note != "second" {
		t.Fatal("overwrite")
	}
	rate(a, a, "edited", "", 200)
	if read(a).Note != "edited" || read(a).Preference != "" {
		t.Fatal("clear preference")
	}
	rate(a, a, "", "", 200)
	if read(a).Note != "" || read(b).Note != "second" {
		t.Fatal("clear")
	}
}
