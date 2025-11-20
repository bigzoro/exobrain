package com.exobrain.app.ui.screen

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.model.Folder
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.ErrorState
import com.exobrain.app.ui.component.LoadingState
import com.exobrain.app.ui.component.StyledCard
import com.exobrain.app.ui.component.StyledTopAppBarDefaults
import com.exobrain.app.ui.viewmodel.FolderViewModel

@Composable
fun FoldersScreen(
    onNavigateBack: () -> Unit,
    onFolderClick: (Long) -> Unit = {},
    folderViewModel: FolderViewModel = remember { FolderViewModel() }
) {
    val uiState by folderViewModel.uiState.collectAsState()
    val folders by folderViewModel.folders.collectAsState()
    val selectedFolder by folderViewModel.selectedFolder.collectAsState()
    
    var showCreateDialog by remember { mutableStateOf(false) }
    var showEditDialog by remember { mutableStateOf<Folder?>(null) }
    var showDeleteConfirm by remember { mutableStateOf<Folder?>(null) }
    
    var newFolderName by remember { mutableStateOf("") }
    var newFolderColor by remember { mutableStateOf("") }
    
    LaunchedEffect(Unit) {
        folderViewModel.loadFolders()
    }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("文件夹") },
                navigationIcon = {
                    IconButton(onClick = onNavigateBack) {
                        Icon(Icons.Default.ArrowBack, contentDescription = "返回")
                    }
                },
                actions = {
                    IconButton(onClick = { showCreateDialog = true }) {
                        Icon(Icons.Default.Add, contentDescription = "新建文件夹")
                    }
                },
                colors = StyledTopAppBarDefaults.topAppBarColors
            )
        }
    ) { padding ->
        when (uiState) {
            is com.exobrain.app.ui.viewmodel.FolderUiState.Loading -> {
                LoadingState(
                    modifier = Modifier
                        .fillMaxSize()
                        .padding(padding)
                )
            }
            is com.exobrain.app.ui.viewmodel.FolderUiState.Error -> {
                ErrorState(
                    message = (uiState as com.exobrain.app.ui.viewmodel.FolderUiState.Error).message,
                    onRetry = { folderViewModel.loadFolders() },
                    modifier = Modifier
                        .fillMaxSize()
                        .padding(padding)
                )
            }
            else -> {
                Column(
                    modifier = Modifier
                        .fillMaxSize()
                        .padding(padding)
                        .padding(16.dp),
                    verticalArrangement = Arrangement.spacedBy(12.dp)
                ) {
                    // 全部笔记选项
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .clickable { onFolderClick(0) }
                            .padding(12.dp),
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(12.dp)
                    ) {
                        Icon(
                            Icons.Default.Description,
                            contentDescription = null,
                            tint = MaterialTheme.colorScheme.primary
                        )
                        Column(modifier = Modifier.weight(1f)) {
                            Text(
                                text = "全部笔记",
                                style = MaterialTheme.typography.titleMedium
                            )
                            Text(
                                text = "查看所有笔记",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant
                            )
                        }
                    }
                    
                    Divider()
                    
                    if (folders.isEmpty()) {
                        EmptyState(
                            message = "暂无文件夹\n点击右上角按钮创建第一个文件夹",
                            icon = Icons.Default.Folder,
                            actionLabel = "创建文件夹",
                            onAction = { showCreateDialog = true },
                            modifier = Modifier.fillMaxSize()
                        )
                    } else {
                        LazyColumn(
                            verticalArrangement = Arrangement.spacedBy(8.dp)
                        ) {
                            items(folders.filter { it.parentId == null || it.parentId == 0L }, key = { it.id }) { folder ->
                                FolderItem(
                                    folder = folder,
                                    onClick = { onFolderClick(folder.id) },
                                    onEdit = { showEditDialog = folder },
                                    onDelete = { showDeleteConfirm = folder },
                                    childFolders = folders.filter { it.parentId == folder.id }
                                )
                            }
                        }
                    }
                }
            }
        }
    }
    
    // 创建文件夹对话框
    if (showCreateDialog) {
        AlertDialog(
            onDismissRequest = { showCreateDialog = false },
            title = { Text("新建文件夹") },
            text = {
                Column(verticalArrangement = Arrangement.spacedBy(16.dp)) {
                    OutlinedTextField(
                        value = newFolderName,
                        onValueChange = { newFolderName = it },
                        label = { Text("文件夹名称") },
                        singleLine = true,
                        modifier = Modifier.fillMaxWidth()
                    )
                    OutlinedTextField(
                        value = newFolderColor,
                        onValueChange = { newFolderColor = it },
                        label = { Text("颜色（可选，如 #FF5733）") },
                        singleLine = true,
                        modifier = Modifier.fillMaxWidth()
                    )
                }
            },
            confirmButton = {
                TextButton(
                    onClick = {
                        folderViewModel.createFolder(
                            newFolderName,
                            color = newFolderColor.takeIf { it.isNotBlank() }
                        )
                        showCreateDialog = false
                        newFolderName = ""
                        newFolderColor = ""
                    },
                    enabled = newFolderName.isNotBlank()
                ) {
                    Text("创建")
                }
            },
            dismissButton = {
                TextButton(onClick = { showCreateDialog = false }) {
                    Text("取消")
                }
            }
        )
    }
    
    // 编辑文件夹对话框
    showEditDialog?.let { folder ->
        var editName by remember { mutableStateOf(folder.name) }
        var editColor by remember { mutableStateOf(folder.color ?: "") }
        
        AlertDialog(
            onDismissRequest = { showEditDialog = null },
            title = { Text("编辑文件夹") },
            text = {
                Column(verticalArrangement = Arrangement.spacedBy(16.dp)) {
                    OutlinedTextField(
                        value = editName,
                        onValueChange = { editName = it },
                        label = { Text("文件夹名称") },
                        singleLine = true,
                        modifier = Modifier.fillMaxWidth()
                    )
                    OutlinedTextField(
                        value = editColor,
                        onValueChange = { editColor = it },
                        label = { Text("颜色") },
                        singleLine = true,
                        modifier = Modifier.fillMaxWidth()
                    )
                }
            },
            confirmButton = {
                TextButton(
                    onClick = {
                        folderViewModel.updateFolder(
                            folder.id,
                            name = editName,
                            color = editColor.takeIf { it.isNotBlank() }
                        )
                        showEditDialog = null
                    },
                    enabled = editName.isNotBlank()
                ) {
                    Text("保存")
                }
            },
            dismissButton = {
                TextButton(onClick = { showEditDialog = null }) {
                    Text("取消")
                }
            }
        )
    }
    
    // 删除确认对话框
    showDeleteConfirm?.let { folder ->
        AlertDialog(
            onDismissRequest = { showDeleteConfirm = null },
            title = { Text("删除文件夹") },
            text = { Text("确定要删除文件夹「${folder.name}」吗？\n此操作不可撤销。") },
            confirmButton = {
                TextButton(
                    onClick = {
                        folderViewModel.deleteFolder(folder.id)
                        showDeleteConfirm = null
                    }
                ) {
                    Text("删除", color = MaterialTheme.colorScheme.error)
                }
            },
            dismissButton = {
                TextButton(onClick = { showDeleteConfirm = null }) {
                    Text("取消")
                }
            }
        )
    }
}

