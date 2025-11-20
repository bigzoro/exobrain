package com.exobrain.app.ui.component

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.FilterList
import androidx.compose.material.icons.filled.Lightbulb
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material.icons.filled.Warning
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.model.ActiveSuggestion
import com.exobrain.app.data.repository.SuggestionsRepository
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.ErrorState
import com.exobrain.app.ui.component.LoadingState
import com.exobrain.app.ui.component.StyledCard
import com.exobrain.app.ui.viewmodel.SuggestionsViewModel

@Composable
fun ActiveSuggestions(
    onNavigateToReminders: () -> Unit = {},
    onNavigateToNotes: () -> Unit = {},
    onNavigateToPromises: () -> Unit = {},
    onNavigateToPeople: () -> Unit = {},
    onNavigateToKnowledge: () -> Unit = {},
    onNavigateToDashboard: () -> Unit = {},
    suggestionsViewModel: SuggestionsViewModel = remember {
        SuggestionsViewModel(SuggestionsRepository())
    }
) {
    val uiState by suggestionsViewModel.uiState.collectAsState()
    val regularSuggestions by suggestionsViewModel.suggestions.collectAsState()
    val contextualSuggestionsList by suggestionsViewModel.contextualSuggestions.collectAsState()
    val dismissedIds by suggestionsViewModel.dismissedIds.collectAsState()
    
    var showFilter by remember { mutableStateOf(false) }
    var filterType by remember { mutableStateOf("all") }
    var filterPriority by remember { mutableStateOf("all") }
    var useContextualSuggestions by remember { mutableStateOf(true) }
    
    // 根据设置选择使用哪个建议列表
    val suggestions = remember(useContextualSuggestions, regularSuggestions, contextualSuggestionsList) {
        if (useContextualSuggestions) {
            // 将 ContextualSuggestion 转换为 ActiveSuggestion
            contextualSuggestionsList.map { contextual ->
                ActiveSuggestion(
                    id = contextual.id,
                    type = contextual.type,
                    title = contextual.title,
                    content = contextual.content,
                    priority = contextual.priority,
                    expiresAt = contextual.expiresAt,
                    actionData = contextual.actionData,
                    context = contextual.metadata,
                    createdAt = java.time.Instant.now().toString(), // 使用当前时间
                    action = null
                )
            }
        } else {
            regularSuggestions
        }
    }
    
    LaunchedEffect(useContextualSuggestions) {
        if (useContextualSuggestions) {
            suggestionsViewModel.loadContextualSuggestions()
        } else {
            suggestionsViewModel.loadSuggestions()
        }
    }
    
    // 筛选后的建议
    val filteredSuggestions = remember(suggestions, dismissedIds, filterType, filterPriority) {
        suggestions
            .filter { it.id == null || !dismissedIds.contains(it.id.toString()) }
            .filter { if (filterType == "all") true else it.type == filterType }
            .filter {
                when (filterPriority) {
                    "high" -> it.priority >= 8
                    "medium" -> it.priority >= 5 && it.priority < 8
                    "low" -> it.priority < 5
                    else -> true
                }
            }
    }
    
    StyledCard(modifier = Modifier.fillMaxWidth()) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            // 标题栏
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    text = "智能建议",
                    style = MaterialTheme.typography.titleMedium
                )
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    IconButton(
                        onClick = { showFilter = !showFilter },
                        modifier = Modifier.size(40.dp)
                    ) {
                        Icon(
                            Icons.Default.FilterList,
                            contentDescription = "筛选",
                            modifier = Modifier.size(20.dp)
                        )
                    }
                    IconButton(
                        onClick = { 
                            if (useContextualSuggestions) {
                                suggestionsViewModel.loadContextualSuggestions()
                            } else {
                                suggestionsViewModel.loadSuggestions()
                            }
                        },
                        modifier = Modifier.size(40.dp),
                        enabled = uiState !is com.exobrain.app.ui.viewmodel.SuggestionsUiState.Loading
                    ) {
                        if (uiState is com.exobrain.app.ui.viewmodel.SuggestionsUiState.Loading) {
                            CircularProgressIndicator(
                                modifier = Modifier.size(20.dp),
                                strokeWidth = 2.dp
                            )
                        } else {
                            Icon(
                                Icons.Default.Refresh,
                                contentDescription = "刷新",
                                modifier = Modifier.size(20.dp)
                            )
                        }
                    }
                }
            }
            
            // 筛选栏
            if (showFilter) {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    var typeExpanded by remember { mutableStateOf(false) }
                    ExposedDropdownMenuBox(
                        expanded = typeExpanded,
                        onExpandedChange = { typeExpanded = !typeExpanded },
                        modifier = Modifier.weight(1f)
                    ) {
                        OutlinedTextField(
                            value = when (filterType) {
                                "all" -> "全部类型"
                                "reminder" -> "提醒"
                                "note" -> "笔记"
                                "context" -> "上下文"
                                "prediction" -> "预测"
                                "recommend" -> "推荐"
                                "insight" -> "洞察"
                                else -> filterType
                            },
                            onValueChange = {},
                            readOnly = true,
                            label = { Text("类型") },
                            trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(expanded = typeExpanded) },
                            modifier = Modifier.menuAnchor().fillMaxWidth()
                        )
                        ExposedDropdownMenu(
                            expanded = typeExpanded,
                            onDismissRequest = { typeExpanded = false }
                        ) {
                            listOf("all", "reminder", "note", "context", "prediction", "recommend", "insight").forEach { type ->
                                DropdownMenuItem(
                                    text = {
                                        Text(
                                            when (type) {
                                                "all" -> "全部类型"
                                                "reminder" -> "提醒"
                                                "note" -> "笔记"
                                                "context" -> "上下文"
                                                "prediction" -> "预测"
                                                "recommend" -> "推荐"
                                                "insight" -> "洞察"
                                                else -> type
                                            }
                                        )
                                    },
                                    onClick = {
                                        filterType = type
                                        typeExpanded = false
                                    }
                                )
                            }
                        }
                    }
                    
                    var priorityExpanded by remember { mutableStateOf(false) }
                    ExposedDropdownMenuBox(
                        expanded = priorityExpanded,
                        onExpandedChange = { priorityExpanded = !priorityExpanded },
                        modifier = Modifier.weight(1f)
                    ) {
                        OutlinedTextField(
                            value = when (filterPriority) {
                                "all" -> "全部优先级"
                                "high" -> "高优先级 (8-10)"
                                "medium" -> "中优先级 (5-7)"
                                "low" -> "低优先级 (1-4)"
                                else -> filterPriority
                            },
                            onValueChange = {},
                            readOnly = true,
                            label = { Text("优先级") },
                            trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(expanded = priorityExpanded) },
                            modifier = Modifier.menuAnchor().fillMaxWidth()
                        )
                        ExposedDropdownMenu(
                            expanded = priorityExpanded,
                            onDismissRequest = { priorityExpanded = false }
                        ) {
                            listOf("all", "high", "medium", "low").forEach { priority ->
                                DropdownMenuItem(
                                    text = {
                                        Text(
                                            when (priority) {
                                                "all" -> "全部优先级"
                                                "high" -> "高优先级 (8-10)"
                                                "medium" -> "中优先级 (5-7)"
                                                "low" -> "低优先级 (1-4)"
                                                else -> priority
                                            }
                                        )
                                    },
                                    onClick = {
                                        filterPriority = priority
                                        priorityExpanded = false
                                    }
                                )
                            }
                        }
                    }
                    
                    TextButton(onClick = {
                        filterType = "all"
                        filterPriority = "all"
                    }) {
                        Text("清除")
                    }
                }
            }
            
            // 建议列表
            when (uiState) {
                is com.exobrain.app.ui.viewmodel.SuggestionsUiState.Loading -> {
                    LoadingState(
                        message = "加载建议中...",
                        modifier = Modifier
                            .fillMaxWidth()
                            .height(120.dp)
                    )
                }
                is com.exobrain.app.ui.viewmodel.SuggestionsUiState.Error -> {
                    ErrorState(
                        message = (uiState as com.exobrain.app.ui.viewmodel.SuggestionsUiState.Error).message,
                        onRetry = { suggestionsViewModel.loadSuggestions() },
                        modifier = Modifier
                            .fillMaxWidth()
                            .height(200.dp)
                    )
                }
                is com.exobrain.app.ui.viewmodel.SuggestionsUiState.Success -> {
                    if (filteredSuggestions.isEmpty()) {
                        EmptyState(
                            message = if (suggestions.isEmpty()) {
                                "暂无建议\n系统会根据您的使用情况生成个性化建议"
                            } else {
                                "没有符合条件的建议\n尝试调整筛选条件"
                            },
                            icon = Icons.Default.Lightbulb,
                            modifier = Modifier
                                .fillMaxWidth()
                                .height(200.dp)
                        )
                    } else {
                        filteredSuggestions.forEach { suggestion ->
                            SuggestionItem(
                                suggestion = suggestion,
                                onDismiss = {
                                    suggestion.id?.let { suggestionsViewModel.dismissSuggestion(it.toString()) }
                                },
                                onAction = { actionType ->
                                    executeAction(
                                        action = actionType,
                                        actionData = suggestion.actionData,
                                        onNavigateToReminders = onNavigateToReminders,
                                        onNavigateToNotes = onNavigateToNotes,
                                        onNavigateToPromises = onNavigateToPromises,
                                        onNavigateToPeople = onNavigateToPeople,
                                        onNavigateToKnowledge = onNavigateToKnowledge,
                                        onNavigateToDashboard = onNavigateToDashboard
                                    )
                                }
                            )
                        }
                    }
                }
            }
        }
    }
}

