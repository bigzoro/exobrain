package db

var (
	// isSQLiteDB 标记当前数据库类型（在 Init 时设置）
	isSQLiteDB bool
)

// SetDBType 设置数据库类型（在 Init 时调用）
func SetDBType(isSQLite bool) {
	isSQLiteDB = isSQLite
}

// IsSQLite 检查当前数据库是否为 SQLite
func IsSQLite() bool {
	return isSQLiteDB
}

// OrderByDueAt 返回按 due_at 排序的 SQL 语句（兼容 SQLite 和 MySQL）
func OrderByDueAt() string {
	if IsSQLite() {
		// SQLite 使用 datetime('now') 替代 NOW()
		return "COALESCE(due_at, datetime('now')) ASC, id DESC"
	}
	// MySQL 使用 NOW()
	return "COALESCE(due_at, NOW()) ASC, id DESC"
}