@Composable
fun FolderItem(
    folder: Folder,
    onClick: () -> Unit,
    onEdit: () -> Unit,
    onDelete: () -> Unit,
    childFolders: List<Folder>
) {
    var expanded by remember { mutableStateOf(false) }
    
    StyledCard(
        modifier = Modifier
            .fillMaxWidth()
            .clickable { onClick() }
    ) {
        Column(
            modifier = Modifier.padding(12.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Row(
                    modifier = Modifier.weight(1f),
                    horizontalArrangement = Arrangement.spacedBy(12.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(
                        Icons.Default.Folder,
                        contentDescription = null,
                        tint = MaterialTheme.colorScheme.primary
                    )
                    Column(modifier = Modifier.weight(1f)) {
                        Text(
                            text = folder.name,
                            style = MaterialTheme.typography.titleMedium
                        )
                        folder.path?.takeIf { it.isNotEmpty() }?.let { path ->
                            Text(
                                text = path,
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant
                            )
                        }
                        if (childFolders.isNotEmpty()) {
                            Text(
                                text = "${childFolders.size} 个子文件夹",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant
                            )
                        }
                    }
                }
                
                Row(horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                    IconButton(
                        onClick = { onEdit() },
                        modifier = Modifier.size(40.dp)
                    ) {
                        Icon(
                            Icons.Default.Edit,
                            contentDescription = "编辑",
                            modifier = Modifier.size(20.dp)
                        )
                    }
                    IconButton(
                        onClick = { onDelete() },
                        modifier = Modifier.size(40.dp)
                    ) {
                        Icon(
                            Icons.Default.Delete,
                            contentDescription = "删除",
                            modifier = Modifier.size(20.dp),
                            tint = MaterialTheme.colorScheme.error
                        )
                    }
                }
            }
        }
    }
}

