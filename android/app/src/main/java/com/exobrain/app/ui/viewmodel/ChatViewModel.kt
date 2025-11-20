package com.exobrain.app.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.model.ChatMessage
import com.exobrain.app.data.model.ChatResponse
import com.exobrain.app.data.model.ChatThread
import com.exobrain.app.data.model.Suggestion
import com.exobrain.app.data.repository.ChatRepository
import com.exobrain.app.data.repository.getSuggestions
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class ChatViewModel(
    private val chatRepository: ChatRepository
) : ViewModel() {
    
    private val _uiState = MutableStateFlow<ChatUiState>(ChatUiState.Idle)
    val uiState: StateFlow<ChatUiState> = _uiState.asStateFlow()
    
    private val _messages = MutableStateFlow<List<ChatMessage>>(emptyList())
    val messages: StateFlow<List<ChatMessage>> = _messages.asStateFlow()
    
    private val _threads = MutableStateFlow<List<ChatThread>>(emptyList())
    val threads: StateFlow<List<ChatThread>> = _threads.asStateFlow()
    
    private val _currentThread = MutableStateFlow<ChatThread?>(null)
    val currentThread: StateFlow<ChatThread?> = _currentThread.asStateFlow()
    
    private val _suggestions = MutableStateFlow<List<String>>(emptyList())
    val suggestions: StateFlow<List<String>> = _suggestions.asStateFlow()
    
    private var currentThreadId: Long? = null
    
    // LLM配置参数
    var useLLM: Boolean = true
    var provider: String = "qwen"
    var model: String = ""
    
    fun sendMessage(text: String, useStream: Boolean = true, useLlm: Boolean? = null, provider: String? = null, model: String? = null) {
        val actualUseLLM = useLlm ?: this.useLLM
        val actualProvider = provider ?: this.provider
        val actualModel = model ?: this.model
        viewModelScope.launch {
            // 添加用户消息到列表
            val userMessage = ChatMessage(
                id = System.currentTimeMillis(), // 临时ID
                threadId = currentThreadId ?: 0,
                role = "user",
                content = text,
                createdAt = java.time.Instant.now().toString()
            )
            _messages.value = _messages.value + userMessage
            
            _uiState.value = ChatUiState.Loading
            
            if (actualUseLLM) {
                // 使用LLM Agent模式
                if (useStream) {
                    // 使用流式传输
                    try {
                        // 创建临时AI消息用于流式更新
                        val tempAiMessageId = System.currentTimeMillis()
                        val tempAiMessage = ChatMessage(
                            id = tempAiMessageId,
                            threadId = currentThreadId ?: 0,
                            role = "assistant",
                            content = "",
                            createdAt = java.time.Instant.now().toString()
                        )
                        _messages.value = _messages.value + tempAiMessage
                        
                        var accumulatedContent = ""
                        
                        chatRepository.sendMessageStream(text, currentThreadId, actualProvider, actualModel).collect { chunk ->
                        accumulatedContent += chunk.content
                        
                        // 更新AI消息内容
                        _messages.value = _messages.value.map { msg ->
                            if (msg.id == tempAiMessageId) {
                                msg.copy(content = accumulatedContent)
                            } else {
                                msg
                            }
                        }
                        
                        // 更新threadId
                        if (currentThreadId == null && chunk.threadId != null) {
                            currentThreadId = chunk.threadId
                        }
                        
                        if (chunk.done) {
                            _uiState.value = ChatUiState.Success
                        }
                    }
                } catch (e: Exception) {
                    _uiState.value = ChatUiState.Error(e.message ?: "发送失败")
                    // 移除临时AI消息
                    _messages.value = _messages.value.filter { 
                        it.id != System.currentTimeMillis() || it.role != "assistant" 
                    }
                    // 移除用户消息（因为发送失败）
                    _messages.value = _messages.value.filter { it.id != userMessage.id }
                }
            } else {
                // 使用普通请求
                try {
                    chatRepository.sendMessage(text, currentThreadId)
                        .onSuccess { response ->
                            // 添加AI回复
                            val aiMessage = ChatMessage(
                                id = System.currentTimeMillis(),
                                threadId = response.threadId ?: 0L,
                                role = "assistant",
                                content = response.message,
                                createdAt = java.util.Date().toString()
                            )
                            _messages.value = _messages.value + aiMessage
                            
                            // 更新threadId
                            if (currentThreadId == null && response.threadId != null) {
                                currentThreadId = response.threadId
                            }
                            
                            _uiState.value = ChatUiState.Success
                        }
                        .onFailure { error ->
                            _uiState.value = ChatUiState.Error(error.message ?: "发送失败")
                            // 移除用户消息（因为发送失败）
                            _messages.value = _messages.value.filter { it.id != userMessage.id }
                        }
                } catch (e: Exception) {
                    _uiState.value = ChatUiState.Error(e.message ?: "发送失败")
                    // 移除用户消息（因为发送失败）
                    _messages.value = _messages.value.filter { it.id != userMessage.id }
                }
            }
            } else {
                // 使用本地规则模式（chatAsk API）
                try {
                    chatRepository.chatAsk(text, useLlm = false, actualProvider, actualModel, currentThreadId)
                        .onSuccess { response ->
                            // 添加AI回复
                            val aiMessage = ChatMessage(
                                id = System.currentTimeMillis(),
                                threadId = response.threadId ?: 0L,
                                role = "assistant",
                                content = response.message,
                                createdAt = java.time.Instant.now().toString()
                            )
                            _messages.value = _messages.value + aiMessage
                            
                            // 更新threadId
                            if (currentThreadId == null && response.threadId != null) {
                                currentThreadId = response.threadId
                            }
                            
                            _uiState.value = ChatUiState.Success
                        }
                        .onFailure { error ->
                            _uiState.value = ChatUiState.Error(error.message ?: "发送失败")
                            // 移除用户消息（因为发送失败）
                            _messages.value = _messages.value.filter { it.id != userMessage.id }
                        }
                } catch (e: Exception) {
                    _uiState.value = ChatUiState.Error(e.message ?: "发送失败")
                    // 移除用户消息（因为发送失败）
                    _messages.value = _messages.value.filter { it.id != userMessage.id }
                }
            }
        }
    }
    
    fun loadMessages(threadId: Long) {
        viewModelScope.launch {
            _uiState.value = ChatUiState.Loading
            currentThreadId = threadId
            
            chatRepository.getMessages(threadId)
                .onSuccess { messageList ->
                    _messages.value = messageList
                    _uiState.value = ChatUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = ChatUiState.Error(error.message ?: "加载消息失败")
                }
        }
    }
    
    fun clearMessages() {
        _messages.value = emptyList()
        currentThreadId = null
        _uiState.value = ChatUiState.Idle
    }
    
    fun updateMessage(id: Long, content: String) {
        viewModelScope.launch {
            chatRepository.updateMessage(id, content)
                .onSuccess { updatedMessage ->
                    _messages.value = _messages.value.map {
                        if (it.id == id) updatedMessage else it
                    }
                    _uiState.value = ChatUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = ChatUiState.Error(error.message ?: "更新消息失败")
                }
        }
    }
    
    fun deleteMessage(id: Long) {
        viewModelScope.launch {
            chatRepository.deleteMessage(id)
                .onSuccess {
                    _messages.value = _messages.value.filter { it.id != id }
                    _uiState.value = ChatUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = ChatUiState.Error(error.message ?: "删除消息失败")
                }
        }
    }
    
    // 线程管理功能
    fun loadThreads() {
        viewModelScope.launch {
            chatRepository.listThreads()
                .onSuccess { threadList ->
                    _threads.value = threadList
                    // 如果没有当前线程且有线程列表，选择第一个
                    if (currentThreadId == null && threadList.isNotEmpty()) {
                        selectThread(threadList[0].id)
                    }
                }
                .onFailure { error ->
                    _uiState.value = ChatUiState.Error(error.message ?: "加载线程列表失败")
                }
        }
    }
    
    fun selectThread(threadId: Long) {
        currentThreadId = threadId
        _currentThread.value = _threads.value.find { it.id == threadId }
        loadMessages(threadId)
    }
    
    fun createThread(title: String = "") {
        viewModelScope.launch {
            chatRepository.createThread(title)
                .onSuccess { thread ->
                    _threads.value = listOf(thread) + _threads.value
                    selectThread(thread.id)
                }
                .onFailure { error ->
                    _uiState.value = ChatUiState.Error(error.message ?: "创建线程失败")
                }
        }
    }
    
    fun renameThread(id: Long, title: String) {
        viewModelScope.launch {
            chatRepository.renameThread(id, title)
                .onSuccess { updatedThread ->
                    _threads.value = _threads.value.map {
                        if (it.id == id) updatedThread else it
                    }
                    if (currentThreadId == id) {
                        _currentThread.value = updatedThread
                    }
                }
                .onFailure { error ->
                    _uiState.value = ChatUiState.Error(error.message ?: "重命名线程失败")
                }
        }
    }
    
    fun deleteThread(id: Long) {
        viewModelScope.launch {
            val wasCurrentThread = currentThreadId == id
            
            // 先立即从内存中移除（提供即时反馈）
            // 创建新列表实例，确保引用发生变化以触发重组
            val updatedThreads = _threads.value.filter { it.id != id }
            _threads.value = updatedThreads
            
            // 如果删除的是当前线程，立即处理
            if (wasCurrentThread) {
                if (updatedThreads.isNotEmpty()) {
                    selectThread(updatedThreads[0].id)
                } else {
                    currentThreadId = null
                    _currentThread.value = null
                    _messages.value = emptyList()
                }
            }
            
            // 执行删除操作
            chatRepository.deleteThread(id)
                .onSuccess {
                    // 删除成功后，重新加载线程列表以确保数据同步
                    loadThreads()
                }
                .onFailure { error ->
                    // 如果删除失败，恢复线程列表
                    loadThreads()
                    _uiState.value = ChatUiState.Error(error.message ?: "删除线程失败")
                }
        }
    }
    
    /**
     * 加载建议
     */
    fun loadSuggestions(limit: Int = 10) {
        viewModelScope.launch {
            getSuggestions(limit)
                .onSuccess { suggestionList ->
                    _suggestions.value = suggestionList.map { it.title }
                        .filter { it.isNotBlank() }
                        .distinct()
                        .take(10)
                }
                .onFailure {
                    // 建议加载失败不影响主要功能，静默失败
                }
        }
    }
    
    /**
     * 清空建议
     */
    fun clearSuggestions() {
        _suggestions.value = emptyList()
    }
}

sealed class ChatUiState {
    object Idle : ChatUiState()
    object Loading : ChatUiState()
    object Success : ChatUiState()
    data class Error(val message: String) : ChatUiState()
}

