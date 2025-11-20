package com.exobrain.app.ui.component

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.CloudDone
import androidx.compose.material.icons.filled.CloudOff
import androidx.compose.material.icons.filled.CloudSync
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.sync.SyncStatus
import com.exobrain.app.data.sync.SyncStatusManager

/**
 * 同步状态指示器
 * 自动从SyncStatusManager获取状态
 */
@Composable
fun SyncStatusIndicator(
    modifier: Modifier = Modifier,
    onManualSync: (() -> Unit)? = null,
    showAlways: Boolean = false
) {
    val status by SyncStatusManager.status.collectAsState()
    
    if (status.pendingCount > 0 || status.isSyncing || !status.isOnline || showAlways) {
        Surface(
            modifier = modifier,
            color = MaterialTheme.colorScheme.surfaceVariant,
            shape = MaterialTheme.shapes.small
        ) {
            Row(
                modifier = Modifier
                    .padding(horizontal = 12.dp, vertical = 8.dp)
                    .then(
                        if (onManualSync != null && !status.isSyncing && !status.isOnline) {
                            Modifier.clickable { onManualSync() }
                        } else {
                            Modifier
                        }
                    ),
                horizontalArrangement = Arrangement.spacedBy(8.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                when {
                    status.isSyncing -> {
                        CircularProgressIndicator(
                            modifier = Modifier.size(16.dp),
                            strokeWidth = 2.dp
                        )
                        Text(
                            text = "同步中...",
                            style = MaterialTheme.typography.labelSmall
                        )
                    }
                    !status.isOnline -> {
                        Icon(
                            imageVector = Icons.Default.CloudOff,
                            contentDescription = null,
                            modifier = Modifier.size(16.dp),
                            tint = MaterialTheme.colorScheme.error
                        )
                        Text(
                            text = if (status.pendingCount > 0) {
                                "离线 · ${status.pendingCount} 项待同步"
                            } else {
                                "离线模式"
                            },
                            style = MaterialTheme.typography.labelSmall,
                            color = MaterialTheme.colorScheme.error
                        )
                        if (onManualSync != null) {
                            IconButton(
                                onClick = onManualSync,
                                modifier = Modifier.size(24.dp)
                            ) {
                                Icon(
                                    Icons.Default.Refresh,
                                    contentDescription = "立即同步",
                                    modifier = Modifier.size(16.dp)
                                )
                            }
                        }
                    }
                    status.pendingCount > 0 -> {
                        Icon(
                            imageVector = Icons.Default.CloudSync,
                            contentDescription = null,
                            modifier = Modifier.size(16.dp)
                        )
                        Text(
                            text = "${status.pendingCount} 项待同步",
                            style = MaterialTheme.typography.labelSmall
                        )
                    }
                    else -> {
                        Icon(
                            imageVector = Icons.Default.CloudDone,
                            contentDescription = null,
                            modifier = Modifier.size(16.dp),
                            tint = MaterialTheme.colorScheme.primary
                        )
                        Text(
                            text = "已同步",
                            style = MaterialTheme.typography.labelSmall,
                            color = MaterialTheme.colorScheme.primary
                        )
                    }
                }
            }
        }
    }
}

/**
 * 同步状态指示器（使用自定义状态）
 * 用于兼容旧代码
 */
@Composable
fun SyncStatusIndicator(
    isSyncing: Boolean = false,
    pendingCount: Int = 0,
    modifier: Modifier = Modifier,
    onManualSync: (() -> Unit)? = null
) {
    if (pendingCount > 0 || isSyncing) {
        Surface(
            modifier = modifier,
            color = MaterialTheme.colorScheme.surfaceVariant,
            shape = MaterialTheme.shapes.small
        ) {
            Row(
                modifier = Modifier
                    .padding(horizontal = 12.dp, vertical = 8.dp)
                    .then(
                        if (onManualSync != null && !isSyncing) {
                            Modifier.clickable { onManualSync() }
                        } else {
                            Modifier
                        }
                    ),
                horizontalArrangement = Arrangement.spacedBy(8.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                if (isSyncing) {
                    CircularProgressIndicator(
                        modifier = Modifier.size(16.dp),
                        strokeWidth = 2.dp
                    )
                    Text(
                        text = "同步中...",
                        style = MaterialTheme.typography.labelSmall
                    )
                } else if (pendingCount > 0) {
                    Icon(
                        imageVector = Icons.Default.CloudSync,
                        contentDescription = null,
                        modifier = Modifier.size(16.dp)
                    )
                    Text(
                        text = "$pendingCount 项待同步",
                        style = MaterialTheme.typography.labelSmall
                    )
                    if (onManualSync != null) {
                        IconButton(
                            onClick = onManualSync,
                            modifier = Modifier.size(24.dp)
                        ) {
                            Icon(
                                Icons.Default.Refresh,
                                contentDescription = "立即同步",
                                modifier = Modifier.size(16.dp)
                            )
                        }
                    }
                }
            }
        }
    }
}

