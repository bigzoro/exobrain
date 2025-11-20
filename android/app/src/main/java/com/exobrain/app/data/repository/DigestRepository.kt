package com.exobrain.app.data.repository

import com.exobrain.app.data.model.*
import com.exobrain.app.data.network.ApiClient

class DigestRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService
) {
    suspend fun sendDigest(range: String = "weekly"): Result<DigestResponse> {
        return try {
            val response = apiService.sendDigest(range)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "发送摘要失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}

