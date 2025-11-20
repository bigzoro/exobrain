package com.exobrain.app.ui.screen

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material.icons.filled.CalendarToday
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.scale
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.model.Reminder
import com.exobrain.app.data.repository.ReminderRepository
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.LoadingState
import com.exobrain.app.ui.component.StyledCard
import com.exobrain.app.ui.component.StyledTopAppBarDefaults
import java.time.LocalDate
import java.time.format.DateTimeFormatter
import java.util.*

@Composable
fun CalendarScreen(
    onNavigateBack: () -> Unit,
    onReminderClick: (Long) -> Unit = {},
    reminderRepository: ReminderRepository = remember { ReminderRepository() }
) {
    var selectedDate by remember { mutableStateOf(LocalDate.now()) }
    var reminders by remember { mutableStateOf<List<Reminder>>(emptyList()) }
    var isLoading by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()
    
    LaunchedEffect(selectedDate) {
        isLoading = true
        reminderRepository.listReminders()
            .onSuccess { allReminders ->
                // 筛选选中日期的提醒
                reminders = allReminders.filter { reminder ->
                    val reminderDate = parseReminderDate(reminder.whenAt)
                    reminderDate == selectedDate && reminder.status == "pending"
                }
                isLoading = false
            }
            .onFailure {
                isLoading = false
            }
    }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("日历") },
                navigationIcon = {
                    IconButton(onClick = onNavigateBack) {
                        Icon(Icons.Default.ArrowBack, contentDescription = "返回")
                    }
                },
                colors = StyledTopAppBarDefaults.topAppBarColors
            )
        }
    ) { padding ->
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(padding)
                .padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            // 日期选择器（简化版）
            StyledCard(
                modifier = Modifier.fillMaxWidth()
            ) {
                Column(
                    modifier = Modifier.padding(16.dp),
                    verticalArrangement = Arrangement.spacedBy(12.dp)
                ) {
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Text(
                            text = selectedDate.format(DateTimeFormatter.ofPattern("yyyy年MM月dd日")),
                            style = MaterialTheme.typography.titleLarge
                        )
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            IconButton(onClick = {
                                selectedDate = selectedDate.minusDays(1)
                            }) {
                                Icon(Icons.Default.ArrowBack, contentDescription = "前一天")
                            }
                            IconButton(onClick = {
                                selectedDate = LocalDate.now()
                            }) {
                                Icon(Icons.Default.CalendarToday, contentDescription = "今天")
                            }
                            IconButton(onClick = {
                                selectedDate = selectedDate.plusDays(1)
                            }) {
                                Icon(Icons.Default.ArrowBack, contentDescription = "后一天", modifier = Modifier.scale(-1f, 1f))
                            }
                        }
                    }
                }
            }
            
            // 提醒列表
            if (isLoading) {
                LoadingState(modifier = Modifier.fillMaxSize())
            } else if (reminders.isEmpty()) {
                EmptyState(
                    message = "${selectedDate.format(DateTimeFormatter.ofPattern("MM月dd日"))} 暂无提醒",
                    icon = Icons.Default.CalendarToday,
                    modifier = Modifier.fillMaxSize()
                )
            } else {
                Text(
                    text = "今日提醒 (${reminders.size})",
                    style = MaterialTheme.typography.titleMedium
                )
                
                LazyColumn(
                    verticalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    items(reminders, key = { it.id }) { reminder ->
                        StyledCard(
                            modifier = Modifier
                                .fillMaxWidth()
                                .clickable { onReminderClick(reminder.id) }
                        ) {
                            Column(
                                modifier = Modifier.padding(12.dp),
                                verticalArrangement = Arrangement.spacedBy(4.dp)
                            ) {
                                reminder.whenAt?.let { whenAt ->
                                    val timeText = parseReminderTime(whenAt)
                                    if (timeText != null) {
                                        Text(
                                            text = timeText,
                                            style = MaterialTheme.typography.titleSmall,
                                            color = MaterialTheme.colorScheme.primary
                                        )
                                    }
                                }
                                Text(
                                    text = reminder.text,
                                    style = MaterialTheme.typography.bodyMedium
                                )
                                Row(
                                    horizontalArrangement = Arrangement.spacedBy(8.dp),
                                    verticalAlignment = Alignment.CenterVertically
                                ) {
                                    AssistChip(
                                        onClick = { },
                                        label = { Text(reminder.status, style = MaterialTheme.typography.labelSmall) }
                                    )
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}

private fun parseReminderDate(whenAt: String?): LocalDate? {
    if (whenAt == null) return null
    return try {
        java.time.LocalDateTime.parse(
            whenAt,
            DateTimeFormatter.ISO_DATE_TIME
        ).toLocalDate()
    } catch (e: Exception) {
        null // 解析失败时返回 null
    }
}

private fun parseReminderTime(whenAt: String): String? {
    return try {
        val reminderTime = java.time.LocalDateTime.parse(
            whenAt,
            DateTimeFormatter.ISO_DATE_TIME
        )
        reminderTime.format(DateTimeFormatter.ofPattern("HH:mm"))
    } catch (e: Exception) {
        null // 解析失败时返回 null
    }
}

