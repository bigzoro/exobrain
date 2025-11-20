package com.exobrain.app.data.repository

import com.exobrain.app.data.model.*
import com.exobrain.app.data.network.ApiClient

class VoiceCommandRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService
) {
    suspend fun executeVoiceCommand(text: String): Result<VoiceCommandResponse> {
        return try {
            val response = apiService.executeVoiceCommand(VoiceCommandRequest(text))
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "执行语音指令失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun listVoiceCommands(limit: Int = 20): Result<List<VoiceCommandHistory>> {
        return try {
            val response = apiService.listVoiceCommands(limit)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取指令历史失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}

