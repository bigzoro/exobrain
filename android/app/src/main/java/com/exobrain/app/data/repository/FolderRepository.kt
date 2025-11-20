package com.exobrain.app.data.repository

import com.exobrain.app.data.model.*
import com.exobrain.app.data.network.ApiClient

class FolderRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService
) {
    suspend fun listFolders(): Result<FolderTreeResponse> {
        return try {
            val response = apiService.listFolders()
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取文件夹列表失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun getFolder(id: Long): Result<FolderDetailResponse> {
        return try {
            val response = apiService.getFolder(id)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取文件夹详情失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun createFolder(name: String, parentId: Long? = null, color: String? = null, icon: String? = null, order: Int = 0): Result<Folder> {
        return try {
            val response = apiService.createFolder(CreateFolderRequest(name, parentId, color, icon, order))
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "创建文件夹失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun updateFolder(id: Long, name: String? = null, parentId: Long? = null, color: String? = null, icon: String? = null, order: Int? = null): Result<Folder> {
        return try {
            val response = apiService.updateFolder(id, UpdateFolderRequest(name, parentId, color, icon, order))
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "更新文件夹失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun deleteFolder(id: Long): Result<Unit> {
        return try {
            val response = apiService.deleteFolder(id)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(Unit)
            } else {
                Result.failure(Exception(response.body()?.err ?: "删除文件夹失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun listFolderNotes(id: Long): Result<List<Note>> {
        return try {
            val response = apiService.listFolderNotes(id)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取文件夹笔记失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}

