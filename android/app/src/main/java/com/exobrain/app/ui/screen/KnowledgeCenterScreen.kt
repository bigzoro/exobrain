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
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.model.KnowledgeDailyResponse
import com.exobrain.app.data.model.KnowledgeItemResponse
import com.exobrain.app.data.model.KnowledgeSummaryResponse
import com.exobrain.app.data.repository.KnowledgeRepository
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.ErrorState
import com.exobrain.app.ui.component.LoadingState
import com.exobrain.app.ui.viewmodel.KnowledgeViewModel
import java.time.LocalDate
import java.time.format.DateTimeFormatter

@Composable
fun KnowledgeCenterScreen(
    onNavigateBack: () -> Unit,
    onItemClick: (Long, String) -> Unit = { _, _ -> },
    knowledgeViewModel: KnowledgeViewModel = remember {
        KnowledgeViewModel(KnowledgeRepository())
    }
) {
    var selectedTab by remember { mutableStateOf(0) } // 0: 每日知识, 1: 摘要列表, 2: 搜索
    var searchQuery by remember { mutableStateOf("") }
    var selectedDate by remember { mutableStateOf(LocalDate.now().format(DateTimeFormatter.ISO_LOCAL_DATE)) }
    
    val uiState by knowledgeViewModel.uiState.collectAsState()
    val dailyKnowledge by knowledgeViewModel.dailyKnowledge.collectAsState()
    val summaries by knowledgeViewModel.summaries.collectAsState()
    val searchResults by knowledgeViewModel.searchResults.collectAsState()
    
    LaunchedEffect(selectedTab) {
        when (selectedTab) {
            0 -> knowledgeViewModel.loadDailyKnowledge(selectedDate)
            1 -> knowledgeViewModel.loadSummaries()
        }
    }
    
    LaunchedEffect(selectedDate) {
        if (selectedTab == 0) {
            knowledgeViewModel.loadDailyKnowledge(selectedDate)
        }
    }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("知识中心") },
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
            // Tab选择
            TabRow(selectedTabIndex = selectedTab) {
                Tab(
                    selected = selectedTab == 0,
                    onClick = { selectedTab = 0 },
                    text = { Text("每日知识") }
                )
                Tab(
                    selected = selectedTab == 1,
                    onClick = { selectedTab = 1 },
                    text = { Text("摘要列表") }
                )
                Tab(
                    selected = selectedTab == 2,
                    onClick = { selectedTab = 2 },
                    text = { Text("搜索") }
                )
            }
            
            // 内容区域
            when (selectedTab) {
                0 -> {
                    // 每日知识
                    Column(
                        modifier = Modifier
                            .fillMaxSize()
                            .padding(16.dp),
                        verticalArrangement = Arrangement.spacedBy(16.dp)
                    ) {
                        // 日期选择
                        OutlinedTextField(
                            value = selectedDate,
                            onValueChange = { selectedDate = it },
                            label = { Text("选择日期") },
                            modifier = Modifier.fillMaxWidth(),
                            singleLine = true
                        )
                        
                        when (uiState) {
                            is com.exobrain.app.ui.viewmodel.KnowledgeUiState.Loading -> {
                                LoadingState(modifier = Modifier.weight(1f))
                            }
                            is com.exobrain.app.ui.viewmodel.KnowledgeUiState.Error -> {
                                ErrorState(
                                    message = (uiState as com.exobrain.app.ui.viewmodel.KnowledgeUiState.Error).message,
                                    onRetry = { knowledgeViewModel.loadDailyKnowledge(selectedDate) },
                                    modifier = Modifier.weight(1f)
                                )
                            }
                            is com.exobrain.app.ui.viewmodel.KnowledgeUiState.Success -> {
                                if (dailyKnowledge == null) {
                                    EmptyState(
                                        message = "暂无数据",
                                        modifier = Modifier.weight(1f)
                                    )
                                } else {
                                    LazyColumn(
                                        modifier = Modifier.weight(1f),
                                        verticalArrangement = Arrangement.spacedBy(16.dp)
                                    ) {
                                        item {
                                            Text(
                                                text = "日期: ${dailyKnowledge!!.date}",
                                                style = MaterialTheme.typography.titleMedium
                                            )
                                        }
                                        
                                        if (dailyKnowledge!!.summary != null) {
                                            item {
                                                Card(modifier = Modifier.fillMaxWidth()) {
                                                    Column(modifier = Modifier.padding(16.dp)) {
                                                        Text(
                                                            text = "摘要",
                                                            style = MaterialTheme.typography.titleSmall
                                                        )
                                                        Spacer(modifier = Modifier.height(8.dp))
                                                        Text(
                                                            text = dailyKnowledge!!.summary!!,
                                                            style = MaterialTheme.typography.bodyMedium
                                                        )
                                                    }
                                                }
                                            }
                                        }
                                        
                                        if (!dailyKnowledge!!.items.isNullOrEmpty()) {
                                            item {
                                                Text(
                                                    text = "相关项目 (${dailyKnowledge!!.items!!.size})",
                                                    style = MaterialTheme.typography.titleSmall
                                                )
                                            }
                                            items(dailyKnowledge!!.items!!, key = { it.id }) { item ->
                                                KnowledgeItemCard(
                                                    item = item,
                                                    onClick = { onItemClick(item.id, item.kind) }
                                                )
                                            }
                                        }
                                    }
                                }
                            }
                        }
                    }
                }
                1 -> {
                    // 摘要列表
                    when (uiState) {
                        is com.exobrain.app.ui.viewmodel.KnowledgeUiState.Loading -> {
                            LoadingState(
                                modifier = Modifier
                                    .fillMaxSize()
                                    .padding(padding)
                            )
                        }
                        is com.exobrain.app.ui.viewmodel.KnowledgeUiState.Error -> {
                            val errorState = uiState as com.exobrain.app.ui.viewmodel.KnowledgeUiState.Error // Fix smart cast
                            ErrorState(
                                message = errorState.message,
                                onRetry = { knowledgeViewModel.loadSummaries() },
                                modifier = Modifier
                                    .fillMaxSize()
                                    .padding(padding)
                            )
                        }
                        is com.exobrain.app.ui.viewmodel.KnowledgeUiState.Success -> {
                            if (summaries.isEmpty()) {
                                EmptyState(
                                    message = "暂无摘要",
                                    modifier = Modifier
                                        .fillMaxSize()
                                        .padding(padding)
                                )
                            } else {
                                LazyColumn(
                                    modifier = Modifier
                                        .fillMaxSize()
                                        .padding(padding),
                                    contentPadding = PaddingValues(16.dp),
                                    verticalArrangement = Arrangement.spacedBy(12.dp)
                                ) {
                                    items(summaries, key = { it.id }) { summary ->
                                        KnowledgeSummaryCard(
                                            summary = summary,
                                            onClick = {
                                                selectedTab = 0
                                                // 从 start 字段提取日期 (YYYY-MM-DD)
                                                selectedDate = summary.start.split("T").firstOrNull() ?: summary.start
                                            }
                                        )
                                    }
                                }
                            }
                        }
                    }
                }
                2 -> {
                    // 搜索
                    Column(
                        modifier = Modifier
                            .fillMaxSize()
                            .padding(16.dp),
                        verticalArrangement = Arrangement.spacedBy(16.dp)
                    ) {
                        OutlinedTextField(
                            value = searchQuery,
                            onValueChange = { 
                                searchQuery = it
                                if (it.isNotBlank()) {
                                    knowledgeViewModel.searchKnowledge(it)
                                }
                            },
                            label = { Text("搜索知识") },
                            modifier = Modifier.fillMaxWidth(),
                            leadingIcon = {
                                Icon(Icons.Default.Search, contentDescription = null)
                            },
                            singleLine = true
                        )
                        
                        when (uiState) {
                            is com.exobrain.app.ui.viewmodel.KnowledgeUiState.Loading -> {
                                LoadingState(modifier = Modifier.weight(1f))
                            }
                            is com.exobrain.app.ui.viewmodel.KnowledgeUiState.Error -> {
                                ErrorState(
                                    message = (uiState as com.exobrain.app.ui.viewmodel.KnowledgeUiState.Error).message,
                                    onRetry = { knowledgeViewModel.searchKnowledge(searchQuery) },
                                    modifier = Modifier.weight(1f)
                                )
                            }
                            is com.exobrain.app.ui.viewmodel.KnowledgeUiState.Success -> {
                                if (searchResults.isEmpty() && searchQuery.isNotBlank()) {
                                    EmptyState(
                                        message = "未找到相关结果",
                                        modifier = Modifier.weight(1f)
                                    )
                                } else if (searchQuery.isBlank()) {
                                    EmptyState(
                                        message = "输入关键词开始搜索",
                                        modifier = Modifier.weight(1f)
                                    )
                                } else {
                                    LazyColumn(
                                        modifier = Modifier.weight(1f),
                                        verticalArrangement = Arrangement.spacedBy(12.dp)
                                    ) {
                                        items(searchResults, key = { it.id }) { item ->
                                            KnowledgeItemCard(
                                                item = item,
                                                onClick = { onItemClick(item.id, item.kind) }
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
    }
}

@Composable
fun KnowledgeItemCard(
    item: KnowledgeItemResponse,
    onClick: () -> Unit
) {
    Card(
        onClick = onClick,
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
                    text = item.title,
                    style = MaterialTheme.typography.titleMedium
                )
                Surface(
                    shape = MaterialTheme.shapes.small,
                    color = MaterialTheme.colorScheme.surfaceVariant
                ) {
                    Text(
                        text = item.kind,
                        modifier = Modifier.padding(horizontal = 8.dp, vertical = 4.dp),
                        style = MaterialTheme.typography.labelSmall
                    )
                }
            }
            if (item.text.isNotBlank()) {
                Text(
                    text = item.text.take(150) + if (item.text.length > 150) "..." else "",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
        }
    }
}

@Composable
fun KnowledgeSummaryCard(
    summary: KnowledgeSummaryResponse,
    onClick: () -> Unit
) {
    Card(
        onClick = onClick,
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
                    text = summary.title, // 使用 title 字段，它包含日期信息
                    style = MaterialTheme.typography.titleMedium
                )
                Text(
                    text = summary.period.uppercase(),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
            if (summary.summary != null && summary.summary.isNotBlank()) {
                Text(
                    text = summary.summary,
                    style = MaterialTheme.typography.bodyMedium
                )
            }
        }
    }
}

