package com.exobrain.app.data.local.database.entity

import androidx.room.Entity
import androidx.room.PrimaryKey
import androidx.room.TypeConverters
import com.exobrain.app.data.local.database.converter.StringListConverter

@Entity(tableName = "notes")
@TypeConverters(StringListConverter::class)
data class NoteEntity(
    @PrimaryKey
    val id: Long,
    val title: String,
    val raw: String,
    val content: String? = null,
    val tags: List<String>? = null,
    val folderId: Long? = null,
    val createdAt: String,
    val updatedAt: String? = null,
    val syncStatus: SyncStatus = SyncStatus.SYNCED,
    val lastModified: Long = System.currentTimeMillis()
) {
    enum class SyncStatus {
        PENDING,    // 待同步
        SYNCING,    // 同步中
        SYNCED,     // 已同步
        FAILED      // 同步失败
    }
}

