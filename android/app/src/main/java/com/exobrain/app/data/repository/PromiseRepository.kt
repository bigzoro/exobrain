package com.exobrain.app.data.repository

import com.exobrain.app.data.model.*
import com.exobrain.app.data.network.ApiClient

class PromiseRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService
) {
    suspend fun createPromise(text: String, personId: Long? = null, dueAt: String? = null): Result<Promise> {
        return try {
            if (personId == null) {
                return Result.failure(Exception("personId is required"))
            }
            val request = CreatePromiseRequest(
                personId = personId,
                text = text,
                dueAt = dueAt
            )
            val response = apiService.createPromise(request)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "创建承诺失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun updatePromise(id: Long, status: String? = null, text: String? = null, dueAt: String? = null): Result<Promise> {
        return try {
            val request = UpdatePromiseRequest(
                text = text,
                dueAt = dueAt,
                status = status
            )
            val response = apiService.updatePromise(id, request)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "更新承诺失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun markDone(id: Long): Result<Promise> {
        return updatePromise(id, status = "done")
    }
    
    suspend fun listPromises(params: Map<String, String> = emptyMap()): Result<List<Promise>> {
        return try {
            val response = apiService.listPromises(params)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取承诺列表失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun getPromisesOverview(): Result<PromisesOverviewResponse> {
        return try {
            val response = apiService.getPromisesOverview()
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取承诺概览失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}
