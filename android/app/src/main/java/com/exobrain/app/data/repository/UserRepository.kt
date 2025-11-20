package com.exobrain.app.data.repository

import com.exobrain.app.data.model.ApiResponse
import com.exobrain.app.data.model.UpdateUserProfileRequest
import com.exobrain.app.data.model.User
import com.exobrain.app.data.network.ApiClient
import retrofit2.Response

class UserRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService
) {
    suspend fun getUserProfile(): Result<User> {
        return try {
            val response = apiService.getMe()
            if (response.isSuccessful && response.body()?.ok == true) {
                val user = response.body()!!.data!!
                Result.success(user)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取用户资料失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun updateUserProfile(username: String?, email: String?): Result<User> {
        return try {
            val request = UpdateUserProfileRequest(username = username, email = email)
            val response = apiService.updateProfile(request)
            if (response.isSuccessful && response.body()?.ok == true) {
                val user = response.body()!!.data!!
                Result.success(user)
            } else {
                Result.failure(Exception(response.body()?.err ?: "更新用户资料失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}

