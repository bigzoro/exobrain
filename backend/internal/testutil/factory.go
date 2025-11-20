package testutil

import (
	"encoding/json"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"gorm.io/datatypes"
)

// Factory 测试数据工厂
type Factory struct{}

// NewFactory 创建测试数据工厂
func NewFactory() *Factory {
	return &Factory{}
}

// CreateUser 创建测试用户
func (f *Factory) CreateUser(username, email string) *models.User {
	user := &models.User{
		Username: username,
		Email:    email,
		Password: "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy",
		IsActive: true,
	}
	db.DB().Create(user)
	return user
}

// CreateNote 创建测试笔记
func (f *Factory) CreateNote(title, raw string, folderID *uint) *models.Note {
	note := &models.Note{
		Title:    title,
		Raw:      raw,
		Clean:    raw,
		Source:   "test",
		FolderID: folderID,
	}
	db.DB().Create(note)
	return note
}

// CreateNoteWithTags 创建带标签的笔记
func (f *Factory) CreateNoteWithTags(title, raw string, tags []string) *models.Note {
	tagsJSON, _ := json.Marshal(tags)
	note := &models.Note{
		Title: title,
		Raw:   raw,
		Clean: raw,
		Source: "test",
		Tags:  datatypes.JSON(tagsJSON),
	}
	db.DB().Create(note)
	return note
}

// CreateReminder 创建测试提醒
func (f *Factory) CreateReminder(text string, whenAt time.Time) *models.Reminder {
	reminder := &models.Reminder{
		Text:    text,
		WhenAt:  whenAt,
		Channel: "app",
		Status:  "pending",
	}
	db.DB().Create(reminder)
	return reminder
}

// CreateFolder 创建测试文件夹
func (f *Factory) CreateFolder(name string, parentID *uint) *models.Folder {
	path := "/" + name
	if parentID != nil && *parentID > 0 {
		var parent models.Folder
		if err := db.DB().First(&parent, *parentID).Error; err == nil && parent.Path != "" {
			path = parent.Path + path
		}
	}
	folder := &models.Folder{
		Name:     name,
		ParentID: parentID,
		Path:     path,
	}
	db.DB().Create(folder)
	return folder
}

// CreatePerson 创建测试人物
func (f *Factory) CreatePerson(name string) *models.Person {
	person := &models.Person{
		Name: name,
	}
	db.DB().Create(person)
	return person
}

// CreatePromise 创建测试承诺
func (f *Factory) CreatePromise(personID uint, text string, dueAt *time.Time) *models.Promise {
	promise := &models.Promise{
		PersonID: personID,
		Text:     text,
		DueAt:    dueAt,
		Status:   "pending",
	}
	db.DB().Create(promise)
	return promise
}

// CreateEdge 创建测试边（知识图谱）
func (f *Factory) CreateEdge(fromType string, fromID uint, toType string, toID uint, label string) *models.Edge {
	edge := &models.Edge{
		FromType: fromType,
		FromID:   fromID,
		ToType:   toType,
		ToID:     toID,
		Label:    label,
		Weight:   1,
	}
	db.DB().Create(edge)
	return edge
}

// CleanupAll 清理所有测试数据
func (f *Factory) CleanupAll() {
	db.DB().Exec("DELETE FROM edges")
	db.DB().Exec("DELETE FROM reminders")
	db.DB().Exec("DELETE FROM notes")
	db.DB().Exec("DELETE FROM folders")
	db.DB().Exec("DELETE FROM people")
	db.DB().Exec("DELETE FROM promises")
	db.DB().Exec("DELETE FROM users")
}

