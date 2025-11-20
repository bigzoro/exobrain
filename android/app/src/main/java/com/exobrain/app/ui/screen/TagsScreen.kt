package com.exobrain.app.ui.screen

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material.icons.filled.ColorLens
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.repository.Tag
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.ErrorState
import com.exobrain.app.ui.component.LoadingState
import com.exobrain.app.ui.component.StyledCard
import com.exobrain.app.ui.component.StyledTopAppBarDefaults
import com.exobrain.app.ui.viewmodel.TagsViewModel
import com.exobrain.app.ui.viewmodel.TagsUiState

@Composable
fun TagsScreen(
    onNavigateBack: () -> Unit,
    tagsViewModel: TagsViewModel = remember { TagsViewModel() }
) {
    val uiState by tagsViewModel.uiState.collectAsState()
    val tags by tagsViewModel.tags.collectAsState()
    val tagStats by tagsViewModel.tagStats.collectAsState()
    
    LaunchedEffect(Unit) {
        tagsViewModel.refresh()
    }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("标签管理") },
                navigationIcon = {
                    IconButton(onClick = onNavigateBack) {
                        Icon(Icons.Default.ArrowBack, contentDescription = "返回")
                    }
                },
                actions = {
                    IconButton(
                        onClick = { tagsViewModel.refresh() },
                        enabled = uiState !is TagsUiState.Loading
                    ) {
                        Icon(
                            Icons.Default.Refresh,
                            contentDescription = "刷新"
                        )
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
            // 统计信息
            tagStats?.let { stats ->
                StyledCard(modifier = Modifier.fillMaxWidth()) {
                    Column(
                        modifier = Modifier.padding(16.dp),
                        verticalArrangement = Arrangement.spacedBy(8.dp)
                    ) {
                        Text(
                            text = "标签统计",
                            style = MaterialTheme.typography.titleMedium
                        )
                        Text(
                            text = "共有 ${stats.totalTags} 个标签",
                            style = MaterialTheme.typography.bodyMedium,
                            color = MaterialTheme.colorScheme.onSurfaceVariant
                        )
                    }
                }
            }
            
            // 标签列表
            when (uiState) {
                is TagsUiState.Loading -> {
                    LoadingState(
                        message = "加载标签中...",
                        modifier = Modifier.fillMaxWidth()
                    )
                }
                is TagsUiState.Error -> {
                    ErrorState(
                        message = (uiState as TagsUiState.Error).message,
                        onRetry = { tagsViewModel.refresh() },
                        modifier = Modifier.fillMaxWidth()
                    )
                }
                is TagsUiState.Success -> {
                    if (tags.isEmpty()) {
                        EmptyState(
                            message = "暂无标签",
                            modifier = Modifier.fillMaxWidth()
                        )
                    } else {
                        LazyColumn(
                            verticalArrangement = Arrangement.spacedBy(8.dp)
                        ) {
                            items(tags, key = { it.name }) { tag ->
                                TagItem(
                                    tag = tag,
                                    onColorClick = { color ->
                                        tagsViewModel.setTagColor(tag.name, color)
                                    }
                                )
                            }
                        }
                    }
                }
                else -> {}
            }
        }
    }
}

@Composable
fun TagItem(
    tag: Tag,
    onColorClick: (String) -> Unit
) {
    var showColorPicker by remember { mutableStateOf(false) }
    
    StyledCard(
        modifier = Modifier.fillMaxWidth()
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(16.dp),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically
        ) {
            Row(
                modifier = Modifier.weight(1f),
                horizontalArrangement = Arrangement.spacedBy(12.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                // 标签颜色指示器
                val tagColor = tag.color?.let { parseColor(it) } ?: MaterialTheme.colorScheme.primary
                Box(
                    modifier = Modifier
                        .size(24.dp)
                        .background(
                            color = tagColor,
                            shape = CircleShape
                        )
                )
                
                Column {
                    Text(
                        text = tag.name,
                        style = MaterialTheme.typography.titleSmall
                    )
                    if (tag.count > 0) {
                        Text(
                            text = "使用 ${tag.count} 次",
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant
                        )
                    }
                }
            }
            
            IconButton(onClick = { showColorPicker = true }) {
                Icon(
                    Icons.Default.ColorLens,
                    contentDescription = "设置颜色",
                    tint = MaterialTheme.colorScheme.primary
                )
            }
        }
    }
    
    if (showColorPicker) {
        ColorPickerDialog(
            currentColor = tag.color,
            onColorSelected = { color ->
                onColorClick(color)
                showColorPicker = false
            },
            onDismiss = { showColorPicker = false }
        )
    }
}

@Composable
fun ColorPickerDialog(
    currentColor: String?,
    onColorSelected: (String) -> Unit,
    onDismiss: () -> Unit
) {
    val colors = listOf(
        "#FF6B6B", "#4ECDC4", "#45B7D1", "#FFA07A",
        "#98D8C8", "#F7DC6F", "#BB8FCE", "#85C1E2",
        "#F8B739", "#52BE80", "#5DADE2", "#EC7063"
    )
    
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text("选择颜色") },
        text = {
            Column(
                modifier = Modifier.fillMaxWidth(),
                verticalArrangement = Arrangement.spacedBy(8.dp)
            ) {
                Text(
                    text = "为标签选择一个颜色",
                    style = MaterialTheme.typography.bodyMedium
                )
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.spacedBy(8.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    colors.chunked(4).forEach { rowColors ->
                        Column(
                            verticalArrangement = Arrangement.spacedBy(8.dp)
                        ) {
                            rowColors.forEach { color ->
                                Box(
                                    modifier = Modifier
                                        .size(40.dp)
                                        .background(
                                            color = parseColor(color),
                                            shape = CircleShape
                                        )
                                        .clickable { onColorSelected(color) }
                                )
                            }
                        }
                    }
                }
            }
        },
        confirmButton = {
            TextButton(onClick = onDismiss) {
                Text("取消")
            }
        }
    )
}

fun parseColor(colorString: String, defaultColor: Color = Color(0xFF6AA1FF)): Color {
    return try {
        val color = android.graphics.Color.parseColor(colorString)
        Color(color)
    } catch (e: Exception) {
        defaultColor
    }
}

