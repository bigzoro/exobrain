package service

import (
	"testing"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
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

func TestEnsureReminderForPromise_CreateUpdate(t *testing.T) {
	d := setupTestDB(t)

	now := time.Now()
	due := now.Add(24 * time.Hour)
	p := &models.Promise{PersonID: 1, Text: "给小红发合同", DueAt: &due, Status: "pending"}
	if err := d.Create(p).Error; err != nil {
		t.Fatalf("create promise: %v", err)
	}

	if err := EnsureReminderForPromise(d, p); err != nil {
		t.Fatalf("ensure reminder: %v", err)
	}
	if p.ReminderID == nil || *p.ReminderID == 0 {
		t.Fatalf("reminder_id not set")
	}

	var r models.Reminder
	if err := d.First(&r, *p.ReminderID).Error; err != nil {
		t.Fatalf("load reminder: %v", err)
	}
	if r.Status != "pending" {
		t.Fatalf("unexpected reminder status: %s", r.Status)
	}
	if r.Text == "" {
		t.Fatalf("empty reminder text")
	}

	// Update due date and ensure reminder updated
	newDue := due.Add(24 * time.Hour)
	if err := d.Model(p).Update("due_at", newDue).Error; err != nil {
		t.Fatalf("update due_at: %v", err)
	}
	p.DueAt = &newDue
	if err := EnsureReminderForPromise(d, p); err != nil {
		t.Fatalf("ensure reminder 2: %v", err)
	}
	if err := d.First(&r, *p.ReminderID).Error; err != nil {
		t.Fatalf("load reminder 2: %v", err)
	}
	if r.WhenAt.Year() != newDue.Year() || r.WhenAt.Month() != newDue.Month() || r.WhenAt.Day() != newDue.Day() {
		t.Fatalf("when_at not aligned with new due date: %v vs %v", r.WhenAt, newDue)
	}
}

func TestSyncReminderStatusByPromise(t *testing.T) {
	d := setupTestDB(t)

	due := time.Now().Add(24 * time.Hour)
	p := &models.Promise{PersonID: 2, Text: "回访客户A", DueAt: &due, Status: "pending"}
	if err := d.Create(p).Error; err != nil {
		t.Fatalf("create promise: %v", err)
	}
	if err := EnsureReminderForPromise(d, p); err != nil {
		t.Fatalf("ensure reminder: %v", err)
	}

	// mark done -> reminder should be done
	if err := d.Model(p).Update("status", "done").Error; err != nil {
		t.Fatalf("update promise: %v", err)
	}
	p.Status = "done"
	if err := SyncReminderStatusByPromise(d, p); err != nil {
		t.Fatalf("sync status: %v", err)
	}

	var r models.Reminder
	if err := d.First(&r, *p.ReminderID).Error; err != nil {
		t.Fatalf("load reminder: %v", err)
	}
	if r.Status != "done" {
		t.Fatalf("reminder not closed: %s", r.Status)
	}
}
