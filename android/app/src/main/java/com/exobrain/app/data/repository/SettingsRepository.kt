package com.exobrain.app.data.repository

import com.exobrain.app.data.model.ApiResponse
import com.exobrain.app.data.network.ApiClient

class SettingsRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService
) {
    suspend fun getSettings(): Result<Map<String, String>> {
        return try {
            val response = apiService.getSettings()
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取设置失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun updateSettings(settings: Map<String, String>): Result<Map<String, String>> {
        return try {
            val response = apiService.updateSettings(settings)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "更新设置失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun rotateIcsToken(): Result<Map<String, String>> {
        return try {
            val response = apiService.rotateIcsToken()
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "轮换ICS Token失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}

