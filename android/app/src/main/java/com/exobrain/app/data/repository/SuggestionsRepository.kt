package com.exobrain.app.data.repository

import com.exobrain.app.data.model.ActiveSuggestion
import com.exobrain.app.data.model.ContextualSuggestion
import com.exobrain.app.data.model.SuggestionContext
import com.exobrain.app.data.model.SuggestionPreferences
import com.exobrain.app.data.network.ApiClient
import com.exobrain.app.data.network.SSEEvent
import com.google.gson.Gson
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.catch
import kotlinx.coroutines.flow.flow

class SuggestionsRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService
) {
    private val gson = Gson()
    suspend fun getActiveSuggestions(time: String? = null, location: String? = null): Result<List<ActiveSuggestion>> {
        return try {
            val response = apiService.getActiveSuggestions(time, location)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取智能建议失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun generateActiveSuggestions(context: Map<String, Any>): Result<List<ActiveSuggestion>> {
        return try {
            val response = apiService.generateActiveSuggestions(context)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "生成智能建议失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    /**
     * 连接建议推送流（SSE）
     */
    fun suggestionsStream(): Flow<ActiveSuggestion> = flow {
        val baseUrl = ApiClient.getBaseUrl()
        val url = "$baseUrl/api/suggestions/stream"
        
        ApiClient.sseClient.connect(url).collect { event ->
            when (event) {
                is SSEEvent.Data -> {
                    try {
                        // 解析建议数据
                        val suggestion = gson.fromJson(event.data, ActiveSuggestion::class.java)
                        emit(suggestion)
                    } catch (e: Exception) {
                        // 解析失败，忽略
                        android.util.Log.e("SuggestionsRepository", "Failed to parse suggestion", e)
                    }
                }
                is SSEEvent.Error -> {
                    throw event.error
                }
                is SSEEvent.Complete -> {
                    // 流结束
                }
            }
        }
    }.catch { e ->
        android.util.Log.e("SuggestionsRepository", "SSE stream error", e)
        throw e
    }
    
    suspend fun getContextualSuggestions(
        limit: Int = 10,
        includeAnomalies: Boolean = true,
        includePredictions: Boolean = true
    ): Result<List<ContextualSuggestion>> {
        return try {
            val response = apiService.getContextualSuggestions(limit, includeAnomalies, includePredictions)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取上下文建议失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun getSuggestionContext(): Result<SuggestionContext> {
        return try {
            val response = apiService.getSuggestionContext()
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取建议上下文失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun getSuggestionPreferences(): Result<SuggestionPreferences> {
        return try {
            val response = apiService.getSuggestionPreferences()
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取建议偏好设置失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun updateSuggestionPreferences(preferences: SuggestionPreferences): Result<SuggestionPreferences> {
        return try {
            val response = apiService.updateSuggestionPreferences(preferences)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "更新建议偏好设置失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}

