package com.exobrain.app.data.repository

import com.exobrain.app.data.model.*
import com.exobrain.app.data.network.ApiClient

class NoteLinkRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService
) {
    suspend fun createNoteLink(noteId: Long, toNoteId: Long, label: String? = null): Result<NoteLink> {
        return try {
            val response = apiService.createNoteLink(noteId, CreateNoteLinkRequest(toNoteId, label))
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "创建链接失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun getNoteLinks(noteId: Long): Result<List<NoteLink>> {
        return try {
            val response = apiService.getNoteLinks(noteId)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取链接失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun getNoteBacklinks(noteId: Long): Result<List<NoteLink>> {
        return try {
            val response = apiService.getNoteBacklinks(noteId)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取反向链接失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun deleteNoteLink(noteId: Long, linkId: Long): Result<Unit> {
        return try {
            val response = apiService.deleteNoteLink(noteId, linkId)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(Unit)
            } else {
                Result.failure(Exception(response.body()?.err ?: "删除链接失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun parseNoteLinks(noteId: Long): Result<ParseNoteLinksResponse> {
        return try {
            val response = apiService.parseNoteLinks(noteId)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "解析链接失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}

