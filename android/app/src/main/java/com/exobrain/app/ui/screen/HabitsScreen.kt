package com.exobrain.app.ui.screen

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.model.PersonalizedRecommendation
import com.exobrain.app.data.model.UserHabit
import com.exobrain.app.data.repository.HabitsRepository
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.ErrorState
import com.exobrain.app.ui.component.LoadingState
import com.exobrain.app.ui.viewmodel.HabitsViewModel

@Composable
fun HabitsScreen(
    onNavigateBack: () -> Unit,
    onNoteClick: (Long) -> Unit = {},
    onPersonClick: (Long) -> Unit = {},
    onReminderClick: () -> Unit = {},
    habitsViewModel: HabitsViewModel = remember {
        HabitsViewModel(HabitsRepository())
    }
) {
    var selectedDays by remember { mutableStateOf(30) }
    
    val uiState by habitsViewModel.uiState.collectAsState()
    val habits by habitsViewModel.habits.collectAsState()
    val recommendations by habitsViewModel.recommendations.collectAsState()
    
    LaunchedEffect(selectedDays) {
        habitsViewModel.loadHabits(selectedDays)
    }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("使用习惯") },
                navigationIcon = {
                    IconButton(onClick = onNavigateBack) {
                        Icon(Icons.Default.ArrowBack, contentDescription = "返回")
                    }
                }
            )
        }
    ) { padding ->
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(padding)
        ) {
            // 时间选择
            Card(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(16.dp)
            ) {
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(16.dp),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Text("分析时间段")
                    var expanded by remember { mutableStateOf(false) }
                    ExposedDropdownMenuBox(
                        expanded = expanded,
                        onExpandedChange = { expanded = !expanded }
                    ) {
                        OutlinedTextField(
                            value = when (selectedDays) {
                                7 -> "最近7天"
                                30 -> "最近30天"
                                90 -> "最近90天"
                                else -> "最近${selectedDays}天"
                            },
                            onValueChange = {},
                            readOnly = true,
                            trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(expanded = expanded) },
                            modifier = Modifier.menuAnchor()
                        )
                        ExposedDropdownMenu(
                            expanded = expanded,
                            onDismissRequest = { expanded = false }
                        ) {
                            DropdownMenuItem(
                                text = { Text("最近7天") },
                                onClick = {
                                    selectedDays = 7
                                    expanded = false
                                }
                            )
                            DropdownMenuItem(
                                text = { Text("最近30天") },
                                onClick = {
                                    selectedDays = 30
                                    expanded = false
                                }
                            )
                            DropdownMenuItem(
                                text = { Text("最近90天") },
                                onClick = {
                                    selectedDays = 90
                                    expanded = false
                                }
                            )
                        }
                    }
                }
            }
            
            when (uiState) {
                is com.exobrain.app.ui.viewmodel.HabitsUiState.Loading -> {
                    LoadingState(
                        modifier = Modifier
                            .fillMaxSize()
                            .weight(1f)
                    )
                }
                is com.exobrain.app.ui.viewmodel.HabitsUiState.Error -> {
                    ErrorState(
                        message = (uiState as com.exobrain.app.ui.viewmodel.HabitsUiState.Error).message,
                        onRetry = { habitsViewModel.loadHabits(selectedDays) },
                        modifier = Modifier
                            .fillMaxSize()
                            .weight(1f)
                    )
                }
                is com.exobrain.app.ui.viewmodel.HabitsUiState.Success -> {
                    LazyColumn(
                        modifier = Modifier
                            .fillMaxSize()
                            .weight(1f),
                        contentPadding = PaddingValues(16.dp),
                        verticalArrangement = Arrangement.spacedBy(16.dp)
                    ) {
                        if (habits.isEmpty()) {
                            item {
                                EmptyState(
                                    message = "暂无习惯数据",
                                    modifier = Modifier.fillMaxWidth()
                                )
                            }
                        } else {
                            item {
                                Text(
                                    text = "使用习惯分析",
                                    style = MaterialTheme.typography.titleLarge
                                )
                            }
                            
                            items(habits, key = { "${it.type}:${it.pattern}" }) { habit ->
                                HabitItem(habit = habit)
                            }
                        }
                        
                        if (recommendations.isNotEmpty()) {
                            item {
                                Divider(modifier = Modifier.padding(vertical = 8.dp))
                                Text(
                                    text = "个性化推荐",
                                    style = MaterialTheme.typography.titleLarge
                                )
                            }
                            
                            items(recommendations, key = { "${it.type}:${it.itemId}" }) { recommendation ->
                                RecommendationItem(
                                    recommendation = recommendation,
                                    onNoteClick = { recommendation.itemId?.let { onNoteClick(it) } },
                                    onPersonClick = { recommendation.itemId?.let { onPersonClick(it) } },
                                    onReminderClick = onReminderClick
                                )
                            }
                        }
                    }
                }
            }
        }
    }
}

