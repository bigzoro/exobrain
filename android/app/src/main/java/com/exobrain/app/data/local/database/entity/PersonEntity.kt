package com.exobrain.app.data.local.database.entity

import androidx.room.Entity
import androidx.room.PrimaryKey

@Entity(tableName = "people")
data class PersonEntity(
    @PrimaryKey
    val id: Long,
    val name: String,
    val birthday: String? = null,
    val notes: String? = null,
    val createdAt: String? = null,
    val syncStatus: NoteEntity.SyncStatus = NoteEntity.SyncStatus.SYNCED,
    val lastModified: Long = System.currentTimeMillis()
)

