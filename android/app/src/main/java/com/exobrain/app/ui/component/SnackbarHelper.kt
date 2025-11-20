package com.exobrain.app.ui.component

import androidx.compose.material3.Snackbar
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.SnackbarResult
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Modifier
import kotlinx.coroutines.launch

/**
 * 记住 SnackbarHostState
 */
@Composable
fun rememberSnackbarHostState(): SnackbarHostState {
    return remember { SnackbarHostState() }
}

/**
 * Snackbar 主机组件
 */
@Composable
fun SnackbarHostComponent(
    snackbarHostState: SnackbarHostState,
    modifier: Modifier = Modifier
) {
    SnackbarHost(
        hostState = snackbarHostState,
        modifier = modifier
    ) { snackbarData ->
        Snackbar(snackbarData = snackbarData)
    }
}

/**
 * 显示 Snackbar 消息
 */
suspend fun SnackbarHostState.showMessage(
    message: String,
    actionLabel: String? = null,
    duration: androidx.compose.material3.SnackbarDuration = androidx.compose.material3.SnackbarDuration.Short
): SnackbarResult {
    return showSnackbar(
        message = message,
        actionLabel = actionLabel,
        duration = duration
    )
}

/**
 * 显示成功消息
 */
suspend fun SnackbarHostState.showSuccess(message: String) {
    showMessage(message, duration = androidx.compose.material3.SnackbarDuration.Short)
}

/**
 * 显示错误消息
 */
suspend fun SnackbarHostState.showError(message: String) {
    showMessage(message, duration = androidx.compose.material3.SnackbarDuration.Long)
}

/**
 * 显示信息消息
 */
suspend fun SnackbarHostState.showInfo(message: String) {
    showMessage(message, duration = androidx.compose.material3.SnackbarDuration.Short)
}

/**
 * Composable 扩展函数：在协程作用域中显示消息
 */
@Composable
fun rememberShowSnackbar(snackbarHostState: SnackbarHostState): (String, String?) -> Unit {
    val scope = rememberCoroutineScope()
    return remember(snackbarHostState) {
        { message, actionLabel ->
            scope.launch {
                snackbarHostState.showMessage(message, actionLabel)
            }
        }
    }
}

/**
 * Composable 扩展函数：显示成功消息
 */
@Composable
fun rememberShowSuccess(snackbarHostState: SnackbarHostState): (String) -> Unit {
    val scope = rememberCoroutineScope()
    return remember(snackbarHostState) {
        { message ->
            scope.launch {
                snackbarHostState.showSuccess(message)
            }
        }
    }
}

/**
 * Composable 扩展函数：显示错误消息
 */
@Composable
fun rememberShowError(snackbarHostState: SnackbarHostState): (String) -> Unit {
    val scope = rememberCoroutineScope()
    return remember(snackbarHostState) {
        { message ->
            scope.launch {
                snackbarHostState.showError(message)
            }
        }
    }
}

/**
 * Composable 扩展函数：显示信息消息
 */
@Composable
fun rememberShowInfo(snackbarHostState: SnackbarHostState): (String) -> Unit {
    val scope = rememberCoroutineScope()
    return remember(snackbarHostState) {
        { message ->
            scope.launch {
                snackbarHostState.showInfo(message)
            }
        }
    }
}

