package com.exobrain.app.data.repository

import com.exobrain.app.data.model.PersonalizedRecommendation
import com.exobrain.app.data.model.UserHabit
import com.exobrain.app.data.network.ApiClient

class HabitsRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService
) {
    suspend fun getUserHabits(days: Int = 30): Result<List<UserHabit>> {
        return try {
            val response = apiService.getUserHabits(days)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取使用习惯失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun getPersonalizedRecommendations(days: Int = 30): Result<List<PersonalizedRecommendation>> {
        return try {
            val response = apiService.getPersonalizedRecommendations(days)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取个性化推荐失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
}