@Composable
fun SuggestionItem(
    suggestion: ActiveSuggestion,
    onDismiss: () -> Unit,
    onAction: (String) -> Unit
) {
    Card(
        modifier = Modifier.fillMaxWidth(),
        shape = androidx.compose.foundation.shape.RoundedCornerShape(16.dp),
        elevation = CardDefaults.cardElevation(defaultElevation = 2.dp),
        colors = CardDefaults.cardColors(
            containerColor = when {
                suggestion.priority >= 8 -> MaterialTheme.colorScheme.errorContainer
                suggestion.priority >= 5 -> MaterialTheme.colorScheme.tertiaryContainer
                else -> MaterialTheme.colorScheme.surfaceVariant
            }
        )
    ) {
        Column(
            modifier = Modifier.padding(12.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            // 头部
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                FilterChip(
                    selected = false,
                    onClick = { },
                    label = { Text(getTypeLabel(suggestion.type), style = MaterialTheme.typography.labelSmall) }
                )
                Row(
                    horizontalArrangement = Arrangement.spacedBy(4.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Text(
                        text = "⭐".repeat(suggestion.priority.coerceAtMost(10)),
                        style = MaterialTheme.typography.bodySmall
                    )
                    if (suggestion.id != null) {
                        IconButton(
                            onClick = onDismiss,
                            modifier = Modifier.size(24.dp)
                        ) {
                            Icon(
                                Icons.Default.Close,
                                contentDescription = "忽略",
                                modifier = Modifier.size(16.dp)
                            )
                        }
                    }
                }
            }
            
            // 标题和内容
            Text(
                text = suggestion.title,
                style = MaterialTheme.typography.titleSmall
            )
            Text(
                text = suggestion.content,
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )
            
            // 操作按钮
            if (suggestion.action != null) {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    val actionButtonLabel = getActionButtonLabel(suggestion.action)
                    if (actionButtonLabel != null) {
                        Button(
                            onClick = { onAction(suggestion.action!!) },
                            modifier = Modifier.weight(1f)
                        ) {
                            Text(actionButtonLabel, style = MaterialTheme.typography.labelSmall)
                        }
                    }
                }
            }
        }
    }
}

