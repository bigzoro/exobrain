package com.exobrain.app.data.repository

import com.exobrain.app.data.model.CreateEdgeRequest
import com.exobrain.app.data.model.GraphResponse
import com.exobrain.app.data.model.Person
import com.exobrain.app.data.network.ApiClient

class GraphRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService
) {
    suspend fun getGraphEgo(type: String, id: Long, depth: Int = 2, limit: Int = 800): Result<GraphResponse> {
        return try {
            val response = apiService.getGraphEgo(type, id, depth, limit)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取知识图谱失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun findPersonByName(name: String): Result<Person> {
        return try {
            val response = apiService.findPersonByName(name)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "查找人物失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun createEdge(
        fromType: String,
        fromId: Long,
        toType: String,
        toId: Long,
        label: String,
        weight: Double? = null
    ): Result<Unit> {
        return try {
            val request = CreateEdgeRequest(
                fromType = fromType,
                fromId = fromId,
                toType = toType,
                toId = toId,
                label = label,
                weight = weight ?: 1.0
            )
            val response = apiService.createEdge(request)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(Unit)
            } else {
                Result.failure(Exception(response.body()?.err ?: "创建边失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}

