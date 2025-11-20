package com.exobrain.app.data.network

import com.exobrain.app.data.local.AuthTokenManager
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.flow
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response
import java.io.BufferedReader
import java.io.InputStreamReader

/**
 * SSE事件数据类
 */
sealed class SSEEvent {
    data class Data(val data: String, val event: String? = null) : SSEEvent()
    data class Error(val error: Throwable) : SSEEvent()
    object Complete : SSEEvent()
}

/**
 * SSE客户端
 * 用于处理Server-Sent Events流式传输
 */
class SSEClient(private val okHttpClient: OkHttpClient) {
    
    /**
     * 连接到SSE端点并返回事件流
     */
    fun connect(
        url: String,
        headers: Map<String, String> = emptyMap(),
        method: String = "GET",
        body: String? = null
    ): Flow<SSEEvent> = flow {
        var response: Response? = null
        var reader: BufferedReader? = null
        
        try {
            val token = try {
                AuthTokenManager.getInstance().getToken()
            } catch (e: Exception) {
                null
            }
            
            val requestBuilder = Request.Builder()
                .url(url)
                .apply {
                    // 添加认证头
                    if (token != null) {
                        addHeader("Authorization", "Bearer $token")
                    }
                    // 添加自定义头
                    headers.forEach { (key, value) ->
                        addHeader(key, value)
                    }
                    // SSE必需的头
                    addHeader("Accept", "text/event-stream")
                    addHeader("Cache-Control", "no-cache")
                    
                    // 如果是POST请求，添加body
                    if (method == "POST" && body != null) {
                        val mediaType = "application/json; charset=utf-8".toMediaType()
                        post(body.toRequestBody(mediaType))
                    }
                }
                .build()
            
            response = okHttpClient.newCall(requestBuilder).execute()
            
            if (!response.isSuccessful) {
                emit(SSEEvent.Error(Exception("HTTP ${response.code}: ${response.message}")))
                return@flow
            }
            
            val body = response.body ?: run {
                emit(SSEEvent.Error(Exception("Response body is null")))
                return@flow
            }
            
            reader = BufferedReader(InputStreamReader(body.byteStream(), Charsets.UTF_8))
            
            var currentEvent: String? = null
            var currentData = StringBuilder()
            
            while (true) {
                val line = reader.readLine() ?: break
                
                when {
                    line.isEmpty() -> {
                        // 空行表示一个事件结束
                        if (currentData.isNotEmpty()) {
                            emit(SSEEvent.Data(
                                data = currentData.toString().trim(),
                                event = currentEvent
                            ))
                            currentData.clear()
                            currentEvent = null
                        }
                    }
                    line.startsWith("event: ") -> {
                        currentEvent = line.substring(7).trim()
                    }
                    line.startsWith("data: ") -> {
                        val data = line.substring(6)
                        currentData.append(data)
                    }
                    line.startsWith("id: ") -> {
                        // 可以保存事件ID用于重连
                        // 暂时忽略
                    }
                    line.startsWith("retry: ") -> {
                        // 可以保存重试间隔
                        // 暂时忽略
                    }
                }
            }
            
            // 处理最后的数据（如果没有空行结尾）
            if (currentData.isNotEmpty()) {
                emit(SSEEvent.Data(
                    data = currentData.toString().trim(),
                    event = currentEvent
                ))
            }
            
            emit(SSEEvent.Complete)
            
        } catch (e: Exception) {
            emit(SSEEvent.Error(e))
        } finally {
            reader?.close()
            response?.close()
        }
    }
}