private fun getTypeLabel(type: String): String {
    return when (type) {
        "reminder" -> "提醒"
        "note" -> "笔记"
        "context" -> "上下文"
        "prediction" -> "预测"
        "recommend" -> "推荐"
        "insight" -> "洞察"
        else -> type
    }
}

private fun getActionButtonLabel(action: String?): String? {
    if (action == null) return null
    return when (action) {
        "view_reminders" -> "查看提醒"
        "view_promises" -> "查看承诺"
        "create_daily_summary" -> "创建总结"
        "view_today" -> "查看今日"
        "view_week_plan" -> "查看周计划"
        "view_people" -> "查看联系人"
        "view_notes" -> "查看笔记"
        "create_reminder_from_note" -> "创建提醒"
        "view_meeting_prep" -> "查看会议准备"
        "view_pattern" -> "查看模式"
        "create_predicted_reminder" -> "创建预测提醒"
        "view_weekly_summary" -> "查看周报"
        "view_weekend_plan" -> "查看周末计划"
        else -> null
    }
}

private fun executeAction(
    action: String,
    actionData: Map<String, Any>?,
    onNavigateToReminders: () -> Unit,
    onNavigateToNotes: () -> Unit,
    onNavigateToPromises: () -> Unit,
    onNavigateToPeople: () -> Unit,
    onNavigateToKnowledge: () -> Unit,
    onNavigateToDashboard: () -> Unit
) {
    when (action) {
        "view_reminders" -> onNavigateToReminders()
        "view_promises" -> onNavigateToPromises()
        "create_daily_summary" -> onNavigateToKnowledge()
        "view_today" -> onNavigateToDashboard()
        "view_people" -> onNavigateToPeople()
        "create_reminder_from_note" -> {
            actionData?.get("note_id")?.let {
                // 可以跳转到笔记详情
                onNavigateToNotes()
            }
        }
        "view_meeting_prep" -> {
            actionData?.get("reminder_id")?.let {
                onNavigateToReminders()
            }
        }
    }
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

