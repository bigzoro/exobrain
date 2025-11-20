package com.exobrain.app.data.repository

import com.exobrain.app.data.model.*
import com.exobrain.app.data.network.ApiClient

class PatternRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService
) {
    suspend fun listPatterns(): Result<List<Pattern>> {
        return try {
            val response = apiService.listPatterns()
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取模式失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun getPatternPredictions(days: Int = 7): Result<List<PatternStats>> {
        return try {
            val response = apiService.getPatternPredictions(days)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取预测失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun generatePredictions(daysAhead: Int = 7): Result<GeneratePredictionsResponse> {
        return try {
            val response = apiService.generatePatternPredictions(
                GeneratePredictionsRequest(daysAhead)
            )
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "生成预测失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun recordPatternOccurred(id: Long, occurred: Boolean): Result<Unit> {
        return try {
            val response = apiService.recordPatternOccurred(id, RecordOccurredRequest(occurred))
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(Unit)
            } else {
                Result.failure(Exception(response.body()?.err ?: "记录失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun getPatternAccuracy(id: Long): Result<PatternAccuracy> {
        return try {
            val response = apiService.getPatternAccuracy(id)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取准确度失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun createPattern(
        type: String,
        name: String,
        description: String?,
        keywords: List<String>?,
        metadata: Map<String, Any>?
    ): Result<Pattern> {
        return try {
            val request = CreatePatternRequest(
                type = type,
                name = name,
                description = description,
                keywords = keywords,
                metadata = metadata
            )
            val response = apiService.createPattern(request)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "创建模式失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun updatePattern(
        id: Long,
        isActive: Boolean?,
        description: String?,
        metadata: Map<String, Any>?
    ): Result<Pattern> {
        return try {
            val request = UpdatePatternRequest(
                isActive = isActive,
                description = description,
                metadata = metadata
            )
            val response = apiService.updatePattern(id, request)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "更新模式失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun deletePattern(id: Long): Result<Unit> {
        return try {
            val response = apiService.deletePattern(id)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(Unit)
            } else {
                Result.failure(Exception(response.body()?.err ?: "删除模式失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}

