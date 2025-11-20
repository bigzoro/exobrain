package api

import (
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/util"
)

// localizeReminderTimes 将单条 Reminder 的时间字段转为本地时区。
// 注意：你的模型里没有 DoneAt，这里只处理存在的时间字段。
func localizeReminderTimes(r *models.Reminder) {
	if r == nil {
		return
	}
	r.WhenAt = util.ToLocal(r.WhenAt)
	if r.SentAt != nil {
		v := util.ToLocal(*r.SentAt)
		r.SentAt = &v
	}
	// 如果前端会展示创建/更新时间，同步转本地
	r.CreatedAt = util.ToLocal(r.CreatedAt)
	r.UpdatedAt = util.ToLocal(r.UpdatedAt)
}

// localizeReminderList 批量转本地
func localizeReminderList(items []models.Reminder) {
	for i := range items {
		localizeReminderTimes(&items[i])
	}
}
