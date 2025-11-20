package com.exobrain.app.ui.screen

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.History
import androidx.compose.material.icons.filled.Mic
import androidx.compose.material.icons.filled.Search
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.interaction.collectIsFocusedAsState
import androidx.compose.material3.ExposedDropdownMenuBox
import androidx.compose.material3.ExposedDropdownMenuDefaults
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.model.Note
import com.exobrain.app.data.model.Person
import com.exobrain.app.data.model.Reminder
import com.exobrain.app.data.repository.SearchRepository
import com.exobrain.app.ui.component.ErrorState
import com.exobrain.app.ui.viewmodel.SearchViewModel
import com.exobrain.app.util.SpeechRecognizerUtil
import android.Manifest
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts

@Composable
fun SearchScreen(
    onNavigateBack: () -> Unit,
    onNoteClick: (Long) -> Unit = {},
    onReminderClick: (Long) -> Unit = {},
    onPersonClick: (Long) -> Unit = {},
    viewModel: SearchViewModel? = null
) {
    val context = LocalContext.current
    val viewModel = viewModel ?: remember {
        SearchViewModel(SearchRepository(), context)
    }
    var searchQuery by remember { mutableStateOf("") }
    var showAdvancedSearch by remember { mutableStateOf(false) }
    var isListening by remember { mutableStateOf(false) }
    val uiState by viewModel.uiState.collectAsState()
    val searchResults by viewModel.searchResults.collectAsState()
    val searchHistory by viewModel.searchHistory.collectAsState()
    val searchSuggestions by viewModel.searchSuggestions.collectAsState()
    var showSuggestions by remember { mutableStateOf(false) }
    
    val speechRecognizer = remember { SpeechRecognizerUtil(context) }
    
    // 执行语音识别的函数
    val performVoiceRecognition: () -> Unit = remember {
        {
            if (speechRecognizer.isAvailable()) {
                isListening = true
                speechRecognizer.startListening(
                    onResult = { result ->
                        searchQuery = result
                        viewModel.searchImmediate(result)
                        isListening = false
                    },
                    onError = { error ->
                        isListening = false
                    }
                )
            }
        }
    }
    
    // 请求麦克风权限
    val requestPermissionLauncher = rememberLauncherForActivityResult(
        contract = ActivityResultContracts.RequestPermission()
    ) { isGranted ->
        if (isGranted) {
            performVoiceRecognition()
        }
    }
    
    // 启动语音搜索
    fun startVoiceSearch() {
        if (!speechRecognizer.hasPermission()) {
            requestPermissionLauncher.launch(Manifest.permission.RECORD_AUDIO)
            return
        }
        
        performVoiceRecognition()
    }
    
    LaunchedEffect(searchQuery, showAdvancedSearch) {
        if (searchQuery.isNotBlank() && !showAdvancedSearch) {
            // 更新搜索建议
            viewModel.updateSuggestions(searchQuery)
            showSuggestions = true
            // 执行搜索（带防抖，已在ViewModel中实现）
            viewModel.search(searchQuery)
        } else if (searchQuery.isBlank()) {
            viewModel.clearSearch()
            showSuggestions = false
        }
    }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("搜索") },
                navigationIcon = {
                    IconButton(onClick = onNavigateBack) {
                        Icon(Icons.Default.ArrowBack, contentDescription = "返回")
                    }
                },
                actions = {
                    IconButton(onClick = { showAdvancedSearch = !showAdvancedSearch }) {
                        Icon(
                            if (showAdvancedSearch) Icons.Default.Close else Icons.Default.Search,
                            contentDescription = if (showAdvancedSearch) "关闭高级搜索" else "高级搜索"
                        )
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
            // 高级搜索面板
            if (showAdvancedSearch) {
                AdvancedSearchPanel(
                    onSearch = { query, type, startDate, endDate, tags ->
                        viewModel.searchAdvanced(query, type, startDate, endDate, tags)
                        showAdvancedSearch = false
                    },
                    onCancel = { showAdvancedSearch = false }
                )
            }
            
            // 搜索框
            val interactionSource = remember { MutableInteractionSource() }
            val isFocused by interactionSource.collectIsFocusedAsState()
            
            LaunchedEffect(isFocused) {
                if (isFocused) {
                    showSuggestions = searchQuery.isNotBlank() || searchSuggestions.isNotEmpty() || searchHistory.isNotEmpty()
                }
            }
            
            OutlinedTextField(
                value = searchQuery,
                onValueChange = { 
                    searchQuery = it
                    if (it.isNotBlank()) {
                        showSuggestions = true
                        viewModel.updateSuggestions(it)
                    } else {
                        showSuggestions = false
                    }
                },
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(16.dp),
                placeholder = { Text("搜索笔记、提醒、联系人...") },
                leadingIcon = {
                    Icon(Icons.Default.Search, contentDescription = com.exobrain.app.ui.component.AccessibilityHelper.SEARCH)
                },
                singleLine = true,
                interactionSource = interactionSource,
                trailingIcon = {
                    Row(horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                        IconButton(
                            onClick = { startVoiceSearch() },
                            enabled = !isListening
                        ) {
                            Icon(
                                Icons.Default.Mic,
                                contentDescription = "语音搜索",
                                tint = if (isListening) {
                                    MaterialTheme.colorScheme.error
                                } else {
                                    MaterialTheme.colorScheme.onSurfaceVariant
                                }
                            )
                        }
                        if (searchQuery.isNotBlank()) {
                            IconButton(onClick = { 
                                searchQuery = ""
                                showSuggestions = false
                            }) {
                                Icon(Icons.Default.Close, contentDescription = "清除")
                            }
                        }
                    }
                }
            )
            
            // 搜索建议
            if (showSuggestions && (searchSuggestions.isNotEmpty() || (searchQuery.isBlank() && searchHistory.isNotEmpty()))) {
                Card(
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(horizontal = 16.dp),
                    colors = CardDefaults.cardColors(
                        containerColor = MaterialTheme.colorScheme.surfaceVariant
                    )
                ) {
                    Column(
                        modifier = Modifier.padding(8.dp),
                        verticalArrangement = Arrangement.spacedBy(4.dp)
                    ) {
                        if (searchSuggestions.isNotEmpty()) {
                            Text(
                                text = "搜索建议",
                                style = MaterialTheme.typography.labelSmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                modifier = Modifier.padding(horizontal = 8.dp, vertical = 4.dp)
                            )
                            searchSuggestions.forEach { suggestion ->
                                SearchSuggestionItem(
                                    query = suggestion,
                                    onClick = {
                                        searchQuery = suggestion
                                        showSuggestions = false
                                        viewModel.searchImmediate(suggestion)
                                    }
                                )
                            }
                        } else if (searchQuery.isBlank() && searchHistory.isNotEmpty()) {
                            Row(
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .padding(horizontal = 8.dp, vertical = 4.dp),
                                horizontalArrangement = Arrangement.SpaceBetween,
                                verticalAlignment = Alignment.CenterVertically
                            ) {
                                Text(
                                    text = "搜索历史",
                                    style = MaterialTheme.typography.labelSmall,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant
                                )
                                TextButton(onClick = { viewModel.clearSearchHistory() }) {
                                    Text("清除全部", style = MaterialTheme.typography.labelSmall)
                                }
                            }
                            searchHistory.take(5).forEach { historyItem ->
                                SearchSuggestionItem(
                                    query = historyItem,
                                    onClick = {
                                        searchQuery = historyItem
                                        showSuggestions = false
                                        viewModel.searchImmediate(historyItem)
                                    },
                                    onDelete = {
                                        viewModel.removeSearchHistory(historyItem)
                                    }
                                )
                            }
                        }
                    }
                }
            }
            
            // 搜索结果
            when (uiState) {
                is com.exobrain.app.ui.viewmodel.SearchUiState.Idle -> {
                    // 显示搜索历史
                    if (searchHistory.isNotEmpty()) {
                        LazyColumn(
                            modifier = Modifier.weight(1f),
                            contentPadding = PaddingValues(horizontal = 16.dp, vertical = 8.dp),
                            verticalArrangement = Arrangement.spacedBy(8.dp)
                        ) {
                            item {
                                Row(
                                    modifier = Modifier.fillMaxWidth(),
                                    horizontalArrangement = Arrangement.SpaceBetween,
                                    verticalAlignment = Alignment.CenterVertically
                                ) {
                                    Text(
                                        text = "搜索历史",
                                        style = MaterialTheme.typography.titleMedium
                                    )
                                    TextButton(onClick = { viewModel.clearSearchHistory() }) {
                                        Text("清除全部")
                                    }
                                }
                            }
                            items(searchHistory, key = { it }) { historyItem ->
                                SearchHistoryItem(
                                    query = historyItem,
                                    onClick = {
                                        searchQuery = historyItem
                                        viewModel.searchImmediate(historyItem)
                                    },
                                    onDelete = {
                                        viewModel.removeSearchHistory(historyItem)
                                    }
                                )
                            }
                        }
                    } else {
                        Box(
                            modifier = Modifier
                                .fillMaxSize()
                                .weight(1f),
                            contentAlignment = Alignment.Center
                        ) {
                            Text(
                                text = "输入关键词开始搜索",
                                style = MaterialTheme.typography.bodyLarge,
                                color = MaterialTheme.colorScheme.onSurfaceVariant
                            )
                        }
                    }
                }
                is com.exobrain.app.ui.viewmodel.SearchUiState.Loading -> {
                    Box(
                        modifier = Modifier
                            .fillMaxSize()
                            .weight(1f),
                        contentAlignment = Alignment.Center
                    ) {
                        CircularProgressIndicator()
                    }
                }
                is com.exobrain.app.ui.viewmodel.SearchUiState.Error -> {
                    Box(
                        modifier = Modifier
                            .fillMaxSize()
                            .weight(1f),
                        contentAlignment = Alignment.Center
                    ) {
                        ErrorState(
                            message = (uiState as com.exobrain.app.ui.viewmodel.SearchUiState.Error).message,
                            onRetry = { viewModel.search(searchQuery) },
                            modifier = Modifier.padding(16.dp)
                        )
                    }
                }
                is com.exobrain.app.ui.viewmodel.SearchUiState.Success -> {
                    val results = searchResults
                    if (results == null || (
                        (results.notes.isNullOrEmpty()) &&
                        (results.reminders.isNullOrEmpty()) &&
                        (results.people.isNullOrEmpty())
                    )) {
                        Box(
                            modifier = Modifier
                                .fillMaxSize()
                                .weight(1f),
                            contentAlignment = Alignment.Center
                        ) {
                            Text("未找到相关结果")
                        }
                    } else {
                        LazyColumn(
                            modifier = Modifier.weight(1f),
                            contentPadding = PaddingValues(horizontal = 16.dp, vertical = 8.dp),
                            verticalArrangement = Arrangement.spacedBy(16.dp)
                        ) {
                            // 笔记结果
                            if (!results.notes.isNullOrEmpty()) {
                                item {
                                    Text(
                                        text = "笔记 (${results.notes.size})",
                                        style = MaterialTheme.typography.titleMedium,
                                        modifier = Modifier.padding(vertical = 8.dp)
                                    )
                                }
                                items(results.notes, key = { it.id }) { note ->
                                    SearchNoteItem(note = note, onClick = { onNoteClick(note.id) }, query = searchQuery)
                                }
                            }
                            
                            // 提醒结果
                            if (!results.reminders.isNullOrEmpty()) {
                                item {
                                    Text(
                                        text = "提醒 (${results.reminders.size})",
                                        style = MaterialTheme.typography.titleMedium,
                                        modifier = Modifier.padding(vertical = 8.dp)
                                    )
                                }
                                items(results.reminders, key = { it.id }) { reminder ->
                                    SearchReminderItem(
                                        reminder = reminder,
                                        onClick = { onReminderClick(reminder.id) },
                                        query = searchQuery
                                    )
                                }
                            }
                            
                            // 联系人结果
                            if (!results.people.isNullOrEmpty()) {
                                item {
                                    Text(
                                        text = "联系人 (${results.people.size})",
                                        style = MaterialTheme.typography.titleMedium,
                                        modifier = Modifier.padding(vertical = 8.dp)
                                    )
                                }
                                items(results.people, key = { it.id }) { person ->
                                    SearchPersonItem(
                                        person = person,
                                        onClick = { onPersonClick(person.id) },
                                        query = searchQuery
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
fun SearchNoteItem(
    note: Note,
    onClick: () -> Unit,
    query: String = ""
) {
    Card(
        onClick = onClick,
        modifier = Modifier.fillMaxWidth()
    ) {
        Column(
            modifier = Modifier.padding(12.dp)
        ) {
            HighlightedText(
                text = note.title,
                query = query,
                style = MaterialTheme.typography.titleSmall
            )
            if (note.raw.isNotBlank()) {
                Spacer(modifier = Modifier.height(4.dp))
                HighlightedText(
                    text = note.raw.take(100) + if (note.raw.length > 100) "..." else "",
                    query = query,
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
        }
    }
}

@Composable
fun HighlightedText(
    text: String,
    query: String,
    style: androidx.compose.ui.text.TextStyle,
    color: androidx.compose.ui.graphics.Color = androidx.compose.ui.graphics.Color.Unspecified
) {
    if (query.isBlank()) {
        Text(text = text, style = style, color = color)
        return
    }
    
    val colorScheme = MaterialTheme.colorScheme
    
    val annotatedText = remember(text, query, color, colorScheme) {
        val queryLower = query.lowercase()
        val textLower = text.lowercase()
        val parts = mutableListOf<Pair<String, Boolean>>()
        var lastIndex = 0
        
        var index = textLower.indexOf(queryLower, lastIndex)
        while (index != -1) {
            if (index > lastIndex) {
                parts.add(Pair(text.substring(lastIndex, index), false))
            }
            parts.add(Pair(text.substring(index, index + query.length), true))
            lastIndex = index + query.length
            index = textLower.indexOf(queryLower, lastIndex)
        }
        if (lastIndex < text.length) {
            parts.add(Pair(text.substring(lastIndex), false))
        }
        
        androidx.compose.ui.text.AnnotatedString.Builder().apply {
            parts.forEach { (part, isHighlighted) ->
                if (isHighlighted) {
                    pushStyle(
                        androidx.compose.ui.text.SpanStyle(
                            background = colorScheme.primaryContainer,
                            color = colorScheme.onPrimaryContainer
                        )
                    )
                    append(part)
                    pop()
                } else {
                    if (color != androidx.compose.ui.graphics.Color.Unspecified) {
                        pushStyle(
                            androidx.compose.ui.text.SpanStyle(
                                color = color
                            )
                        )
                        append(part)
                        pop()
                    } else {
                        append(part)
                    }
                }
            }
        }.toAnnotatedString()
    }
    
    Text(
        text = annotatedText,
        style = style
    )
}

@Composable
fun SearchReminderItem(
    reminder: Reminder,
    onClick: () -> Unit,
    query: String = ""
) {
    Card(
        onClick = onClick,
        modifier = Modifier.fillMaxWidth()
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(12.dp),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically
        ) {
            Column(modifier = Modifier.weight(1f)) {
                HighlightedText(
                    text = reminder.text,
                    query = query,
                    style = MaterialTheme.typography.titleSmall
                )
                if (reminder.whenAt != null) {
                    Spacer(modifier = Modifier.height(4.dp))
                    Text(
                        text = reminder.whenAt ?: "",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
            }
            FilterChip(
                selected = false,
                onClick = { },
                label = { Text(reminder.status, style = MaterialTheme.typography.labelSmall) }
            )
        }
    }
}

@Composable
fun SearchPersonItem(
    person: Person,
    onClick: () -> Unit,
    query: String = ""
) {
    Card(
        onClick = onClick,
        modifier = Modifier.fillMaxWidth()
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(12.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            HighlightedText(
                text = person.name,
                query = query,
                style = MaterialTheme.typography.titleSmall
            )
            if (person.birthday != null) {
                Spacer(modifier = Modifier.width(8.dp))
                Text(
                    text = "• ${person.birthday}",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
        }
    }
}

@Composable
fun SearchHistoryItem(
    query: String,
    onClick: () -> Unit,
    onDelete: () -> Unit
) {
    Card(
        onClick = onClick,
        modifier = Modifier.fillMaxWidth()
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(12.dp),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically
        ) {
            Row(
                modifier = Modifier.weight(1f),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Icon(
                    imageVector = Icons.Default.History,
                    contentDescription = com.exobrain.app.ui.component.AccessibilityHelper.SEARCH,
                    modifier = Modifier.padding(end = 8.dp),
                    tint = MaterialTheme.colorScheme.onSurfaceVariant
                )
                Text(
                    text = query,
                    style = MaterialTheme.typography.bodyMedium
                )
            }
            IconButton(
                onClick = onDelete,
                modifier = Modifier.size(24.dp)
            ) {
                Icon(
                    imageVector = Icons.Default.Close,
                    contentDescription = "删除",
                    modifier = Modifier.size(16.dp)
                )
            }
        }
    }
}

@Composable
fun AdvancedSearchPanel(
    onSearch: (String?, String?, String?, String?, List<String>?) -> Unit,
    onCancel: () -> Unit
) {
    var query by remember { mutableStateOf("") }
    var selectedType by remember { mutableStateOf<String?>(null) }
    var startDate by remember { mutableStateOf("") }
    var endDate by remember { mutableStateOf("") }
    var tagsText by remember { mutableStateOf("") }
    
    Card(
        modifier = Modifier
            .fillMaxWidth()
            .padding(16.dp),
        colors = CardDefaults.cardColors(
            containerColor = MaterialTheme.colorScheme.surfaceVariant
        )
    ) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            Text(
                text = "高级搜索",
                style = MaterialTheme.typography.titleMedium
            )
            
            OutlinedTextField(
                value = query,
                onValueChange = { query = it },
                label = { Text("关键词") },
                modifier = Modifier.fillMaxWidth(),
                singleLine = true
            )
            
            // 类型选择
            var expandedType by remember { mutableStateOf(false) }
            ExposedDropdownMenuBox(
                expanded = expandedType,
                onExpandedChange = { expandedType = !expandedType }
            ) {
                OutlinedTextField(
                    value = selectedType ?: "全部",
                    onValueChange = {},
                    readOnly = true,
                    label = { Text("类型") },
                    modifier = Modifier
                        .fillMaxWidth()
                        .menuAnchor(),
                    trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(expanded = expandedType) }
                )
                ExposedDropdownMenu(
                    expanded = expandedType,
                    onDismissRequest = { expandedType = false }
                ) {
                    DropdownMenuItem(
                        text = { Text("全部") },
                        onClick = {
                            selectedType = null
                            expandedType = false
                        }
                    )
                    DropdownMenuItem(
                        text = { Text("笔记") },
                        onClick = {
                            selectedType = "notes"
                            expandedType = false
                        }
                    )
                    DropdownMenuItem(
                        text = { Text("提醒") },
                        onClick = {
                            selectedType = "reminders"
                            expandedType = false
                        }
                    )
                    DropdownMenuItem(
                        text = { Text("联系人") },
                        onClick = {
                            selectedType = "people"
                            expandedType = false
                        }
                    )
                }
            }
            
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(8.dp)
            ) {
                OutlinedTextField(
                    value = startDate,
                    onValueChange = { startDate = it },
                    label = { Text("开始日期 (YYYY-MM-DD)") },
                    modifier = Modifier.weight(1f),
                    singleLine = true,
                    placeholder = { Text("2025-01-01") }
                )
                OutlinedTextField(
                    value = endDate,
                    onValueChange = { endDate = it },
                    label = { Text("结束日期 (YYYY-MM-DD)") },
                    modifier = Modifier.weight(1f),
                    singleLine = true,
                    placeholder = { Text("2025-12-31") }
                )
            }
            
            OutlinedTextField(
                value = tagsText,
                onValueChange = { tagsText = it },
                label = { Text("标签（逗号分隔）") },
                modifier = Modifier.fillMaxWidth(),
                singleLine = true,
                placeholder = { Text("工作,重要") }
            )
            
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(8.dp)
            ) {
                Button(
                    onClick = onCancel,
                    modifier = Modifier.weight(1f),
                    colors = ButtonDefaults.buttonColors(
                        containerColor = MaterialTheme.colorScheme.surfaceVariant
                    )
                ) {
                    Text("取消")
                }
                Button(
                    onClick = {
                        val tags = if (tagsText.isNotBlank()) {
                            tagsText.split(",").map { it.trim() }.filter { it.isNotBlank() }
                        } else null
                        onSearch(
                            if (query.isNotBlank()) query else null,
                            selectedType,
                            if (startDate.isNotBlank()) startDate else null,
                            if (endDate.isNotBlank()) endDate else null,
                            tags
                        )
                    },
                    modifier = Modifier.weight(1f)
                ) {
                    Text("搜索")
                }
            }
        }
    }
}

@Composable
fun SearchSuggestionItem(
    query: String,
    onClick: () -> Unit,
    onDelete: (() -> Unit)? = null
) {
    Card(
        onClick = onClick,
        modifier = Modifier.fillMaxWidth(),
        colors = CardDefaults.cardColors(
            containerColor = MaterialTheme.colorScheme.surface
        )
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(12.dp),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically
        ) {
            Row(
                modifier = Modifier.weight(1f),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Icon(
                    imageVector = Icons.Default.History,
                    contentDescription = com.exobrain.app.ui.component.AccessibilityHelper.SEARCH,
                    modifier = Modifier.padding(end = 8.dp),
                    tint = MaterialTheme.colorScheme.onSurfaceVariant
                )
                Text(
                    text = query,
                    style = MaterialTheme.typography.bodyMedium
                )
            }
            onDelete?.let {
                IconButton(
                    onClick = it,
                    modifier = Modifier.size(24.dp)
                ) {
                    Icon(
                        imageVector = Icons.Default.Close,
                        contentDescription = "删除",
                        modifier = Modifier.size(16.dp)
                    )
                }
            }
        }
    }
}

