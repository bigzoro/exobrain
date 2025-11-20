package extract

import (
	"testing"
)

func TestMeetingWithExplicitTime_GeneratesReminder(t *testing.T) {
	raw := "项目讨论：2025年11月12日10:30 会议纪要"
	keywords := []string{"会议", "复盘", "纪要", "meeting"}
	res := ExtractByRules(raw, keywords, "09:00", false)

	if !hasTag(res.Tags, "会议") {
		t.Fatalf("expected tag '会议' to be present, got %v", res.Tags)
	}
	if len(res.SuggestReminders) != 1 {
		t.Fatalf("expected 1 reminder, got %d", len(res.SuggestReminders))
	}
	got := res.SuggestReminders[0]
	if got.When != "2025-11-12 10:30" {
		t.Fatalf("expected When=2025-11-12 10:30, got %q", got.When)
	}
	if got.Text != "会议" {
		t.Fatalf("expected Text='会议', got %q", got.Text)
	}
}

func TestAnyDateWithoutMeeting_DefaultHM_OnlyWhenEnabled(t *testing.T) {
	raw := "小红的生日是1998年5月20日"
	keywords := []string{"会议", "复盘", "纪要", "meeting"}

	// anyDateToReminder = false → 不应生成建议提醒
	res0 := ExtractByRules(raw, keywords, "09:00", false)
	if len(res0.SuggestReminders) != 0 {
		t.Fatalf("expected 0 reminders when anyDateToReminder=false, got %d", len(res0.SuggestReminders))
	}

	// anyDateToReminder = true → 生成 1 条，且使用 default HM
	res1 := ExtractByRules(raw, keywords, "09:00", true)
	if len(res1.SuggestReminders) != 1 {
		t.Fatalf("expected 1 reminder when anyDateToReminder=true, got %d", len(res1.SuggestReminders))
	}
	got := res1.SuggestReminders[0]
	if got.When != "1998-05-20 09:00" {
		t.Fatalf("expected When=1998-05-20 09:00, got %q", got.When)
	}
	// 非会议场景 Text 为空串，上层用标题补文案
	if got.Text != "" {
		t.Fatalf("expected empty Text when not a meeting, got %q", got.Text)
	}
}

func TestPartOfDayFallback(t *testing.T) {
	raw := "2025年11月12日下午开会"
	// 关键：补充“开会”，否则不会触发会议标签
	keywords := []string{"会议", "开会", "复盘", "纪要", "meeting"}
	res := ExtractByRules(raw, keywords, "09:00", false)

	if len(res.SuggestReminders) != 1 {
		t.Fatalf("expected 1 reminder, got %d", len(res.SuggestReminders))
	}
	got := res.SuggestReminders[0]
	// “下午” → 15:00（由 partOfDayHM 映射）
	if got.When != "2025-11-12 15:00" {
		t.Fatalf("expected When=2025-11-12 15:00 for '下午', got %q", got.When)
	}
	if got.Text != "会议" {
		t.Fatalf("expected Text='会议', got %q", got.Text)
	}
}
