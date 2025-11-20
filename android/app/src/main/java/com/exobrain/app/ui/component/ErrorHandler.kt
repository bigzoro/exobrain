package com.exobrain.app.ui.component

import androidx.compose.foundation.layout.*
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Error
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp

/**
 * 统一的错误处理策略
 */
object ErrorHandlingStrategy {
    /**
     * 判断错误是否应该显示为ErrorState（全屏错误）
     * 其他错误显示为Snackbar
     */
    fun shouldShowAsErrorState(error: Throwable): Boolean {
        return when {
            // 网络错误、服务器错误等关键错误显示为ErrorState
            error.message?.contains("网络", ignoreCase = true) == true -> true
            error.message?.contains("服务器", ignoreCase = true) == true -> true
            error.message?.contains("timeout", ignoreCase = true) == true -> true
            // 其他错误显示为Snackbar
            else -> false
        }
    }
    
    /**
     * 判断错误是否应该显示为Snackbar
     */
    fun shouldShowAsSnackbar(error: Throwable): Boolean {
        return !shouldShowAsErrorState(error)
    }
}

/**
 * 统一的错误显示组件
 * 根据错误类型自动选择显示方式
 */
@Composable
fun UnifiedErrorHandler(
    error: Throwable?,
    onRetry: (() -> Unit)? = null,
    modifier: Modifier = Modifier,
    showAsSnackbar: Boolean = false
) {
    if (error == null) return
    
    if (showAsSnackbar || ErrorHandlingStrategy.shouldShowAsSnackbar(error)) {
        // 使用Snackbar显示（需要在调用处使用SnackbarHost）
        // 这里只返回空，实际显示由调用处处理
    } else {
        // 使用ErrorState显示
        ErrorState(
            message = error.message ?: "发生错误",
            onRetry = onRetry,
            modifier = modifier
        )
    }
}
