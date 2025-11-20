package com.exobrain.app.data.repository

import com.exobrain.app.data.model.TimelineItem
import com.exobrain.app.data.network.ApiClient

class TimelineRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService
) {
    suspend fun getTimeline(
        start: String? = null,
        end: String? = null,
        query: String? = null,
        types: String? = null // "note", "reminder", or null for both
    ): Result<List<TimelineItem>> {
        return try {
            val params = mutableMapOf<String, String>()
            start?.let { params["start"] = it }
            end?.let { params["end"] = it }
            query?.let { params["q"] = it }
            types?.let { params["types"] = it }
            
            val response = apiService.getTimeline(params)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取时间线失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}

