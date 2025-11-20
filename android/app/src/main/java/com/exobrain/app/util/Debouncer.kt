package com.exobrain.app.util

import kotlinx.coroutines.*
import kotlinx.coroutines.flow.*

/**
 * 防抖工具函数
 * 用于延迟执行操作，避免频繁调用
 */
@OptIn(FlowPreview::class)
fun <T> Flow<T>.debounce(timeoutMillis: Long = 300): Flow<T> {
    return this.debounce(timeoutMillis)
}

/**
 * 防抖操作符扩展函数
 * 用于在协程中延迟执行操作
 */
class Debouncer(private val delayMs: Long = 300) {
    private var debounceJob: Job? = null
    
    fun debounce(action: suspend () -> Unit) {
        debounceJob?.cancel()
        debounceJob = CoroutineScope(Dispatchers.Main).launch {
            delay(delayMs)
            action()
        }
    }
    
    fun cancel() {
        debounceJob?.cancel()
    }
}

