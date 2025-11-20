package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/testutil"
)

func setupFoldersTest(t *testing.T) *testutil.TestSetup {
	t.Helper()
	setup := testutil.SetupTestEnv(t)
	
	api := setup.Router.Group("/api")
	mountFolders(api)
	
	return setup
}

func TestCreateFolder(t *testing.T) {
	setup := setupFoldersTest(t)

	req := map[string]interface{}{
		"name": "测试文件夹",
	}
	w := setup.DoJSONRequest(t, "POST", "/api/folders", req)

	testutil.AssertSuccess(t, w, http.StatusOK)

	env := testutil.ParseResponseEnvelope(t, w)
	var folder models.Folder
	if err := json.Unmarshal(env.Data, &folder); err != nil {
		t.Fatalf("unmarshal folder: %v", err)
	}

	if folder.Name != "测试文件夹" {
		t.Errorf("expected name '测试文件夹', got '%s'", folder.Name)
	}
	if folder.Path != "/测试文件夹" {
		t.Errorf("expected path '/测试文件夹', got '%s'", folder.Path)
	}
}

func TestCreateFolder_WithParent(t *testing.T) {
	setup := setupFoldersTest(t)

	// 先创建父文件夹
	parentReq := map[string]interface{}{
		"name": "父文件夹",
	}
	parentW := setup.DoJSONRequest(t, "POST", "/api/folders", parentReq)
	testutil.AssertSuccess(t, parentW, http.StatusOK)

	var parentFolder models.Folder
	parentEnv := testutil.ParseResponseEnvelope(t, parentW)
	json.Unmarshal(parentEnv.Data, &parentFolder)

	// 创建子文件夹
	childReq := map[string]interface{}{
		"name":      "子文件夹",
		"parent_id": parentFolder.ID,
	}
	w := setup.DoJSONRequest(t, "POST", "/api/folders", childReq)

	testutil.AssertSuccess(t, w, http.StatusOK)

	env := testutil.ParseResponseEnvelope(t, w)
	var childFolder models.Folder
	if err := json.Unmarshal(env.Data, &childFolder); err != nil {
		t.Fatalf("unmarshal folder: %v", err)
	}

	if childFolder.ParentID == nil || *childFolder.ParentID != parentFolder.ID {
		t.Errorf("expected parent_id %d, got %v", parentFolder.ID, childFolder.ParentID)
	}
	if childFolder.Path != "/父文件夹/子文件夹" {
		t.Errorf("expected path '/父文件夹/子文件夹', got '%s'", childFolder.Path)
	}
}

func TestCreateFolder_InvalidInput(t *testing.T) {
	setup := setupFoldersTest(t)

	testCases := []struct {
		name       string
		req        map[string]interface{}
		expectCode int
	}{
		{
			name:       "缺少名称",
			req:        map[string]interface{}{},
			expectCode: http.StatusBadRequest,
		},
		{
			name:       "空名称",
			req:        map[string]interface{}{"name": ""},
			expectCode: http.StatusBadRequest,
		},
		{
			name:       "父文件夹不存在",
			req:        map[string]interface{}{"name": "测试", "parent_id": 99999},
			expectCode: http.StatusNotFound,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			w := setup.DoJSONRequest(t, "POST", "/api/folders", tc.req)
			testutil.AssertError(t, w, tc.expectCode)
		})
	}
}

func TestListFolders(t *testing.T) {
	setup := setupFoldersTest(t)

	// 创建几个文件夹
	factory := testutil.NewFactory()
	factory.CreateFolder("文件夹1", nil)
	factory.CreateFolder("文件夹2", nil)

	w := setup.DoJSONRequest(t, "GET", "/api/folders", nil)

	testutil.AssertSuccess(t, w, http.StatusOK)

	env := testutil.ParseResponseEnvelope(t, w)
	var folders []models.Folder
	if err := json.Unmarshal(env.Data, &folders); err != nil {
		t.Fatalf("unmarshal folders: %v", err)
	}

	if len(folders) < 2 {
		t.Errorf("expected at least 2 folders, got %d", len(folders))
	}
}

