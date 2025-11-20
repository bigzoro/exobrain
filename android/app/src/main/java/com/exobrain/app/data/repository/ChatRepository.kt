package com.exobrain.app.data.repository

import com.exobrain.app.data.model.*
import com.exobrain.app.data.network.ApiClient
import com.exobrain.app.data.network.SSEEvent
import com.google.gson.Gson
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.catch
import kotlinx.coroutines.flow.flow
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.RequestBody.Companion.toRequestBody

/**
 * 获取建议列表
 */
suspend fun getSuggestions(limit: Int = 10): Result<List<Suggestion>> {
    return try {
        val response = ApiClient.apiService.getSuggestions(limit)
        if (response.isSuccessful && response.body()?.ok == true) {
            Result.success(response.body()!!.data!!)
        } else {
            Result.failure(Exception(response.body()?.err ?: "获取建议失败"))
        }
    } catch (e: Exception) {
        Result.failure(e)
    }
}

class ChatRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService
) {
    private val gson = Gson()
    suspend fun sendMessage(query: String, threadId: Long? = null): Result<ChatResponse> {
        return try {
            val response = apiService.chatAgent(ChatRequest(message = query, threadId = threadId))
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "发送消息失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun listThreads(): Result<List<ChatThread>> {
        return try {
            val response = apiService.listChatThreads()
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取对话列表失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun createThread(title: String = ""): Result<ChatThread> {
        return try {
            val response = apiService.createChatThread(CreateChatThreadRequest(title))
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "创建对话失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun renameThread(id: Long, title: String): Result<ChatThread> {
        return try {
            val response = apiService.updateChatThread(id, UpdateChatThreadRequest(title))
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "重命名对话失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun deleteThread(id: Long): Result<Unit> {
        return try {
            val response = apiService.deleteChatThread(id)
            if (response.isSuccessful) {
                Result.success(Unit)
            } else {
                Result.failure(Exception(response.body()?.err ?: "删除对话失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun getMessages(threadId: Long): Result<List<ChatMessage>> {
        return try {
            val response = apiService.getChatMessages(threadId)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取消息列表失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun chatAsk(
        query: String,
        useLlm: Boolean = false,
        provider: String? = null,
        model: String? = null,
        threadId: Long? = null
    ): Result<ChatResponse> {
        return try {
            val response = apiService.chatAsk(
                ChatAskRequest(
                    query = query,
                    useLlm = useLlm,
                    provider = provider,
                    model = model,
                    threadId = threadId
                )
            )
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "询问失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun updateMessage(id: Long, content: String): Result<ChatMessage> {
        return try {
            val response = apiService.updateChatMessage(id, UpdateChatMessageRequest(content))
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "更新消息失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun deleteMessage(id: Long): Result<Unit> {
        return try {
            val response = apiService.deleteChatMessage(id)
            if (response.isSuccessful) {
                Result.success(Unit)
            } else {
                Result.failure(Exception(response.body()?.err ?: "删除消息失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    /**
     * 发送流式消息（SSE）
     */
    fun sendMessageStream(
        query: String,
        threadId: Long? = null,
        provider: String? = null,
        model: String? = null
    ): Flow<ChatStreamChunk> = flow {
        val baseUrl = ApiClient.getBaseUrl()
        val requestBody = gson.toJson(ChatRequest(
            message = query,
            threadId = threadId
        ))
        
        // 构建SSE URL
        val url = "$baseUrl/api/chat/agent/stream"
        
        // 使用SSE客户端连接（POST请求）
        ApiClient.sseClient.connect(
            url = url,
            method = "POST",
            body = requestBody,
            headers = mapOf("Content-Type" to "application/json")
        ).collect { event ->
            when (event) {
                is SSEEvent.Data -> {
                    try {
                        // 解析JSON数据
                        val jsonData = gson.fromJson(event.data, Map::class.java) as? Map<*, *>
                        if (jsonData != null) {
                            val chunk = ChatStreamChunk(
                                content = jsonData["content"] as? String ?: "",
                                done = jsonData["done"] as? Boolean ?: false,
                                threadId = (jsonData["thread_id"] as? Number)?.toLong(),
                                event = event.event
                            )
                            emit(chunk)
                        } else {
                            // 如果不是JSON，直接作为内容发送
                            emit(ChatStreamChunk(
                                content = event.data,
                                done = false,
                                threadId = null,
                                event = event.event
                            ))
                        }
                    } catch (e: Exception) {
                        // 如果解析失败，直接作为文本内容
                        emit(ChatStreamChunk(
                            content = event.data,
                            done = false,
                            threadId = null,
                            event = event.event
                        ))
                    }
                }
                is SSEEvent.Error -> {
                    throw event.error
                }
                is SSEEvent.Complete -> {
                    // 流结束
                }
            }
        }
    }.catch { e ->
        throw e
    }
}

/**
 * 聊天流式数据块
 */
data class ChatStreamChunk(
    val content: String,
    val done: Boolean = false,
    val threadId: Long? = null,
    val event: String? = null
)

