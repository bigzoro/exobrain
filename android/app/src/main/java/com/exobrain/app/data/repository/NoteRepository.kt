package com.exobrain.app.data.repository

import android.content.Context
import com.exobrain.app.data.local.database.ExobrainDatabase
import com.exobrain.app.data.local.database.entity.NoteEntity
import com.exobrain.app.data.local.database.mapper.NoteMapper
import com.exobrain.app.data.model.*
import com.exobrain.app.data.network.ApiClient
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map

class NoteRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService,
    private val database: ExobrainDatabase? = null
) {
    suspend fun listNotes(query: String? = null): Result<List<Note>> {
        return try {
            val response = apiService.listNotes(query)
            if (response.isSuccessful && response.body()?.ok == true) {
                val notes = response.body()!!.data!!
                // 保存到本地数据库
                database?.noteDao()?.let { dao ->
                    val entities = notes.map { NoteMapper.toEntity(it) }
                    dao.insertNotes(entities)
                }
                Result.success(notes)
            } else {
                // 网络失败，尝试从本地加载
                database?.noteDao()?.let { dao ->
                    val localNotes = if (query != null) {
                        dao.searchNotes("%$query%")
                    } else {
                        dao.getAllNotes()
                    }
                    // 注意：这里返回Flow，需要特殊处理
                    return Result.failure(Exception(response.body()?.err ?: "获取笔记列表失败"))
                } ?: Result.failure(Exception(response.body()?.err ?: "获取笔记列表失败"))
            }
        } catch (e: Exception) {
            // 网络异常，返回错误
            Result.failure<List<Note>>(e)
        }
    }
    
    // 获取本地笔记（Flow）
    fun getLocalNotesFlow(query: String? = null): Flow<List<Note>>? {
        return database?.noteDao()?.let { dao ->
            val flow = if (query != null) {
                dao.searchNotes("%$query%")
            } else {
                dao.getAllNotes()
            }
            flow?.map { entities -> NoteMapper.toModelList(entities) }
        }
    }
    
    // 获取待同步笔记数量
    suspend fun getPendingNotesCount(): Int {
        return database?.noteDao()?.let { dao ->
            dao.getNotesBySyncStatus(NoteEntity.SyncStatus.PENDING).size
        } ?: 0
    }
    
    suspend fun listNotesPage(page: Int = 1, pageSize: Int = 20, query: String? = null): Result<PageResponse<Note>> {
        return try {
            val params = mutableMapOf<String, String>(
                "page" to page.toString(),
                "page_size" to pageSize.toString()
            )
            if (query != null) {
                params["q"] = query
            }
            val response = apiService.listNotesPage(params)
            if (response.isSuccessful && response.body()?.ok == true) {
                val pageResponse = response.body()!!.data!!
                // 保存到本地数据库
                database?.noteDao()?.let { dao ->
                    val entities = pageResponse.items.map { NoteMapper.toEntity(it) }
                    dao.insertNotes(entities)
                }
                Result.success(pageResponse)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取笔记列表失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun getNote(id: Long): Result<Note> {
        return try {
            val response = apiService.getNote(id)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取笔记失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun createNote(title: String, raw: String, tags: List<String>? = null, folderId: Long? = null): Result<Note> {
        return try {
            val response = apiService.createNote(
                CreateNoteRequest(
                    title = title,
                    raw = raw,
                    folderId = folderId
                )
            )
            if (response.isSuccessful && response.body()?.ok == true) {
                val note = response.body()!!.data!!
                // 保存到本地数据库
                database?.noteDao()?.insertNote(NoteMapper.toEntity(note))
                Result.success(note)
            } else {
                // 创建失败，保存为待同步状态
                val tempId = System.currentTimeMillis()
                val tempNote = Note(
                    id = tempId,
                    title = title,
                    raw = raw,
                    clean = null,
                    tags = tags,
                    folderId = folderId,
                    createdAt = java.util.Date().toString(),
                    updatedAt = null
                )
                database?.noteDao()?.insertNote(
                    NoteMapper.toEntity(tempNote, NoteEntity.SyncStatus.PENDING)
                )
                Result.failure(Exception(response.body()?.err ?: "创建笔记失败，已保存到本地"))
            }
        } catch (e: Exception) {
            // 网络异常，保存为待同步状态
            val tempId = System.currentTimeMillis()
            val tempNote = Note(
                id = tempId,
                title = title,
                raw = raw,
                clean = null,
                tags = tags,
                folderId = folderId,
                createdAt = java.util.Date().toString(),
                updatedAt = null
            )
            database?.noteDao()?.insertNote(
                NoteMapper.toEntity(tempNote, NoteEntity.SyncStatus.PENDING)
            )
            Result.failure(Exception("网络错误，已保存到本地，将在有网络时同步"))
        }
    }
    
    suspend fun updateNote(id: Long, title: String? = null, raw: String? = null, tags: List<String>? = null, folderId: Long? = null): Result<Note> {
        return try {
            val response = apiService.updateNote(
                id,
                UpdateNoteRequest(
                    title = title,
                    raw = raw,
                    folderId = folderId
                )
            )
            if (response.isSuccessful && response.body()?.ok == true) {
                val note = response.body()!!.data!!
                // 更新本地数据库
                database?.noteDao()?.updateNote(NoteMapper.toEntity(note))
                Result.success(note)
            } else {
                // 更新失败，标记为待同步
                database?.noteDao()?.updateSyncStatus(id, NoteEntity.SyncStatus.PENDING)
                Result.failure(Exception(response.body()?.err ?: "更新笔记失败"))
            }
        } catch (e: Exception) {
            // 网络异常，标记为待同步
            database?.noteDao()?.updateSyncStatus(id, NoteEntity.SyncStatus.PENDING)
            Result.failure(e)
        }
    }
    
    suspend fun deleteNote(id: Long): Result<Unit> {
        return try {
            val response = apiService.deleteNote(id)
            if (response.isSuccessful) {
                // 从本地数据库删除
                database?.noteDao()?.deleteNoteById(id)
                Result.success(Unit)
            } else {
                Result.failure(Exception(response.body()?.err ?: "删除笔记失败"))
            }
        } catch (e: Exception) {
            // 网络异常，仍然从本地删除（或标记为待删除）
            database?.noteDao()?.deleteNoteById(id)
            Result.failure(e)
        }
    }
    
    // 同步待同步的笔记
    suspend fun syncPendingNotes(): Result<Int> {
        return try {
            val dao = database?.noteDao() ?: return Result.success(0)
            val pendingNotes = dao.getNotesBySyncStatus(NoteEntity.SyncStatus.PENDING)
            var syncedCount = 0
            
            for (entity in pendingNotes) {
                try {
                    // 尝试创建或更新笔记
                    val note = NoteMapper.toModel(entity)
                    if (entity.id > 1000000000000) { // 临时ID（时间戳）
                        // 创建新笔记
                        val response = apiService.createNote(
                            CreateNoteRequest(
                                title = note.title,
                                raw = note.raw,
                                folderId = note.folderId
                            )
                        )
                        if (response.isSuccessful && response.body()?.ok == true) {
                            val newNote = response.body()!!.data!!
                            // 删除旧记录，插入新记录
                            dao.deleteNoteById(entity.id)
                            dao.insertNote(NoteMapper.toEntity(newNote))
                            syncedCount++
                        }
                    } else {
                        // 更新现有笔记
                        val response = apiService.updateNote(
                            entity.id,
                            UpdateNoteRequest(
                                title = note.title,
                                raw = note.raw,
                                folderId = note.folderId
                            )
                        )
                        if (response.isSuccessful && response.body()?.ok == true) {
                            dao.updateSyncStatus(entity.id, NoteEntity.SyncStatus.SYNCED)
                            syncedCount++
                        }
                    }
                } catch (e: Exception) {
                    // 单个笔记同步失败，继续下一个
                    continue
                }
            }
            
            Result.success(syncedCount)
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}

