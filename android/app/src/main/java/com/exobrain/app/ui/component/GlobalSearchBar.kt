package com.exobrain.app.ui.component

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.Search
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.unit.dp

/**
 * 全局搜索栏组件
 * 可以在TopAppBar中作为action使用
 */
@Composable
fun GlobalSearchBar(
    onSearch: (String) -> Unit,
    onNavigateToSearch: (() -> Unit)? = null,
    modifier: Modifier = Modifier,
    placeholder: String = "搜索笔记、提醒、联系人..."
) {
    var expanded by remember { mutableStateOf(false) }
    var searchQuery by remember { mutableStateOf("") }
    val focusRequester = remember { FocusRequester() }
    
    // 搜索图标按钮
    IconButton(
        onClick = { expanded = true }
    ) {
        Icon(
            Icons.Default.Search,
            contentDescription = "搜索",
            tint = MaterialTheme.colorScheme.onSurface
        )
    }
    
    // 搜索对话框
    if (expanded) {
        AlertDialog(
            onDismissRequest = { expanded = false },
            title = { Text("搜索") },
            text = {
                Column(
                    modifier = Modifier.fillMaxWidth(),
                    verticalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    OutlinedTextField(
                        value = searchQuery,
                        onValueChange = { searchQuery = it },
                        placeholder = { Text(placeholder) },
                        leadingIcon = {
                            Icon(Icons.Default.Search, contentDescription = null)
                        },
                        trailingIcon = {
                            if (searchQuery.isNotEmpty()) {
                                IconButton(onClick = { searchQuery = "" }) {
                                    Icon(Icons.Default.Close, contentDescription = "清除")
                                }
                            }
                        },
                        modifier = Modifier
                            .fillMaxWidth()
                            .focusRequester(focusRequester),
                        singleLine = true,
                        shape = RoundedCornerShape(12.dp)
                    )
                    
                    // 快捷搜索建议
                    if (searchQuery.isEmpty()) {
                        Text(
                            "提示：输入关键词搜索笔记、提醒或联系人",
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant
                        )
                    }
                }
            },
            confirmButton = {
                TextButton(
                    onClick = {
                        if (searchQuery.isNotBlank()) {
                            onSearch(searchQuery.trim())
                            if (onNavigateToSearch != null) {
                                onNavigateToSearch()
                            }
                            expanded = false
                        }
                    },
                    enabled = searchQuery.isNotBlank()
                ) {
                    Text("搜索")
                }
            },
            dismissButton = {
                TextButton(onClick = { expanded = false }) {
                    Text("取消")
                }
            }
        )
    }
    
    // 自动聚焦
    LaunchedEffect(expanded) {
        if (expanded) {
            kotlinx.coroutines.delay(100)
            focusRequester.requestFocus()
        }
    }
}
