package com.exobrain.app.ui.screen

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.model.Note
import com.exobrain.app.data.model.NoteLink
import com.exobrain.app.data.repository.NoteRepository
import com.exobrain.app.ui.component.StyledCard
import com.exobrain.app.ui.viewmodel.NoteLinkViewModel
import com.exobrain.app.ui.viewmodel.NoteViewModel
import kotlinx.coroutines.launch

@Composable
fun NoteDetailScreen(
    noteId: Long,
    onNavigateBack: () -> Unit,
    onEdit: (Note) -> Unit = {},
    onNoteClick: (Long) -> Unit = {},
    noteViewModel: NoteViewModel
) {
    val uiState by noteViewModel.uiState.collectAsState()
    var note by remember { mutableStateOf<Note?>(null) }
    var showDeleteDialog by remember { mutableStateOf(false) }
    
    // 笔记链接
    val noteLinkViewModel = remember { NoteLinkViewModel() }
    val links by noteLinkViewModel.links.collectAsState()
    val backlinks by noteLinkViewModel.backlinks.collectAsState()
    var showLinkDialog by remember { mutableStateOf(false) }
    var showCreateLinkDialog by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()
    
    LaunchedEffect(noteId) {
        noteViewModel.loadNotes(refresh = true)
        note = noteViewModel.notes.value.find { it.id == noteId }
        noteLinkViewModel.loadNoteLinks(noteId)
    }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("笔记详情") },
                navigationIcon = {
                    IconButton(onClick = onNavigateBack) {
                        Icon(Icons.Default.ArrowBack, contentDescription = "返回")
                    }
                },
                actions = {
                    note?.let {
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
        note?.let { currentNote ->
            Column(
                modifier = Modifier
                    .fillMaxSize()
                    .padding(padding)
                    .padding(16.dp)
                    .verticalScroll(rememberScrollState())
            ) {
                Text(
                    text = currentNote.title,
                    style = MaterialTheme.typography.headlineMedium
                )
                
                if (!currentNote.tags.isNullOrEmpty()) {
                    Spacer(modifier = Modifier.height(8.dp))
                    Row(
                        horizontalArrangement = Arrangement.spacedBy(4.dp)
                    ) {
                        currentNote.tags.forEach { tag ->
                            AssistChip(
                                onClick = { },
                                label = { Text(tag, style = MaterialTheme.typography.labelSmall) }
                            )
                        }
                    }
                }
                
                Spacer(modifier = Modifier.height(16.dp))
                
                Text(
                    text = currentNote.raw,
                    style = MaterialTheme.typography.bodyLarge
                )
                
                Spacer(modifier = Modifier.height(16.dp))
                
                // 笔记链接
                if (links.isNotEmpty() || backlinks.isNotEmpty()) {
                    Text(
                        text = "笔记链接",
                        style = MaterialTheme.typography.titleMedium,
                        modifier = Modifier.padding(vertical = 8.dp)
                    )
                    
                    if (links.isNotEmpty()) {
                        Text(
                            text = "链接到的笔记",
                            style = MaterialTheme.typography.titleSmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                            modifier = Modifier.padding(bottom = 4.dp)
                        )
                        links.forEach { link ->
                            StyledCard(
                                modifier = Modifier.fillMaxWidth(),
                                onClick = { onNoteClick(link.toNoteId) }
                            ) {
                                Row(
                                    modifier = Modifier.padding(12.dp),
                                    horizontalArrangement = Arrangement.spacedBy(12.dp),
                                    verticalAlignment = Alignment.CenterVertically
                                ) {
                                    Icon(
                                        Icons.Default.Link,
                                        contentDescription = null,
                                        tint = MaterialTheme.colorScheme.primary
                                    )
                                    Column(modifier = Modifier.weight(1f)) {
                                        Text(
                                            text = "笔记 #${link.toNoteId}",
                                            style = MaterialTheme.typography.bodyMedium
                                        )
                                        link.label?.let { label ->
                                            Text(
                                                text = label,
                                                style = MaterialTheme.typography.bodySmall,
                                                color = MaterialTheme.colorScheme.onSurfaceVariant
                                            )
                                        }
                                    }
                                }
                            }
                            Spacer(modifier = Modifier.height(8.dp))
                        }
                    }
                    
                    if (backlinks.isNotEmpty()) {
                        Spacer(modifier = Modifier.height(8.dp))
                        Text(
                            text = "反向链接",
                            style = MaterialTheme.typography.titleSmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                            modifier = Modifier.padding(bottom = 4.dp)
                        )
                        backlinks.forEach { link ->
                            StyledCard(
                                modifier = Modifier.fillMaxWidth(),
                                onClick = { onNoteClick(link.fromNoteId) }
                            ) {
                                Row(
                                    modifier = Modifier.padding(12.dp),
                                    horizontalArrangement = Arrangement.spacedBy(12.dp),
                                    verticalAlignment = Alignment.CenterVertically
                                ) {
                                    Icon(
                                        Icons.Default.Link,
                                        contentDescription = null,
                                        tint = MaterialTheme.colorScheme.secondary
                                    )
                                    Column(modifier = Modifier.weight(1f)) {
                                        Text(
                                            text = "笔记 #${link.fromNoteId}",
                                            style = MaterialTheme.typography.bodyMedium
                                        )
                                        link.label?.let { label ->
                                            Text(
                                                text = label,
                                                style = MaterialTheme.typography.bodySmall,
                                                color = MaterialTheme.colorScheme.onSurfaceVariant
                                            )
                                        }
                                    }
                                }
                            }
                            Spacer(modifier = Modifier.height(8.dp))
                        }
                    }
                    
                    Spacer(modifier = Modifier.height(16.dp))
                }
                
                // 操作按钮
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    OutlinedButton(
                        onClick = { showCreateLinkDialog = true },
                        modifier = Modifier.weight(1f)
                    ) {
                        Icon(Icons.Default.Add, contentDescription = null, modifier = Modifier.size(18.dp))
                        Spacer(modifier = Modifier.width(4.dp))
                        Text("添加链接")
                    }
                    OutlinedButton(
                        onClick = {
                            scope.launch {
                                noteLinkViewModel.parseNoteLinks(noteId)
                            }
                        },
                        modifier = Modifier.weight(1f)
                    ) {
                        Icon(Icons.Default.AutoAwesome, contentDescription = null, modifier = Modifier.size(18.dp))
                        Spacer(modifier = Modifier.width(4.dp))
                        Text("解析链接")
                    }
                }
                
                Spacer(modifier = Modifier.height(16.dp))
                
                Text(
                    text = "创建时间: ${currentNote.createdAt}",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
        } ?: run {
            Box(
                modifier = Modifier
                    .fillMaxSize()
                    .padding(padding),
                contentAlignment = Alignment.Center
            ) {
                CircularProgressIndicator()
            }
        }
    }
    
    // 删除确认对话框
    if (showDeleteDialog) {
        AlertDialog(
            onDismissRequest = { showDeleteDialog = false },
            title = { Text("删除笔记") },
            text = { Text("确定要删除这条笔记吗？此操作无法撤销。") },
            confirmButton = {
                TextButton(
                    onClick = {
                        note?.let {
                            noteViewModel.deleteNote(it.id)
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
    
    // 创建链接对话框
    if (showCreateLinkDialog) {
        var toNoteIdText by remember { mutableStateOf("") }
        var linkLabel by remember { mutableStateOf("") }
        
        AlertDialog(
            onDismissRequest = { showCreateLinkDialog = false },
            title = { Text("创建笔记链接") },
            text = {
                Column(verticalArrangement = Arrangement.spacedBy(16.dp)) {
                    OutlinedTextField(
                        value = toNoteIdText,
                        onValueChange = { toNoteIdText = it },
                        label = { Text("目标笔记ID") },
                        singleLine = true,
                        modifier = Modifier.fillMaxWidth()
                    )
                    OutlinedTextField(
                        value = linkLabel,
                        onValueChange = { linkLabel = it },
                        label = { Text("标签（可选）") },
                        singleLine = true,
                        modifier = Modifier.fillMaxWidth()
                    )
                }
            },
            confirmButton = {
                TextButton(
                    onClick = {
                        toNoteIdText.toLongOrNull()?.let { toNoteId ->
                            scope.launch {
                                noteLinkViewModel.createNoteLink(
                                    noteId,
                                    toNoteId,
                                    linkLabel.takeIf { it.isNotBlank() }
                                )
                            }
                            showCreateLinkDialog = false
                            toNoteIdText = ""
                            linkLabel = ""
                        }
                    },
                    enabled = toNoteIdText.toLongOrNull() != null
                ) {
                    Text("创建")
                }
            },
            dismissButton = {
                TextButton(onClick = { showCreateLinkDialog = false }) {
                    Text("取消")
                }
            }
        )
    }
}

