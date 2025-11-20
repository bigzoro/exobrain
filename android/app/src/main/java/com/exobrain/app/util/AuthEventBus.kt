package com.exobrain.app.util

import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.asSharedFlow

/**
 * 认证事件总线
 * 用于在应用层处理认证相关事件（如401未授权）
 */
object AuthEventBus {
    private val _authEvents = MutableSharedFlow<AuthEvent>(extraBufferCapacity = 1)
    val authEvents: SharedFlow<AuthEvent> = _authEvents.asSharedFlow()
    
    fun emit(event: AuthEvent) {
        _authEvents.tryEmit(event)
    }
}

sealed class AuthEvent {
    object Unauthorized : AuthEvent()
    object Logout : AuthEvent()
}

