package models

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// KnowledgeItem 统一的“知识条目”，由笔记/聊天等原始内容归纳而来，用于复习与检索。
type KnowledgeItem struct {
	ID uint `json:"id" gorm:"primaryKey"`
	// note/chat/webclip/ocr/other
	Kind string `json:"kind" gorm:"size:16;index"`
	// 关联原始表主键（可空）
	RefID *uint  `json:"ref_id" gorm:"index"`
	Title string `json:"title" gorm:"size:200;index"`
	Text  string `json:"text" gorm:"type:longtext"` // 归一化后的正文或要点
	// 机器抽取到的关键词、实体等
	Keywords datatypes.JSON `json:"keywords,omitempty"`
	Entities datatypes.JSON `json:"entities,omitempty"` // 人名/日期/地点等，数组或对象均可
	// 可选的嵌入向量（OpenAI 兼容 /v1/embeddings 输出），用 JSON 存，长度依模型而定
	Embedding datatypes.JSON `json:"embedding,omitempty"`
	// 主题标签
	Topics    datatypes.JSON `json:"topics,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// KnowledgeSummary 面向“复习”的时间段摘要（如：日/周/月总结）
type KnowledgeSummary struct {
	ID uint `json:"id" gorm:"primaryKey"`
	// day/week/month
	Period string `json:"period" gorm:"size:8;index"`
	// 区间 [Start, End)
	Start   time.Time      `json:"start" gorm:"index"`
	End     time.Time      `json:"end" gorm:"index"`
	Title   string         `json:"title" gorm:"size:200"`
	Summary string         `json:"summary" gorm:"type:longtext"`
	Bullets datatypes.JSON `json:"bullets,omitempty"` // []string
	// 参与生成此摘要的条目 ID
	RefIDs    datatypes.JSON `json:"ref_ids,omitempty"` // []uint
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

func AutoMigrateKnowledge(db *gorm.DB) error {
	return db.AutoMigrate(&KnowledgeItem{}, &KnowledgeSummary{})
}
