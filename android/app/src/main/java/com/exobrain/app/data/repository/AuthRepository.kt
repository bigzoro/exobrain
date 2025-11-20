package com.exobrain.app.data.repository

import com.exobrain.app.data.local.AuthTokenManager
import com.exobrain.app.data.model.*
import com.exobrain.app.data.network.ApiClient
import com.google.gson.Gson

class AuthRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService,
    private val authTokenManager: AuthTokenManager
) {
    private val gson = Gson()
    
    suspend fun register(username: String, email: String, password: String): Result<AuthResponse> {
        return try {
            val response = apiService.register(RegisterRequest(username, email, password))
            if (response.isSuccessful && response.body()?.ok == true) {
                val authResponse = response.body()!!.data!!
                // 保存Token和用户信息
                authTokenManager.saveToken(authResponse.token)
                authTokenManager.saveUser(gson.toJson(authResponse.user))
                Result.success(authResponse)
            } else {
                val error = response.body()?.err ?: "注册失败"
                Result.failure(Exception(error))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun login(username: String, password: String): Result<AuthResponse> {
        return try {
            val response = apiService.login(LoginRequest(username, password))
            if (response.isSuccessful && response.body()?.ok == true) {
                val authResponse = response.body()!!.data!!
                // 保存Token和用户信息
                authTokenManager.saveToken(authResponse.token)
                authTokenManager.saveUser(gson.toJson(authResponse.user))
                Result.success(authResponse)
            } else {
                val error = response.body()?.err ?: "登录失败"
                Result.failure(Exception(error))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun getMe(): Result<User> {
        return try {
            val response = apiService.getMe()
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取用户信息失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun logout(): Result<Unit> {
        return try {
            val response = apiService.logout()
            authTokenManager.clearToken()
            if (response.isSuccessful) {
                Result.success(Unit)
            } else {
                Result.failure(Exception(response.body()?.err ?: "登出失败"))
            }
        } catch (e: Exception) {
            // 即使网络失败也清除本地Token
            authTokenManager.clearToken()
            Result.failure(e)
        }
    }
    
    fun isLoggedIn(): Boolean {
        return authTokenManager.isLoggedIn()
    }
    
    fun getCurrentUser(): User? {
        val userJson = authTokenManager.getUserJson()
        return if (userJson != null) {
            try {
                gson.fromJson(userJson, User::class.java)
            } catch (e: Exception) {
                null
            }
        } else {
            null
        }
    }
}

