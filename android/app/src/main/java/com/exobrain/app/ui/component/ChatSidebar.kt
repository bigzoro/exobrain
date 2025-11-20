package com.exobrain.app.ui.component

import androidx.compose.animation.Crossfade
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.model.ChatThread
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.StyledPrimaryButton

/**
 * 可展开的聊天侧边栏
 * 默认只显示图标，展开时显示完整对话列表
 */
@Composable
fun ChatSidebar(
    threads: List<ChatThread>,
    currentThreadId: Long?,
    isExpanded: Boolean,
    onToggleExpand: () -> Unit,
    onThreadSelect: (Long) -> Unit,
    onThreadRename: (ChatThread) -> Unit,
    onThreadDelete: (Long) -> Unit,
    onNewThread: () -> Unit,
    modifier: Modifier = Modifier
) {
    val sidebarWidth by animateDpAsState(
        targetValue = if (isExpanded) 280.dp else 0.dp,
        animationSpec = tween(durationMillis = 300),
        label = "sidebar_width"
    )
    
    Box(
        modifier = modifier
            .fillMaxSize()
    ) {
        Surface(
            modifier = Modifier
                .width(sidebarWidth)
                .fillMaxHeight()
                .align(Alignment.CenterStart), // 左对齐，覆盖在主内容上
            color = MaterialTheme.colorScheme.surface,
            shadowElevation = 8.dp, // 增加阴影，突出覆盖效果
            tonalElevation = 4.dp
        ) {
            // 只有展开时才显示内容
            if (isExpanded) {
                ExpandedSidebarContent(
                    threads = threads,
                    currentThreadId = currentThreadId,
                    onToggleExpand = onToggleExpand,
                    onThreadSelect = onThreadSelect,
                    onThreadRename = onThreadRename,
                    onThreadDelete = onThreadDelete,
                    onNewThread = onNewThread
                )
            }
        }
    }
}

/**
 * 展开状态的侧边栏内容
 */
@Composable
private fun ExpandedSidebarContent(
    threads: List<ChatThread>,
    currentThreadId: Long?,
    onToggleExpand: () -> Unit,
    onThreadSelect: (Long) -> Unit,
    onThreadRename: (ChatThread) -> Unit,
    onThreadDelete: (Long) -> Unit,
    onNewThread: () -> Unit
) {
    Column(modifier = Modifier.fillMaxSize()) {
        // 标题栏
        Surface(
            modifier = Modifier.fillMaxWidth(),
            color = MaterialTheme.colorScheme.surfaceVariant.copy(alpha = 0.3f)
        ) {
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(horizontal = 16.dp, vertical = 12.dp),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    "对话",
                    style = MaterialTheme.typography.titleLarge,
                    fontWeight = FontWeight.Bold,
                    color = MaterialTheme.colorScheme.onSurface
                )
                IconButton(
                    onClick = onToggleExpand,
                    modifier = Modifier.size(40.dp)
                ) {
                    Icon(
                        Icons.Default.ChevronLeft,
                        contentDescription = "折叠",
                        tint = MaterialTheme.colorScheme.onSurface
                    )
                }
            }
        }
        
        // 新建按钮
        StyledPrimaryButton(
            onClick = onNewThread,
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 12.dp, vertical = 12.dp)
        ) {
            Icon(
                Icons.Default.Add,
                contentDescription = null,
                modifier = Modifier.size(20.dp)
            )
            Spacer(modifier = Modifier.width(8.dp))
            Text("新建")
        }
        
        Divider(
            thickness = 1.dp,
            color = MaterialTheme.colorScheme.outline.copy(alpha = 0.2f)
        )
        
        // 线程列表
        LazyColumn(
            modifier = Modifier.weight(1f),
            contentPadding = PaddingValues(vertical = 8.dp)
        ) {
            if (threads.isEmpty()) {
                item {
                    EmptyState(
                        message = "暂无对话",
                        icon = Icons.Default.ChatBubble,
                        actionLabel = "新建",
                        onAction = onNewThread,
                        modifier = Modifier
                            .fillMaxWidth()
                            .padding(24.dp)
                    )
                }
            } else {
                items(threads, key = { it.id }) { thread ->
                    ThreadListItem(
                        thread = thread,
                        isSelected = thread.id == currentThreadId,
                        onSelect = { onThreadSelect(thread.id) },
                        onRename = { onThreadRename(thread) },
                        onDelete = { onThreadDelete(thread.id) }
                    )
                }
            }
        }
    }
}

/**
 * 折叠状态的侧边栏内容
 */
