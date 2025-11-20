package com.exobrain.app.data.local.database.mapper

import com.exobrain.app.data.local.database.entity.NoteEntity
import com.exobrain.app.data.model.Note

object NoteMapper {
    fun toEntity(note: Note, syncStatus: NoteEntity.SyncStatus = NoteEntity.SyncStatus.SYNCED): NoteEntity {
        return NoteEntity(
            id = note.id,
            title = note.title,
            raw = note.raw,
            content = note.clean, // Map clean to content in entity
            tags = note.tags,
            folderId = note.folderId,
            createdAt = note.createdAt,
            updatedAt = note.updatedAt,
            syncStatus = syncStatus,
            lastModified = System.currentTimeMillis()
        )
    }
    
    fun toModel(entity: NoteEntity): Note {
        return Note(
            id = entity.id,
            title = entity.title,
            raw = entity.raw,
            clean = entity.content, // Map content from entity to clean in model
            tags = entity.tags,
            folderId = entity.folderId,
            createdAt = entity.createdAt,
            updatedAt = entity.updatedAt
        )
    }
    
    fun toModelList(entities: List<NoteEntity>): List<Note> {
        return entities.map { toModel(it) }
    }
}

