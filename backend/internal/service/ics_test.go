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

func setupICSDB(t *testing.T) *gorm.DB {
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

func TestGenerateICS(t *testing.T) {
	_ = setupICSDB(t)

	due := time.Now().Add(48 * time.Hour)
	p := &models.Promise{PersonID: 1, Text: "准备周会材料", Status: "pending", DueAt: &due}
	if err := db.DB().Create(p).Error; err != nil {
		t.Fatalf("seed promise: %v", err)
	}

	r := &models.Reminder{Text: "提醒：准备周会材料", Channel: "app", Status: "pending", WhenAt: time.Now().Add(24 * time.Hour)}
	if err := db.DB().Create(r).Error; err != nil {
		t.Fatalf("seed reminder: %v", err)
	}

	buf, err := GenerateICS(time.Now())
	if err != nil {
		t.Fatalf("ics: %v", err)
	}
	s := string(buf)
	if !strings.HasPrefix(s, "BEGIN:VCALENDAR") || !strings.Contains(s, "SUMMARY:") {
		t.Fatalf("invalid ics content")
	}
}
