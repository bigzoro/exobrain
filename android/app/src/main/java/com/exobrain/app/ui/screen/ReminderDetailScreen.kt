package com.exobrain.app.ui.screen

import androidx.compose.foundation.layout.*
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material.icons.filled.Edit
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.model.Reminder
import com.exobrain.app.ui.viewmodel.ReminderViewModel

@Composable
fun ReminderDetailScreen(
    reminderId: Long,
    onNavigateBack: () -> Unit,
    onEdit: (Reminder) -> Unit = {},
    reminderViewModel: ReminderViewModel
) {
    val reminders by reminderViewModel.reminders.collectAsState()
    var reminder by remember { mutableStateOf<Reminder?>(null) }
    var showDeleteDialog by remember { mutableStateOf(false) }
    
    LaunchedEffect(reminderId) {
        reminderViewModel.loadReminders(refresh = true)
        reminder = reminders.find { it.id == reminderId }
    }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("提醒详情") },
                navigationIcon = {
                    IconButton(onClick = onNavigateBack) {
                        Icon(Icons.Default.ArrowBack, contentDescription = "返回")
                    }
                },
                actions = {
                    reminder?.let {
                        IconButton(onClick = { onEdit(it) }) {
                            Icon(Icons.Default.Edit, contentDescription = "编辑")
                        }
                        IconButton(
                            onClick = { showDeleteDialog = true }
                        ) {
                            Icon(
                                Icons.Default.Delete,
                                contentDescription = "删除",
                                tint = MaterialTheme.colorScheme.error
                            )
                        }
                    }
                }
            )
        }
    ) { padding ->
        reminder?.let { currentReminder ->
            Column(
                modifier = Modifier
                    .fillMaxSize()
                    .padding(padding)
                    .padding(16.dp)
            ) {
                Text(
                    text = currentReminder.text,
                    style = MaterialTheme.typography.headlineMedium
                )
                
                Spacer(modifier = Modifier.height(16.dp))
                
                if (currentReminder.whenAt != null) {
                    Text(
                        text = "时间: ${currentReminder.whenAt}",
                        style = MaterialTheme.typography.bodyLarge
                    )
                    Spacer(modifier = Modifier.height(8.dp))
                }
                
                Text(
                    text = "状态: ${currentReminder.status}",
                    style = MaterialTheme.typography.bodyMedium
                )
                
                if (currentReminder.repeatRule != null) {
                    Spacer(modifier = Modifier.height(8.dp))
                    Text(
                        text = "重复: ${currentReminder.repeatRule}",
                        style = MaterialTheme.typography.bodyMedium
                    )
                }
                
                Spacer(modifier = Modifier.height(16.dp))
                
                Text(
                    text = "创建时间: ${currentReminder.createdAt}",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
        } ?: run {
            Box(
                modifier = Modifier
                    .fillMaxSize()
                    .padding(padding),
                contentAlignment = androidx.compose.ui.Alignment.Center
            ) {
                CircularProgressIndicator()
            }
        }
    }
    
    // 删除确认对话框
    if (showDeleteDialog) {
        AlertDialog(
            onDismissRequest = { showDeleteDialog = false },
            title = { Text("删除提醒") },
            text = { Text("确定要删除这个提醒吗？") },
            confirmButton = {
                TextButton(
                    onClick = {
                        reminder?.let {
                            reminderViewModel.deleteReminder(it.id)
                            onNavigateBack()
                        }
                        showDeleteDialog = false
                    },
                    colors = ButtonDefaults.textButtonColors(
                        contentColor = MaterialTheme.colorScheme.error
                    )
                ) {
                    Text("删除")
                }
            },
            dismissButton = {
                TextButton(onClick = { showDeleteDialog = false }) {
                    Text("取消")
                }
            }
        )
    }
}

