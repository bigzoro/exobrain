package db

import "gorm.io/gorm"

// SetDBForTest allows tests to inject an in-memory DB connection.
func SetDBForTest(d *gorm.DB) {
	conn = d
	// 测试时默认使用 SQLite（因为测试使用 sqlite.Open）
	SetDBType(true)
}
