package com.exobrain.app.data.local.database.mapper

import com.exobrain.app.data.local.database.entity.NoteEntity
import com.exobrain.app.data.local.database.entity.PersonEntity
import com.exobrain.app.data.model.Person
import com.exobrain.app.data.model.BirthdayInfo
import com.google.gson.Gson

object PersonMapper {
    private val gson = Gson()
    
    fun toEntity(
        person: Person,
        syncStatus: NoteEntity.SyncStatus = NoteEntity.SyncStatus.SYNCED
    ): PersonEntity {
        // 将 BirthdayInfo 转换为 JSON 字符串存储
        val birthdayJson = person.birthday?.let { gson.toJson(it) }
        
        return PersonEntity(
            id = person.id,
            name = person.name,
            birthday = birthdayJson,
            notes = person.notes,
            createdAt = person.createdAt,
            syncStatus = syncStatus,
            lastModified = System.currentTimeMillis()
        )
    }
    
    fun toModel(entity: PersonEntity): Person {
        // 将 JSON 字符串转换回 BirthdayInfo
        val birthdayInfo = entity.birthday?.let { json ->
            try {
                gson.fromJson(json, BirthdayInfo::class.java)
            } catch (e: Exception) {
                null
            }
        }
        
        return Person(
            id = entity.id,
            name = entity.name,
            birthday = birthdayInfo,
            notes = entity.notes,
            createdAt = entity.createdAt
        )
    }
    
    fun toModelList(entities: List<PersonEntity>): List<Person> {
        return entities.map { toModel(it) }
    }
}

