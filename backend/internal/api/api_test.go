package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type respEnvelope struct {
	Ok   bool            `json:"ok"`
	Data json.RawMessage `json:"data"`
	Err  string          `json:"err"`
}

func setupAPI(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	// in-memory DB
	d, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	db.SetDBForTest(d)
	if err := models.AutoMigrate(db.DB()); err != nil {
		t.Fatalf("automigrate base: %v", err)
	}
	if err := db.DB().AutoMigrate(&models.Promise{}, &models.Contact{}, &models.Setting{}); err != nil {
		t.Fatalf("automigrate extra: %v", err)
	}

	// seed a person
	_ = db.DB().Create(&models.Person{Name: "小红"}).Error

	r := gin.New()
	api := r.Group("/api")
	mountPromises(api)
	mountPeopleExtra(api)
	mountSettings(api)
	mountDigest(api)
	mountCalendar(api)
	return r
}

func doJSON(t *testing.T, r http.Handler, method, path string, body any) respEnvelope {
	t.Helper()
	var buf *bytes.Reader
	if body != nil {
		bs, _ := json.Marshal(body)
		buf = bytes.NewReader(bs)
	} else {
		buf = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code >= 400 {
		t.Fatalf("http %s %s -> %d, body=%s", method, path, w.Code, w.Body.String())
	}
	var env respEnvelope
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !env.Ok {
		t.Fatalf("response error: %s", env.Err)
	}
	return env
}

func TestPromisesCRUDAndOverview(t *testing.T) {
	r := setupAPI(t)

	// create
	due := time.Now().Add(24 * time.Hour)
	env := doJSON(t, r, "POST", "/api/promises", map[string]any{
		"person_id": 1,
		"text":      "给小红发合同",
		"due_at":    due,
		"status":    "pending",
	})
	var created models.Promise
	_ = json.Unmarshal(env.Data, &created)
	if created.ID == 0 {
		t.Fatalf("no id")
	}

	// overview
	env = doJSON(t, r, "GET", "/api/promises/overview", nil)
	var ov struct{ Today, Week, Overdue, Future, Nodue []models.Promise }
	_ = json.Unmarshal(env.Data, &ov)
	if len(ov.Today)+len(ov.Week)+len(ov.Overdue)+len(ov.Future)+len(ov.Nodue) == 0 {
		t.Fatalf("empty overview")
	}

	// mark done
	env = doJSON(t, r, "PATCH", fmt.Sprintf("/api/promises/%d", created.ID), map[string]any{"status": "done"})
	var updated models.Promise
	_ = json.Unmarshal(env.Data, &updated)
	if strings.ToLower(updated.Status) != "done" {
		t.Fatalf("status not updated")
	}
}

func TestPeopleBatch(t *testing.T) {
	r := setupAPI(t)
	env := doJSON(t, r, "GET", "/api/people/batch?ids=1,2,3", nil)
	var out struct {
		List []models.Person   `json:"list"`
		Map  map[string]string `json:"map"`
	}
	_ = json.Unmarshal(env.Data, &out)
	if len(out.Map) == 0 || out.Map["1"] == "" {
		t.Fatalf("missing name map: %+v", out.Map)
	}
}

func TestSettingsDigestCalendar(t *testing.T) {
	r := setupAPI(t)

	// settings put/get
	doJSON(t, r, "PUT", "/api/settings", map[string]string{"digest_email": "you@example.com", "ics_token": "abc"})
	env := doJSON(t, r, "GET", "/api/settings", nil)
	var kv map[string]string
	_ = json.Unmarshal(env.Data, &kv)
	if kv["digest_email"] == "" {
		t.Fatalf("digest_email not saved")
	}

	// digest send (no postmark -> preview)
	env = doJSON(t, r, "POST", "/api/digest/send?range=weekly", nil)
	var preview map[string]any
	_ = json.Unmarshal(env.Data, &preview)
	if preview["preview"] == nil && os.Getenv("POSTMARK_SERVER_TOKEN") == "" {
		t.Fatalf("expect preview when no postmark")
	}

	// calendar.ics forbidden with wrong token
	req := httptest.NewRequest("GET", "/api/calendar.ics?token=wrong", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 403 && w.Code != 401 {
		t.Fatalf("expect forbidden/unauthorized, got %d", w.Code)
	}

	// rotate token then request
	env = doJSON(t, r, "POST", "/api/settings/rotate-ics-token", nil)
	var rot struct {
		IcsToken string `json:"ics_token"`
	}
	_ = json.Unmarshal(env.Data, &rot)
	if rot.IcsToken == "" {
		t.Fatalf("no token")
	}

	req2 := httptest.NewRequest("GET", "/api/calendar.ics?token="+rot.IcsToken, nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != 200 || !strings.HasPrefix(w2.Body.String(), "BEGIN:VCALENDAR") {
		t.Fatalf("invalid ics response: %d, %s", w2.Code, w2.Body.String())
	}
}
