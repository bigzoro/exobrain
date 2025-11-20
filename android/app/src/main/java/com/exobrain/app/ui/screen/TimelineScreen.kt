package com.exobrain.app.ui.screen

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material.icons.filled.Search
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.model.TimelineItem
import com.exobrain.app.data.repository.TimelineRepository
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.ErrorState
import com.exobrain.app.ui.component.LoadingState
import com.exobrain.app.ui.viewmodel.TimelineViewModel
import java.time.LocalDate
import java.time.format.DateTimeFormatter

@Composable
fun TimelineScreen(
    onNavigateBack: () -> Unit,
    onNoteClick: (Long) -> Unit = {},
    onReminderClick: (Long) -> Unit = {},
    timelineViewModel: TimelineViewModel = remember {
        TimelineViewModel(TimelineRepository())
    }
) {
    var startDate by remember { mutableStateOf(getDefaultStartDate()) }
    var endDate by remember { mutableStateOf(getDefaultEndDate()) }
    var searchQuery by remember { mutableStateOf("") }
    var selectedType by remember { mutableStateOf("both") }
    
    val uiState by timelineViewModel.uiState.collectAsState()
    val groupedItems by timelineViewModel.groupedItems.collectAsState()
    
    LaunchedEffect(startDate, endDate, searchQuery, selectedType) {
        val types = if (selectedType == "both") null else selectedType
        timelineViewModel.loadTimeline(
            start = startDate,
            end = endDate,
            query = if (searchQuery.isNotBlank()) searchQuery else null,
            types = types
        )
    }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("时间线") },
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
            // 筛选控件
            Card(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(16.dp)
            ) {
                Column(
                    modifier = Modifier.padding(16.dp),
                    verticalArrangement = Arrangement.spacedBy(12.dp)
                ) {
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.spacedBy(8.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        OutlinedTextField(
                            value = startDate,
                            onValueChange = { startDate = it },
                            label = { Text("开始日期") },
                            modifier = Modifier.weight(1f),
                            singleLine = true
                        )
                        Text("—")
                        OutlinedTextField(
                            value = endDate,
                            onValueChange = { endDate = it },
                            label = { Text("结束日期") },
                            modifier = Modifier.weight(1f),
                            singleLine = true
                        )
                    }
                    
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.spacedBy(8.dp)
                    ) {
                        OutlinedTextField(
                            value = searchQuery,
                            onValueChange = { searchQuery = it },
                            label = { Text("关键词（可选）") },
                            modifier = Modifier.weight(1f),
                            leadingIcon = {
                                Icon(Icons.Default.Search, contentDescription = null)
                            },
                            singleLine = true
                        )
                        
                        var expanded by remember { mutableStateOf(false) }
                        ExposedDropdownMenuBox(
                            expanded = expanded,
                            onExpandedChange = { expanded = !expanded }
                        ) {
                            OutlinedTextField(
                                value = when (selectedType) {
                                    "both" -> "笔记 + 提醒"
                                    "note" -> "仅笔记"
                                    "reminder" -> "仅提醒"
                                    else -> "笔记 + 提醒"
                                },
                                onValueChange = {},
                                readOnly = true,
                                label = { Text("类型") },
                                trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(expanded = expanded) },
                                modifier = Modifier.menuAnchor()
                            )
                            ExposedDropdownMenu(
                                expanded = expanded,
                                onDismissRequest = { expanded = false }
                            ) {
                                DropdownMenuItem(
                                    text = { Text("笔记 + 提醒") },
                                    onClick = {
                                        selectedType = "both"
                                        expanded = false
                                    }
                                )
                                DropdownMenuItem(
                                    text = { Text("仅笔记") },
                                    onClick = {
                                        selectedType = "note"
                                        expanded = false
                                    }
                                )
                                DropdownMenuItem(
                                    text = { Text("仅提醒") },
                                    onClick = {
                                        selectedType = "reminder"
                                        expanded = false
                                    }
                                )
                            }
                        }
                    }
                }
            }
            
            // 时间线内容
            when (uiState) {
                is com.exobrain.app.ui.viewmodel.TimelineUiState.Loading -> {
                    LoadingState(
                        modifier = Modifier
                            .fillMaxSize()
                            .weight(1f)
                    )
                }
                is com.exobrain.app.ui.viewmodel.TimelineUiState.Error -> {
                    ErrorState(
                        message = (uiState as com.exobrain.app.ui.viewmodel.TimelineUiState.Error).message,
                        onRetry = {
                            val types = if (selectedType == "both") null else selectedType
                            timelineViewModel.loadTimeline(startDate, endDate, searchQuery, types)
                        },
                        modifier = Modifier
                            .fillMaxSize()
                            .weight(1f)
                    )
                }
                is com.exobrain.app.ui.viewmodel.TimelineUiState.Success -> {
                    if (groupedItems.isEmpty()) {
                        EmptyState(
                            message = "暂无数据",
                            modifier = Modifier
                                .fillMaxSize()
                                .weight(1f)
                        )
                    } else {
                        LazyColumn(
                            modifier = Modifier
                                .fillMaxSize()
                                .weight(1f),
                            contentPadding = PaddingValues(horizontal = 16.dp, vertical = 8.dp),
                            verticalArrangement = Arrangement.spacedBy(16.dp)
                        ) {
                            groupedItems.forEach { group ->
                                item {
                                    TimelineDateHeader(date = group.date, count = group.items.size)
                                }
                                items(group.items, key = { "${it.type}:${it.id}:${it.`when`}" }) { item ->
                                    TimelineEventItem(
                                        item = item,
                                        onNoteClick = { if (item.type == "note") onNoteClick(item.id) },
                                        onReminderClick = { if (item.type == "reminder") onReminderClick(item.id) }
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

@Composable
fun TimelineDateHeader(
    date: String,
    count: Int
) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .padding(vertical = 8.dp),
        horizontalArrangement = Arrangement.SpaceBetween,
        verticalAlignment = Alignment.CenterVertically
    ) {
        Text(
            text = date,
            style = MaterialTheme.typography.titleMedium
        )
        Surface(
            shape = MaterialTheme.shapes.small,
            color = MaterialTheme.colorScheme.surfaceVariant
        ) {
            Text(
                text = "$count 条",
                modifier = Modifier.padding(horizontal = 8.dp, vertical = 4.dp),
                style = MaterialTheme.typography.labelSmall
            )
        }
    }
}

@Composable
fun TimelineEventItem(
    item: TimelineItem,
    onNoteClick: () -> Unit = {},
    onReminderClick: () -> Unit = {}
) {
    Card(
        onClick = {
            when (item.type) {
                "note" -> onNoteClick()
                "reminder" -> onReminderClick()
            }
        },
        modifier = Modifier.fillMaxWidth()
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(16.dp),
            horizontalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            // 类型标签
            Surface(
                shape = MaterialTheme.shapes.small,
                color = when (item.type) {
                    "note" -> MaterialTheme.colorScheme.primaryContainer
                    "reminder" -> MaterialTheme.colorScheme.secondaryContainer
                    else -> MaterialTheme.colorScheme.surfaceVariant
                }
            ) {
                Text(
                    text = when (item.type) {
                        "note" -> "笔记"
                        "reminder" -> "提醒"
                        else -> item.type
                    },
                    modifier = Modifier.padding(horizontal = 8.dp, vertical = 4.dp),
                    style = MaterialTheme.typography.labelSmall
                )
            }
            
            Column(
                modifier = Modifier.weight(1f),
                verticalArrangement = Arrangement.spacedBy(4.dp)
            ) {
                Text(
                    text = item.title,
                    style = MaterialTheme.typography.bodyLarge
                )
                if (item.snippet.isNotEmpty()) {
                    Text(
                        text = item.snippet,
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
                Text(
                    text = formatTime(item.`when`),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
        }
    }
}

private fun getDefaultStartDate(): String {
    val date = LocalDate.now().minusDays(7)
    return date.format(DateTimeFormatter.ISO_LOCAL_DATE)
}

private fun getDefaultEndDate(): String {
    val date = LocalDate.now().plusDays(7)
    return date.format(DateTimeFormatter.ISO_LOCAL_DATE)
}

private fun formatTime(timestamp: String): String {
    return try {
        if (timestamp.contains("T")) {
            timestamp.replace("T", " ").substring(0, 16)
        } else {
            timestamp
        }
    } catch (e: Exception) {
        timestamp
    }
}

