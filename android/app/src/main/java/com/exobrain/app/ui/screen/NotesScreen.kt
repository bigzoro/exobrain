package com.exobrain.app.ui.screen

import androidx.compose.animation.*
import androidx.compose.animation.core.tween
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material.icons.filled.Description
import androidx.compose.material3.*
import com.google.accompanist.swiperefresh.SwipeRefresh
import com.google.accompanist.swiperefresh.rememberSwipeRefreshState
import androidx.compose.runtime.*
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.launch
import com.exobrain.app.data.repository.NoteRepository
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.ErrorState
import com.exobrain.app.ui.component.LoadingState
import com.exobrain.app.ui.component.StyledCard
import com.exobrain.app.ui.component.StyledTopAppBarDefaults
import com.exobrain.app.ui.component.StyledFloatingActionButton
import com.exobrain.app.ui.component.StyledOutlinedTextField
import com.exobrain.app.ui.component.StyledPrimaryButton
import com.exobrain.app.ui.viewmodel.NoteViewModel
import com.exobrain.app.ui.design.DesignSystem

@Composable
fun NotesScreen(
    onNavigateBack: () -> Unit,
    onNoteClick: (Long) -> Unit = {},
    viewModel: NoteViewModel? = null
) {
    val context = LocalContext.current
    val viewModel = viewModel ?: remember {
        NoteViewModel(NoteRepository(), context)
    }
    val uiState by viewModel.uiState.collectAsState()
    val notes by viewModel.notes.collectAsState()
    var showCreateDialog by remember { mutableStateOf(false) }
    var editingNote by remember { mutableStateOf<com.exobrain.app.data.model.Note?>(null) }
    
    var isRefreshing by remember { mutableStateOf(false) }
    val listState = rememberLazyListState()
    val scope = rememberCoroutineScope()
    
    val onRefresh: () -> Unit = {
        scope.launch {
            isRefreshing = true
            viewModel.loadNotes(refresh = true)
            isRefreshing = false
        }
    }
    
    LaunchedEffect(Unit) {
        viewModel.loadNotes(refresh = true)
    }
    
    // 上拉加载更多
    LaunchedEffect(listState) {
        snapshotFlow { listState.layoutInfo.visibleItemsInfo.lastOrNull()?.index }
            .collect { lastVisibleIndex ->
                if (lastVisibleIndex != null && lastVisibleIndex >= notes.size - 3) {
                    viewModel.loadNotes()
                }
            }
    }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { 
                    Text(
                        text = "笔记",
                        style = MaterialTheme.typography.titleLarge,
                        fontWeight = FontWeight.Bold
                    )
                },
                navigationIcon = {
                    // 返回按钮已移除
                },
                actions = {
                    IconButton(onClick = { showCreateDialog = true }) {
                        Icon(Icons.Default.Add, contentDescription = "新建笔记")
                    }
                },
                colors = StyledTopAppBarDefaults.topAppBarColors
            )
        }
    ) { padding ->
        when (uiState) {
            is com.exobrain.app.ui.viewmodel.NoteUiState.Loading -> {
                LoadingState(
                    modifier = Modifier
                        .fillMaxSize()
                        .padding(padding)
                )
            }
            is com.exobrain.app.ui.viewmodel.NoteUiState.Error -> {
                ErrorState(
                    message = (uiState as com.exobrain.app.ui.viewmodel.NoteUiState.Error).message,
                    onRetry = { viewModel.loadNotes(refresh = true) },
                    modifier = Modifier
                        .fillMaxSize()
                        .padding(padding)
                )
            }
            is com.exobrain.app.ui.viewmodel.NoteUiState.Success -> {
                if (notes.isEmpty()) {
                    EmptyState(
                        message = "暂无笔记\n点击右上角按钮创建第一个笔记",
                        icon = Icons.Default.Description,
                        actionLabel = "创建笔记",
                        onAction = { showCreateDialog = true },
                        modifier = Modifier
                            .fillMaxSize()
                            .padding(padding)
                    )
                } else {
                    SwipeRefresh(
                        state = rememberSwipeRefreshState(isRefreshing),
                        onRefresh = onRefresh,
                        modifier = Modifier.fillMaxSize()
                    ) {
                        LazyColumn(
                            state = listState,
                            modifier = Modifier.fillMaxSize(),
                            contentPadding = DesignSystem.ContentPadding.standard(),
                            verticalArrangement = Arrangement.spacedBy(DesignSystem.ListSpacing.item)
                        ) {
                            items(
                                items = notes,
                                key = { it.id }
                            ) { note ->
                                AnimatedVisibility(
                                    visible = true,
                                    enter = slideInVertically(
                                        initialOffsetY = { it / 2 },
                                        animationSpec = tween(300)
                                    ) + fadeIn(animationSpec = tween(300)),
                                    exit = slideOutVertically(
                                        targetOffsetY = { -it / 2 },
                                        animationSpec = tween(200)
                                    ) + fadeOut(animationSpec = tween(200))
                                ) {
                                    NoteItem(
                                        note = note,
                                        onClick = { onNoteClick(note.id) },
                                        onLongClick = { editingNote = note }
                                    )
                                }
                            }
                        }
                    }
                }
            }
        }
    }
    
    // 创建/编辑笔记对话框
    if (showCreateDialog || editingNote != null) {
        NoteDialog(
            note = editingNote,
            onDismiss = {
                showCreateDialog = false
                editingNote = null
            },
            onConfirm = { title, raw, tags ->
                if (editingNote != null) {
                    viewModel.updateNote(
                        editingNote!!.id,
                        title = title,
                        raw = raw,
                        tags = tags
                    )
                } else {
                    viewModel.createNote(title, raw, tags)
                }
                showCreateDialog = false
                editingNote = null
            }
        )
    }
}

