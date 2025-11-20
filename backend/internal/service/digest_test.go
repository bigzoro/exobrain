package service

import (
	"strings"
	"testing"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupDigestDB(t *testing.T) *gorm.DB {
	t.Helper()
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
	return d
}

func TestCollectAndRenderDigest(t *testing.T) {
	_ = setupDigestDB(t)

	now := time.Now()
	over := now.Add(-24 * time.Hour)
	today := now
	wk := now.Add(3 * 24 * time.Hour)
	fut := now.Add(30 * 24 * time.Hour)

	push := func(text string, due *time.Time) {
		p := &models.Promise{PersonID: 1, Text: text, Status: "pending", DueAt: due}
		if err := db.DB().Create(p).Error; err != nil {
			t.Fatalf("seed: %v", err)
		}
	}

	push("已逾期任务", &over)
	push("今天到期", &today)
	push("本周内到期", &wk)
	push("未来任务", &fut)
	push("无截止", nil)

	data, err := CollectPromiseDigest(now)
	if err != nil {
		t.Fatalf("collect: %v", err)
	}
	if len(data.Overdue) != 1 || len(data.Today) != 1 || len(data.Week) != 1 || len(data.Future) != 1 || len(data.NoDue) != 1 {
		t.Fatalf("unexpected grouping counts: %+v", data)
	}

	html := RenderDigestHTML(data)
	if !strings.Contains(html, "本期承诺概要") || !strings.Contains(html, "今日到期") {
		t.Fatalf("missing sections in html")
	}
}
