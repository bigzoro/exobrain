package com.exobrain.app.data.repository

import com.exobrain.app.data.model.KnowledgeDailyResponse
import com.exobrain.app.data.model.KnowledgeItemResponse
import com.exobrain.app.data.model.KnowledgeSummaryResponse
import com.exobrain.app.data.network.ApiClient

class KnowledgeRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService
) {
    suspend fun getDailyKnowledge(date: String? = null): Result<KnowledgeDailyResponse> {
        return try {
            val response = apiService.getKnowledgeDaily(date)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取每日知识失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun getKnowledgeSummaries(): Result<List<KnowledgeSummaryResponse>> {
        return try {
            val response = apiService.getKnowledgeSummaries()
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取知识摘要失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun searchKnowledge(query: String): Result<List<KnowledgeItemResponse>> {
        return try {
            val response = apiService.searchKnowledge(query)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "搜索知识失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}

