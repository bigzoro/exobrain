package com.exobrain.app.ui.component

import androidx.compose.foundation.layout.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp

/**
 * 通用的确认对话框
 */
@Composable
fun ConfirmDialog(
    title: String,
    message: String,
    confirmText: String = "确认",
    cancelText: String = "取消",
    onConfirm: () -> Unit,
    onDismiss: () -> Unit,
    modifier: Modifier = Modifier
) {
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(title) },
        text = { Text(message) },
        confirmButton = {
            TextButton(onClick = onConfirm) {
                Text(confirmText)
            }
        },
        dismissButton = {
            TextButton(onClick = onDismiss) {
                Text(cancelText)
            }
        },
        modifier = modifier
    )
}

/**
 * 通用的删除确认对话框
 */
@Composable
fun DeleteConfirmDialog(
    itemName: String = "",
    onConfirm: () -> Unit,
    onDismiss: () -> Unit,
    modifier: Modifier = Modifier
) {
    ConfirmDialog(
        title = "确认删除",
        message = if (itemName.isNotBlank()) {
            "确定要删除「$itemName」吗？此操作不可撤销。"
        } else {
            "确定要删除吗？此操作不可撤销。"
        },
        confirmText = "删除",
        cancelText = "取消",
        onConfirm = onConfirm,
        onDismiss = onDismiss,
        modifier = modifier
    )
}

/**
 * 通用的输入对话框
 */
@Composable
fun InputDialog(
    title: String,
    label: String,
    initialValue: String = "",
    hint: String? = null,
    onConfirm: (String) -> Unit,
    onDismiss: () -> Unit,
    modifier: Modifier = Modifier,
    validator: ((String) -> String?)? = null // 返回错误消息，null表示有效
) {
    var value by remember { mutableStateOf(initialValue) }
    var errorMessage by remember { mutableStateOf<String?>(null) }
    
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(title) },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                OutlinedTextField(
                    value = value,
                    onValueChange = { 
                        value = it
                        errorMessage = validator?.invoke(it)
                    },
                    label = { Text(label) },
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth(),
                    isError = errorMessage != null,
                    supportingText = errorMessage?.let { { Text(it) } }
                )
                hint?.let {
                    Text(
                        text = it,
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
            }
        },
        confirmButton = {
            TextButton(
                onClick = {
                    val error = validator?.invoke(value)
                    if (error == null) {
                        onConfirm(value)
                    } else {
                        errorMessage = error
                    }
                },
                enabled = value.isNotBlank() && errorMessage == null
            ) {
                Text("确认")
            }
        },
        dismissButton = {
            TextButton(onClick = onDismiss) {
                Text("取消")
            }
        },
        modifier = modifier
    )
}

