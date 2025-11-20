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

func setupTagsTest(t *testing.T) *testutil.TestSetup {
	t.Helper()
	setup := testutil.SetupTestEnv(t)
	
	api := setup.Router.Group("/api")
	mountTags(api)
	
	return setup
}

func TestListTags(t *testing.T) {
	setup := setupTagsTest(t)

	// 创建带标签的笔记
	factory := testutil.NewFactory()
	factory.CreateNoteWithTags("笔记1", "内容1", []string{"标签1", "标签2"})
	factory.CreateNoteWithTags("笔记2", "内容2", []string{"标签2", "标签3"})

	w := setup.DoJSONRequest(t, "GET", "/api/tags", nil)

	testutil.AssertSuccess(t, w, http.StatusOK)

	env := testutil.ParseResponseEnvelope(t, w)
	var tags []string
	if err := json.Unmarshal(env.Data, &tags); err != nil {
		t.Fatalf("unmarshal tags: %v", err)
	}

	// 验证标签
	tagMap := make(map[string]bool)
	for _, tag := range tags {
		tagMap[tag] = true
	}

	if !tagMap["标签1"] {
		t.Error("expected tag '标签1'")
	}
	if !tagMap["标签2"] {
		t.Error("expected tag '标签2'")
	}
	if !tagMap["标签3"] {
		t.Error("expected tag '标签3'")
	}
}

func TestListTags_Empty(t *testing.T) {
	setup := setupTagsTest(t)

	w := setup.DoJSONRequest(t, "GET", "/api/tags", nil)

	testutil.AssertSuccess(t, w, http.StatusOK)

	env := testutil.ParseResponseEnvelope(t, w)
	var tags []string
	if err := json.Unmarshal(env.Data, &tags); err != nil {
		t.Fatalf("unmarshal tags: %v", err)
	}

	if len(tags) != 0 {
		t.Errorf("expected 0 tags, got %d", len(tags))
	}
}

func TestGetTagStats(t *testing.T) {
	setup := setupTagsTest(t)

	// 创建带标签的笔记
	factory := testutil.NewFactory()
	factory.CreateNoteWithTags("笔记1", "内容1", []string{"标签1", "标签2"})
	factory.CreateNoteWithTags("笔记2", "内容2", []string{"标签2", "标签3"})
	factory.CreateNoteWithTags("笔记3", "内容3", []string{"标签2"})

	w := setup.DoJSONRequest(t, "GET", "/api/tags/stats", nil)

	testutil.AssertSuccess(t, w, http.StatusOK)

	env := testutil.ParseResponseEnvelope(t, w)
	var stats []map[string]interface{}
	if err := json.Unmarshal(env.Data, &stats); err != nil {
		t.Fatalf("unmarshal stats: %v", err)
	}

	// 验证统计
	statsMap := make(map[string]int)
	for _, stat := range stats {
		tag := stat["tag"].(string)
		count := int(stat["count"].(float64))
		statsMap[tag] = count
	}

	if statsMap["标签1"] != 1 {
		t.Errorf("expected tag '标签1' count 1, got %d", statsMap["标签1"])
	}
	if statsMap["标签2"] != 3 {
		t.Errorf("expected tag '标签2' count 3, got %d", statsMap["标签2"])
	}
	if statsMap["标签3"] != 1 {
		t.Errorf("expected tag '标签3' count 1, got %d", statsMap["标签3"])
	}
}

func TestSetTagColor(t *testing.T) {
	setup := setupTagsTest(t)

	req := map[string]interface{}{
		"color": "#FF0000",
	}
	w := setup.DoJSONRequest(t, "POST", "/api/tags/测试标签/color", req)

	testutil.AssertSuccess(t, w, http.StatusOK)

	// 验证颜色已保存
	var setting models.Setting
	if err := db.DB().Where("key = ?", "tag_color_测试标签").First(&setting).Error; err != nil {
		t.Fatalf("tag color not saved: %v", err)
	}

	if setting.Value != "#FF0000" {
		t.Errorf("expected color '#FF0000', got '%s'", setting.Value)
	}
}

func TestSetTagColor_InvalidInput(t *testing.T) {
	setup := setupTagsTest(t)

	testCases := []struct {
		name       string
		req        map[string]interface{}
		expectCode int
	}{
		{
			name:       "缺少颜色",
			req:        map[string]interface{}{},
			expectCode: http.StatusBadRequest,
		},
		{
			name:       "空颜色",
			req:        map[string]interface{}{"color": ""},
			expectCode: http.StatusBadRequest,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			w := setup.DoJSONRequest(t, "POST", "/api/tags/测试标签/color", tc.req)
			testutil.AssertError(t, w, tc.expectCode)
		})
	}
}

func TestListTags_Deduplication(t *testing.T) {
	setup := setupTagsTest(t)

	// 创建多个带相同标签的笔记
	factory := testutil.NewFactory()
	for i := 0; i < 5; i++ {
		factory.CreateNoteWithTags(fmt.Sprintf("笔记%d", i), "内容", []string{"重复标签"})
	}

	w := setup.DoJSONRequest(t, "GET", "/api/tags", nil)

	testutil.AssertSuccess(t, w, http.StatusOK)

	env := testutil.ParseResponseEnvelope(t, w)
	var tags []string
	if err := json.Unmarshal(env.Data, &tags); err != nil {
		t.Fatalf("unmarshal tags: %v", err)
	}

	// 验证标签去重
	count := 0
	for _, tag := range tags {
		if tag == "重复标签" {
			count++
		}
	}

	if count != 1 {
		t.Errorf("expected tag '重复标签' to appear once, got %d times", count)
	}
}

