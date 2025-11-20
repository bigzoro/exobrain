package com.exobrain.app.data.repository

import com.exobrain.app.data.model.SearchResponse
import com.exobrain.app.data.network.ApiClient

class SearchRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService
) {
    suspend fun search(
        query: String,
        type: String? = null, // notes, reminders, people
        limit: Int? = null
    ): Result<SearchResponse> {
        return try {
            val params = mutableMapOf<String, String>("q" to query)
            if (type != null) params["type"] = type
            if (limit != null) params["limit"] = limit.toString()
            
            val response = apiService.search(params)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "搜索失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun searchSemantic(query: String): Result<SearchResponse> {
        return try {
            val response = apiService.searchSemantic(query)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "语义搜索失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun searchAdvanced(
        query: String? = null,
        type: String? = null,
        startDate: String? = null,
        endDate: String? = null,
        tags: List<String>? = null,
        limit: Int? = null
    ): Result<SearchResponse> {
        return try {
            val params = mutableMapOf<String, String>()
            if (query != null) params["q"] = query
            if (type != null) params["type"] = type
            if (startDate != null) params["start_date"] = startDate
            if (endDate != null) params["end_date"] = endDate
            if (tags != null && tags.isNotEmpty()) params["tags"] = tags.joinToString(",")
            if (limit != null) params["limit"] = limit.toString()
            
            val response = apiService.searchAdvanced(params)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "高级搜索失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}

