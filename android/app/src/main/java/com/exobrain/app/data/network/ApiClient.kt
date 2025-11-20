package com.exobrain.app.data.network

import com.exobrain.app.data.local.AuthTokenManager
import com.exobrain.app.util.AuthEventBus
import com.exobrain.app.util.AuthEvent
import okhttp3.Interceptor
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.logging.HttpLoggingInterceptor
import retrofit2.Retrofit
import retrofit2.converter.gson.GsonConverterFactory
import java.util.concurrent.TimeUnit

object ApiClient {
    // 从 BuildConfig 读取 BASE_URL
    private val BASE_URL = com.exobrain.app.BuildConfig.BASE_URL
    
    // 注意：这里需要在使用前初始化AuthTokenManager
    // 在MainActivity中已经初始化，这里直接使用
    private fun getAuthTokenManager(): AuthTokenManager? {
        return try {
            AuthTokenManager.getInstance()
        } catch (e: IllegalStateException) {
            null // 如果未初始化，返回null
        }
    }
    
    // 认证拦截器：自动添加Token
    private val authInterceptor = Interceptor { chain ->
        val originalRequest = chain.request()
        val token = getAuthTokenManager()?.getToken()
        
        val newRequest = if (token != null) {
            originalRequest.newBuilder()
                .header("Authorization", "Bearer $token")
                .build()
        } else {
            originalRequest
        }
        
        val response = chain.proceed(newRequest)
        
        // 处理401未授权
        if (response.code == 401) {
            getAuthTokenManager()?.clearToken()
            // 发送未授权事件，由应用层处理
            AuthEventBus.emit(AuthEvent.Unauthorized)
        }
        
        response
    }
    
    // 日志拦截器
    private val loggingInterceptor = HttpLoggingInterceptor().apply {
        level = if (com.exobrain.app.BuildConfig.DEBUG) {
            HttpLoggingInterceptor.Level.BODY
        } else {
            HttpLoggingInterceptor.Level.NONE
        }
    }
    
    val okHttpClient = OkHttpClient.Builder()
        .addInterceptor(authInterceptor)
        .addInterceptor(RetryInterceptor(maxRetries = 3, retryDelayMs = 1000))
        .addInterceptor(loggingInterceptor)
        .connectTimeout(30, TimeUnit.SECONDS)
        .readTimeout(30, TimeUnit.SECONDS)
        .writeTimeout(30, TimeUnit.SECONDS)
        .build()
    
    private val retrofit = Retrofit.Builder()
        .baseUrl(BASE_URL)
        .client(okHttpClient)
        .addConverterFactory(GsonConverterFactory.create())
        .build()
    
    val apiService: ApiService = retrofit.create(ApiService::class.java)
    
    // SSE客户端实例
    val sseClient: SSEClient = SSEClient(okHttpClient)
    
    // 获取完整URL（用于SSE连接）
    fun getBaseUrl(): String = BASE_URL
}

