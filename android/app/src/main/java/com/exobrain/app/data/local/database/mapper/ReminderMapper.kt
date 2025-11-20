package com.exobrain.app.data.local.database.mapper

import com.exobrain.app.data.local.database.entity.NoteEntity
import com.exobrain.app.data.local.database.entity.ReminderEntity
import com.exobrain.app.data.model.Reminder

object ReminderMapper {
    fun toEntity(
        reminder: Reminder,
        syncStatus: NoteEntity.SyncStatus = NoteEntity.SyncStatus.SYNCED
    ): ReminderEntity {
        return ReminderEntity(
            id = reminder.id,
            text = reminder.text,
            when_ = reminder.whenAt, // Map whenAt to when_ in entity
            whenAt = reminder.whenAt,
            status = reminder.status,
            repeat = reminder.repeatRule, // Map repeatRule to repeat in entity
            createdAt = reminder.createdAt,
            updatedAt = reminder.updatedAt,
            syncStatus = syncStatus,
            lastModified = System.currentTimeMillis()
        )
    }
    
    fun toModel(entity: ReminderEntity): Reminder {
        return Reminder(
            id = entity.id,
            text = entity.text,
            whenAt = entity.whenAt ?: entity.when_, // Use whenAt or fallback to when_
            status = entity.status,
            repeatRule = entity.repeat, // Map repeat from entity to repeatRule in model
            createdAt = entity.createdAt,
            updatedAt = entity.updatedAt
        )
    }
    
    fun toModelList(entities: List<ReminderEntity>): List<Reminder> {
        return entities.map { toModel(it) }
    }
}