func TestGetFolder(t *testing.T) {
	setup := setupFoldersTest(t)

	// 创建文件夹
	factory := testutil.NewFactory()
	folder := factory.CreateFolder("测试文件夹", nil)

	w := setup.DoJSONRequest(t, "GET", fmt.Sprintf("/api/folders/%d", folder.ID), nil)

	testutil.AssertSuccess(t, w, http.StatusOK)

	env := testutil.ParseResponseEnvelope(t, w)
	var gotFolder models.Folder
	if err := json.Unmarshal(env.Data, &gotFolder); err != nil {
		t.Fatalf("unmarshal folder: %v", err)
	}

	if gotFolder.Name != "测试文件夹" {
		t.Errorf("expected name '测试文件夹', got '%s'", gotFolder.Name)
	}
}

func TestGetFolder_NotFound(t *testing.T) {
	setup := setupFoldersTest(t)

	w := setup.DoJSONRequest(t, "GET", "/api/folders/99999", nil)

	testutil.AssertError(t, w, http.StatusNotFound)
}

func TestUpdateFolder(t *testing.T) {
	setup := setupFoldersTest(t)

	// 创建文件夹
	factory := testutil.NewFactory()
	folder := factory.CreateFolder("原始名称", nil)

	// 更新文件夹
	req := map[string]interface{}{
		"name":  "更新后的名称",
		"color": "#FF0000",
	}
	w := setup.DoJSONRequest(t, "PATCH", fmt.Sprintf("/api/folders/%d", folder.ID), req)

	testutil.AssertSuccess(t, w, http.StatusOK)

	// 验证更新
	var updatedFolder models.Folder
	db.DB().First(&updatedFolder, folder.ID)
	if updatedFolder.Name != "更新后的名称" {
		t.Errorf("expected name '更新后的名称', got '%s'", updatedFolder.Name)
	}
	if updatedFolder.Color != "#FF0000" {
		t.Errorf("expected color '#FF0000', got '%s'", updatedFolder.Color)
	}
}

func TestUpdateFolder_NotFound(t *testing.T) {
	setup := setupFoldersTest(t)

	req := map[string]interface{}{
		"name": "更新后的名称",
	}
	w := setup.DoJSONRequest(t, "PATCH", "/api/folders/99999", req)

	testutil.AssertError(t, w, http.StatusNotFound)
}

func TestDeleteFolder(t *testing.T) {
	setup := setupFoldersTest(t)

	// 创建文件夹
	factory := testutil.NewFactory()
	folder := factory.CreateFolder("待删除的文件夹", nil)
	folderID := folder.ID

	// 删除文件夹
	w := setup.DoJSONRequest(t, "DELETE", fmt.Sprintf("/api/folders/%d", folderID), nil)

	testutil.AssertSuccess(t, w, http.StatusOK)

	// 验证已删除
	var deletedFolder models.Folder
	err := db.DB().First(&deletedFolder, folderID).Error
	if err == nil {
		t.Error("expected folder to be deleted")
	}
}

func TestDeleteFolder_NotFound(t *testing.T) {
	setup := setupFoldersTest(t)

	w := setup.DoJSONRequest(t, "DELETE", "/api/folders/99999", nil)

	testutil.AssertError(t, w, http.StatusNotFound)
}

func TestListFolderNotes(t *testing.T) {
	setup := setupFoldersTest(t)

	// 创建文件夹和笔记
	factory := testutil.NewFactory()
	folder := factory.CreateFolder("测试文件夹", nil)
	factory.CreateNote("笔记1", "内容1", &folder.ID)
	factory.CreateNote("笔记2", "内容2", &folder.ID)

	w := setup.DoJSONRequest(t, "GET", fmt.Sprintf("/api/folders/%d/notes", folder.ID), nil)

	testutil.AssertSuccess(t, w, http.StatusOK)

	env := testutil.ParseResponseEnvelope(t, w)
	var notes []models.Note
	if err := json.Unmarshal(env.Data, &notes); err != nil {
		t.Fatalf("unmarshal notes: %v", err)
	}

	if len(notes) < 2 {
		t.Errorf("expected at least 2 notes, got %d", len(notes))
	}
}

