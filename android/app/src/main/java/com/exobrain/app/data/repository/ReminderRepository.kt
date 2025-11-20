package com.exobrain.app.data.repository

import com.exobrain.app.data.local.database.ExobrainDatabase
import com.exobrain.app.data.local.database.entity.NoteEntity
import com.exobrain.app.data.local.database.entity.ReminderEntity
import com.exobrain.app.data.local.database.mapper.ReminderMapper
import com.exobrain.app.data.model.*
import com.exobrain.app.data.network.ApiClient
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map

class ReminderRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService,
    private val database: ExobrainDatabase? = null
) {
    suspend fun listReminders(): Result<List<Reminder>> {
        return try {
            val response = apiService.listReminders()
            if (response.isSuccessful && response.body()?.ok == true) {
                val reminders = response.body()!!.data!!
                // 保存到本地数据库
                database?.reminderDao()?.let { dao ->
                    val entities = reminders.map { ReminderMapper.toEntity(it) }
                    dao.insertReminders(entities)
                }
                Result.success(reminders)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取提醒列表失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun listRemindersPage(page: Int = 1, pageSize: Int = 20): Result<PageResponse<Reminder>> {
        return try {
            val params = mapOf(
                "page" to page.toString(),
                "page_size" to pageSize.toString()
            )
            val response = apiService.listRemindersPage(params)
            if (response.isSuccessful && response.body()?.ok == true) {
                val pageResponse = response.body()!!.data!!
                // 保存到本地数据库
                database?.reminderDao()?.let { dao ->
                    val entities = pageResponse.items.map { ReminderMapper.toEntity(it) }
                    dao.insertReminders(entities)
                }
                Result.success(pageResponse)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取提醒列表失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    // 获取待同步提醒数量
    suspend fun getPendingRemindersCount(): Int {
        return database?.reminderDao()?.let { dao ->
            dao.getRemindersBySyncStatus(NoteEntity.SyncStatus.PENDING).size
        } ?: 0
    }
    
    suspend fun createReminder(text: String, when_: String? = null, whenAt: String? = null, repeat: String? = null): Result<Reminder> {
        return try {
            val response = apiService.createReminder(
                CreateReminderRequest(
                    text = text,
                    `when` = when_,
                    whenAt = whenAt,
                    repeatRule = repeat
                )
            )
            if (response.isSuccessful && response.body()?.ok == true) {
                val reminder = response.body()!!.data!!
                // 保存到本地数据库
                database?.reminderDao()?.insertReminder(
                    ReminderMapper.toEntity(reminder)
                )
                Result.success(reminder)
            } else {
                // 创建失败，保存为待同步状态
                val tempId = System.currentTimeMillis()
                val tempReminder = Reminder(
                    id = tempId,
                    text = text,
                    whenAt = whenAt ?: when_,
                    status = "pending",
                    repeatRule = repeat,
                    createdAt = java.util.Date().toString(),
                    updatedAt = null
                )
                database?.reminderDao()?.insertReminder(
                    ReminderMapper.toEntity(tempReminder, NoteEntity.SyncStatus.PENDING)
                )
                Result.failure(Exception(response.body()?.err ?: "创建提醒失败，已保存到本地"))
            }
        } catch (e: Exception) {
            // 网络异常，保存为待同步状态
            val tempId = System.currentTimeMillis()
            val tempReminder = Reminder(
                id = tempId,
                text = text,
                whenAt = whenAt ?: when_,
                status = "pending",
                repeatRule = repeat,
                createdAt = java.util.Date().toString(),
                updatedAt = null
            )
            database?.reminderDao()?.insertReminder(
                ReminderMapper.toEntity(tempReminder, NoteEntity.SyncStatus.PENDING)
            )
            Result.failure(Exception("网络错误，已保存到本地，将在有网络时同步"))
        }
    }
    
    suspend fun updateReminder(id: Long, text: String? = null, when_: String? = null, whenAt: String? = null, status: String? = null, repeat: String? = null): Result<Reminder> {
        return try {
            val response = apiService.updateReminder(
                id,
                UpdateReminderRequest(
                    text = text,
                    `when` = when_,
                    whenAt = whenAt,
                    status = status,
                    repeatRule = repeat
                )
            )
            if (response.isSuccessful && response.body()?.ok == true) {
                val reminder = response.body()!!.data!!
                // 更新本地数据库
                database?.reminderDao()?.updateReminder(ReminderMapper.toEntity(reminder))
                Result.success(reminder)
            } else {
                // 更新失败，标记为待同步
                database?.reminderDao()?.updateSyncStatus(id, NoteEntity.SyncStatus.PENDING)
                Result.failure(Exception(response.body()?.err ?: "更新提醒失败"))
            }
        } catch (e: Exception) {
            // 网络异常，标记为待同步
            database?.reminderDao()?.updateSyncStatus(id, NoteEntity.SyncStatus.PENDING)
            Result.failure(e)
        }
    }
    
    suspend fun deleteReminder(id: Long): Result<Unit> {
        return try {
            val response = apiService.deleteReminder(id)
            if (response.isSuccessful) {
                // 从本地数据库删除
                database?.reminderDao()?.deleteReminderById(id)
                Result.success(Unit)
            } else {
                Result.failure(Exception(response.body()?.err ?: "删除提醒失败"))
            }
        } catch (e: Exception) {
            // 网络异常，仍然从本地删除
            database?.reminderDao()?.deleteReminderById(id)
            Result.failure(e)
        }
    }
    
    suspend fun pullDueReminders(limit: Int = 20): Result<List<Reminder>> {
        return try {
            val response = apiService.pullDueReminders(
                PullRemindersRequest(
                    limit = limit,
                    cooldown = 60,
                    claim = true
                )
            )
            if (response.isSuccessful && response.body()?.ok == true) {
                val reminders = response.body()!!.data!!
                // 保存到本地数据库
                database?.reminderDao()?.let { dao ->
                    val entities = reminders.map { ReminderMapper.toEntity(it) }
                    dao.insertReminders(entities)
                }
                Result.success(reminders)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取到期提醒失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun parseNaturalTime(text: String): Result<ParseTimeResponse> {
        return try {
            val response = apiService.parseNaturalTime(ParseTimeRequest(text))
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "解析时间失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    // 同步待同步的提醒
    suspend fun syncPendingReminders(): Result<Int> {
        return try {
            val dao = database?.reminderDao() ?: return Result.success(0)
            val pendingReminders = dao.getRemindersBySyncStatus(NoteEntity.SyncStatus.PENDING)
            var syncedCount = 0
            
            for (entity in pendingReminders) {
                try {
                    val reminder = ReminderMapper.toModel(entity)
                    if (entity.id > 1000000000000) { // 临时ID
                        val response = apiService.createReminder(
                            CreateReminderRequest(
                                text = reminder.text,
                                `when` = null,
                                whenAt = reminder.whenAt,
                                repeatRule = reminder.repeatRule
                            )
                        )
                        if (response.isSuccessful && response.body()?.ok == true) {
                            val newReminder = response.body()!!.data!!
                            dao.deleteReminderById(entity.id)
                            dao.insertReminder(ReminderMapper.toEntity(newReminder))
                            syncedCount++
                        }
                    } else {
                        val response = apiService.updateReminder(
                            entity.id,
                            UpdateReminderRequest(
                                text = reminder.text,
                                `when` = null,
                                whenAt = reminder.whenAt,
                                status = reminder.status,
                                repeatRule = reminder.repeatRule
                            )
                        )
                        if (response.isSuccessful && response.body()?.ok == true) {
                            dao.updateSyncStatus(entity.id, NoteEntity.SyncStatus.SYNCED)
                            syncedCount++
                        }
                    }
                } catch (e: Exception) {
                    continue
                }
            }
            
            Result.success(syncedCount)
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    // 获取本地提醒数据流（用于实时更新UI）
    fun getLocalRemindersFlow(): Flow<List<Reminder>>? {
        return database?.reminderDao()?.getAllReminders()?.map { entities ->
            entities.map { ReminderMapper.toModel(it) }
        }
    }
}

