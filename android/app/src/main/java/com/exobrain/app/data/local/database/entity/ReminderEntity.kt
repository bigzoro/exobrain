package com.exobrain.app.data.local.database.entity

import androidx.room.Entity
import androidx.room.PrimaryKey

@Entity(tableName = "reminders")
data class ReminderEntity(
    @PrimaryKey
    val id: Long,
    val text: String,
    val when_: String? = null,
    val whenAt: String? = null,
    val status: String, // pending, done, cancelled
    val repeat: String? = null,
    val createdAt: String,
    val updatedAt: String? = null,
    val syncStatus: NoteEntity.SyncStatus = NoteEntity.SyncStatus.SYNCED,
    val lastModified: Long = System.currentTimeMillis()
)