@Composable
fun HabitItem(habit: UserHabit) {
    Card(modifier = Modifier.fillMaxWidth()) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    text = getTypeLabel(habit.type),
                    style = MaterialTheme.typography.titleMedium,
                    color = MaterialTheme.colorScheme.primary
                )
                Text(
                    text = "置信度: ${(habit.confidence * 100).toInt()}%",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
            
            Text(
                text = habit.pattern,
                style = MaterialTheme.typography.bodyLarge
            )
            
            if (!habit.activeHours.isNullOrEmpty()) {
                Text(
                    text = "活跃时间段：${formatHours(habit.activeHours)}",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
            
            if (!habit.activeDays.isNullOrEmpty()) {
                Text(
                    text = "活跃日期：${formatDays(habit.activeDays)}",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
            
            if (habit.lastSeen != null) {
                Text(
                    text = "最后出现：${formatTime(habit.lastSeen)}",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
            
            if (!habit.metadata.isNullOrEmpty()) {
                Spacer(modifier = Modifier.height(4.dp))
                Divider()
                Spacer(modifier = Modifier.height(4.dp))
                Text(
                    text = "详细信息",
                    style = MaterialTheme.typography.labelSmall,
                    color = MaterialTheme.colorScheme.primary
                )
                habit.metadata.forEach { (key, value) ->
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween
                    ) {
                        Text(
                            text = "${getMetadataLabel(key)}:",
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant
                        )
                        Text(
                            text = value.toString(),
                            style = MaterialTheme.typography.bodySmall
                        )
                    }
                }
            }
        }
    }
}

@Composable
fun RecommendationItem(
    recommendation: PersonalizedRecommendation,
    onNoteClick: () -> Unit = {},
    onPersonClick: () -> Unit = {},
    onReminderClick: () -> Unit = {}
) {
    Card(
        onClick = {
            when (recommendation.type) {
                "note" -> onNoteClick()
                "person" -> onPersonClick()
                "reminder" -> onReminderClick()
            }
        },
        modifier = Modifier.fillMaxWidth()
    ) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    text = getRecTypeLabel(recommendation.type),
                    style = MaterialTheme.typography.labelMedium,
                    color = MaterialTheme.colorScheme.primary
                )
                recommendation.confidence?.let { confidence ->
                    Text(
                        text = "${(confidence * 100).toInt()}%",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
            }
            
            Text(
                text = recommendation.title,
                style = MaterialTheme.typography.titleSmall
            )
            
            recommendation.content?.let { content ->
                Text(
                    text = content,
                    style = MaterialTheme.typography.bodyMedium
                )
            }
            
            recommendation.reason?.let { reason ->
                Text(
                    text = reason,
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    fontStyle = androidx.compose.ui.text.font.FontStyle.Italic
                )
            }
        }
    }
}

private fun getTypeLabel(type: String): String {
    return when (type) {
        "work" -> "工作"
        "study" -> "学习"
        "social" -> "社交"
        "rest" -> "休息"
        "usage" -> "使用"
        else -> type
    }
}

private fun getRecTypeLabel(type: String): String {
    return when (type) {
        "note" -> "笔记"
        "person" -> "联系人"
        "reminder" -> "提醒"
        else -> type
    }
}

private fun formatHours(hours: List<Int>): String {
    return hours.map { "$it:00" }.joinToString("、")
}

private fun formatDays(days: List<Int>): String {
    val dayNames = listOf("周日", "周一", "周二", "周三", "周四", "周五", "周六")
    return days.map { dayNames.getOrNull(it) ?: "第${it}天" }.joinToString("、")
}

private fun formatTime(timeStr: String): String {
    return try {
        val instant = java.time.Instant.parse(timeStr)
        java.time.format.DateTimeFormatter.ofPattern("yyyy-MM-dd HH:mm")
            .withZone(java.time.ZoneId.systemDefault())
            .format(instant)
    } catch (e: Exception) {
        timeStr
    }
}

private fun getMetadataLabel(key: String): String {
    return when (key) {
        "avg_duration" -> "平均时长"
        "total_count" -> "总次数"
        "first_seen" -> "首次出现"
        "last_seen" -> "最后出现"
        "streak" -> "连续天数"
        "peak_hour" -> "高峰时段"
        "peak_day" -> "高峰日期"
        else -> key
    }
}