@Composable
private fun CollapsedSidebarContent(
    threads: List<ChatThread>,
    totalCount: Int,
    currentThreadId: Long?,
    onToggleExpand: () -> Unit,
    onThreadSelect: (Long) -> Unit,
    onNewThread: () -> Unit
) {
    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(vertical = 8.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(8.dp)
    ) {
        // 展开按钮
        IconButton(
            onClick = onToggleExpand,
            modifier = Modifier.size(56.dp)
        ) {
            Icon(
                Icons.Default.Menu,
                contentDescription = "展开对话列表",
                modifier = Modifier.size(24.dp),
                tint = MaterialTheme.colorScheme.primary
            )
        }
        
        Divider(
            modifier = Modifier
                .width(32.dp)
                .padding(vertical = 4.dp),
            thickness = 1.dp,
            color = MaterialTheme.colorScheme.outline.copy(alpha = 0.2f)
        )
        
        // 线程图标列表
        LazyColumn(
            modifier = Modifier.weight(1f),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(4.dp),
            contentPadding = PaddingValues(vertical = 8.dp)
        ) {
            item {
                // 新建按钮（图标）
                IconButton(
                    onClick = onNewThread,
                    modifier = Modifier.size(48.dp)
                ) {
                    Icon(
                        Icons.Default.Add,
                        contentDescription = "新建对话",
                        modifier = Modifier.size(24.dp),
                        tint = MaterialTheme.colorScheme.primary
                    )
                }
            }
            
            items(threads, key = { it.id }) { thread ->
                val isSelected = thread.id == currentThreadId
                IconButton(
                    onClick = { onThreadSelect(thread.id) },
                    modifier = Modifier.size(48.dp)
                ) {
                    Surface(
                        modifier = Modifier.size(40.dp),
                        shape = RoundedCornerShape(12.dp),
                        color = if (isSelected) {
                            MaterialTheme.colorScheme.primaryContainer
                        } else {
                            MaterialTheme.colorScheme.surfaceVariant.copy(alpha = 0.3f)
                        },
                        border = if (isSelected) {
                            androidx.compose.foundation.BorderStroke(
                                2.dp,
                                MaterialTheme.colorScheme.primary
                            )
                        } else null
                    ) {
                        Box(
                            modifier = Modifier.fillMaxSize(),
                            contentAlignment = Alignment.Center
                        ) {
                            Icon(
                                Icons.Default.ChatBubble,
                                contentDescription = thread.title ?: "对话",
                                modifier = Modifier.size(20.dp),
                                tint = if (isSelected) {
                                    MaterialTheme.colorScheme.primary
                                } else {
                                    MaterialTheme.colorScheme.onSurfaceVariant
                                }
                            )
                        }
                    }
                }
            }
            
            if (totalCount > 8) {
                item {
                    Text(
                        "+${totalCount - 8}",
                        style = MaterialTheme.typography.labelSmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        modifier = Modifier.padding(top = 4.dp)
                    )
                }
            }
        }
    }
}

/**
 * 线程列表项（展开状态下使用）
 */
@Composable
fun ThreadListItem(
    thread: ChatThread,
    isSelected: Boolean,
    onSelect: () -> Unit,
    onRename: () -> Unit,
    onDelete: () -> Unit
) {
    var showMenu by remember { mutableStateOf(false) }
    
    Surface(
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 8.dp, vertical = 4.dp)
            .clickable { onSelect() },
        color = if (isSelected) {
            MaterialTheme.colorScheme.primaryContainer.copy(alpha = 0.5f)
        } else {
            MaterialTheme.colorScheme.surface
        },
        shape = RoundedCornerShape(12.dp),
        shadowElevation = if (isSelected) 2.dp else 0.dp,
        tonalElevation = if (isSelected) 1.dp else 0.dp
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 16.dp, vertical = 14.dp),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically
        ) {
            Column(
                modifier = Modifier
                    .weight(1f)
                    .padding(end = 8.dp)
            ) {
                Text(
                    thread.title ?: "未命名对话",
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = if (isSelected) FontWeight.Bold else FontWeight.Normal,
                    color = if (isSelected) {
                        MaterialTheme.colorScheme.onPrimaryContainer
                    } else {
                        MaterialTheme.colorScheme.onSurface
                    },
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis
                )
                Spacer(modifier = Modifier.height(4.dp))
                Text(
                    formatThreadTime(thread.updatedAt ?: thread.createdAt),
                    style = MaterialTheme.typography.bodySmall,
                    color = if (isSelected) {
                        MaterialTheme.colorScheme.onPrimaryContainer.copy(alpha = 0.7f)
                    } else {
                        MaterialTheme.colorScheme.onSurfaceVariant
                    }
                )
            }
            
            Box {
                IconButton(
                    onClick = { showMenu = true },
                    modifier = Modifier.size(40.dp)
                ) {
                    Icon(
                        Icons.Default.MoreVert,
                        contentDescription = "更多",
                        modifier = Modifier.size(20.dp),
                        tint = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
                
                DropdownMenu(
                    expanded = showMenu,
                    onDismissRequest = { showMenu = false }
                ) {
                    DropdownMenuItem(
                        text = { Text("重命名") },
                        onClick = {
                            onRename()
                            showMenu = false
                        },
                        leadingIcon = {
                            Icon(
                                Icons.Default.Edit,
                                contentDescription = null,
                                modifier = Modifier.size(20.dp)
                            )
                        }
                    )
                    DropdownMenuItem(
                        text = {
                            Text(
                                "删除",
                                color = MaterialTheme.colorScheme.error
                            )
                        },
                        onClick = {
                            onDelete()
                            showMenu = false
                        },
                        leadingIcon = {
                            Icon(
                                Icons.Default.Delete,
                                contentDescription = null,
                                tint = MaterialTheme.colorScheme.error,
                                modifier = Modifier.size(20.dp)
                            )
                        }
                    )
                }
            }
        }
    }
}

/**
 * 格式化线程时间
 */
fun formatThreadTime(timeStr: String?): String {
    if (timeStr == null || timeStr.isEmpty()) return ""
    return try {
        val instant = java.time.Instant.parse(timeStr)
        val now = java.time.Instant.now()
        val duration = java.time.Duration.between(instant, now)
        
        when {
            duration.toMinutes() < 1 -> "刚刚"
            duration.toMinutes() < 60 -> "${duration.toMinutes()}分钟前"
            duration.toHours() < 24 -> "${duration.toHours()}小时前"
            duration.toDays() < 7 -> "${duration.toDays()}天前"
            else -> {
                val formatter = java.time.format.DateTimeFormatter.ofPattern("MM-dd")
                    .withZone(java.time.ZoneId.systemDefault())
                formatter.format(instant)
            }
        }
    } catch (e: Exception) {
        timeStr
    }
}