@Composable
fun NoteItem(
    note: com.exobrain.app.data.model.Note,
    onClick: () -> Unit,
    onLongClick: () -> Unit = {}
) {
    StyledCard(
        onClick = onClick,
        modifier = Modifier.fillMaxWidth()
    ) {
        Column(
            verticalArrangement = Arrangement.spacedBy(12.dp)
    ) {
            Text(
                text = note.title,
                style = MaterialTheme.typography.titleMedium,
                fontWeight = FontWeight.SemiBold,
                color = MaterialTheme.colorScheme.onSurface
            )
            if (note.raw.isNotBlank()) {
                Text(
                    text = note.raw.take(150) + if (note.raw.length > 150) "..." else "",
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    lineHeight = MaterialTheme.typography.bodyMedium.lineHeight
                )
            }
            if (!note.tags.isNullOrEmpty()) {
                Row(
                    horizontalArrangement = Arrangement.spacedBy(6.dp),
                    modifier = Modifier.padding(top = 4.dp)
                ) {
                    note.tags.forEach { tag ->
                        AssistChip(
                            onClick = { },
                            label = { 
                                Text(
                                    tag, 
                                    style = MaterialTheme.typography.labelSmall,
                                    fontWeight = FontWeight.Medium
                                ) 
                            },
                            colors = AssistChipDefaults.assistChipColors(
                                containerColor = MaterialTheme.colorScheme.primaryContainer,
                                labelColor = MaterialTheme.colorScheme.onPrimaryContainer
                            )
                        )
                    }
                    }
                }
            }
        }
}

@Composable
fun NoteDialog(
    note: com.exobrain.app.data.model.Note?,
    onDismiss: () -> Unit,
    onConfirm: (String, String, List<String>?) -> Unit
) {
    var title by remember { mutableStateOf(note?.title ?: "") }
    var content by remember { mutableStateOf(note?.raw ?: "") }
    var tagsText by remember { mutableStateOf(note?.tags?.joinToString(",") ?: "") }
    
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(if (note != null) "编辑笔记" else "新建笔记") },
        text = {
            Column(
                modifier = Modifier.fillMaxWidth(),
                verticalArrangement = Arrangement.spacedBy(16.dp)
            ) {
                StyledOutlinedTextField(
                    value = title,
                    onValueChange = { title = it },
                    label = { Text("标题") },
                    modifier = Modifier.fillMaxWidth(),
                    singleLine = true
                )
                StyledOutlinedTextField(
                    value = content,
                    onValueChange = { content = it },
                    label = { Text("内容") },
                    modifier = Modifier.fillMaxWidth(),
                    singleLine = false,
                    minLines = 5
                )
                StyledOutlinedTextField(
                    value = tagsText,
                    onValueChange = { tagsText = it },
                    label = { Text("标签（用逗号分隔）") },
                    modifier = Modifier.fillMaxWidth(),
                    singleLine = true,
                    placeholder = { Text("例如: 工作,重要") }
                )
            }
        },
        confirmButton = {
            StyledPrimaryButton(
                onClick = {
                    val tags = if (tagsText.isNotBlank()) {
                        tagsText.split(",").map { it.trim() }.filter { it.isNotBlank() }
                    } else {
                        null
                    }
                    onConfirm(title, content, tags)
                },
                enabled = title.isNotBlank() && content.isNotBlank()
            ) {
                Text("确认")
            }
        },
        dismissButton = {
            TextButton(onClick = onDismiss) {
                Text("取消")
            }
        }
    )
}

