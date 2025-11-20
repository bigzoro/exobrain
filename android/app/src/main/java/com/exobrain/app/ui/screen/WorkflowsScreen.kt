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
import com.exobrain.app.data.model.Workflow
import com.exobrain.app.data.model.WorkflowExecution
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.ErrorState
import com.exobrain.app.ui.component.LoadingState
import com.exobrain.app.ui.component.StyledCard
import com.exobrain.app.ui.component.StyledTopAppBarDefaults
import com.exobrain.app.ui.component.rememberShowError
import com.exobrain.app.ui.component.rememberSnackbarHostState
import com.exobrain.app.ui.component.SnackbarHostComponent
import com.exobrain.app.ui.viewmodel.WorkflowViewModel
import kotlinx.coroutines.launch

@Composable
fun WorkflowsScreen(
    onNavigateBack: () -> Unit,
    workflowViewModel: WorkflowViewModel = remember { WorkflowViewModel() }
) {
    val uiState by workflowViewModel.uiState.collectAsState()
    val workflows by workflowViewModel.workflows.collectAsState()
    val selectedWorkflow by workflowViewModel.selectedWorkflow.collectAsState()
    val executions by workflowViewModel.executions.collectAsState()
    
    var showCreateDialog by remember { mutableStateOf(false) }
    var showEditDialog by remember { mutableStateOf<Workflow?>(null) }
    var showDeleteConfirm by remember { mutableStateOf<Workflow?>(null) }
    var showExecutionDialog by remember { mutableStateOf<Workflow?>(null) }
    val snackbarHostState = rememberSnackbarHostState()
    val showError = rememberShowError(snackbarHostState)
    
    LaunchedEffect(Unit) {
        workflowViewModel.loadWorkflows()
        workflowViewModel.loadTools()
    }
    
    Scaffold(
        snackbarHost = {
            com.exobrain.app.ui.component.SnackbarHostComponent(
                snackbarHostState = snackbarHostState
            )
        },
        topBar = {
            TopAppBar(
                title = { Text("工作流") },
                navigationIcon = {
                    IconButton(onClick = onNavigateBack) {
                        Icon(Icons.Default.ArrowBack, contentDescription = "返回")
                    }
                },
                actions = {
                    IconButton(onClick = { showCreateDialog = true }) {
                        Icon(Icons.Default.Add, contentDescription = "新建工作流")
                    }
                },
                colors = StyledTopAppBarDefaults.topAppBarColors
            )
        }
    ) { padding ->
        when (uiState) {
            is com.exobrain.app.ui.viewmodel.WorkflowUiState.Loading -> {
                LoadingState(
                    modifier = Modifier
                        .fillMaxSize()
                        .padding(padding)
                )
            }
            is com.exobrain.app.ui.viewmodel.WorkflowUiState.Error -> {
                ErrorState(
                    message = (uiState as com.exobrain.app.ui.viewmodel.WorkflowUiState.Error).message,
                    onRetry = { workflowViewModel.loadWorkflows() },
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
                    if (workflows.isEmpty()) {
                        EmptyState(
                            message = "暂无工作流\n点击右上角按钮创建第一个工作流",
                            icon = Icons.Default.Settings,
                            actionLabel = "创建工作流",
                            onAction = { showCreateDialog = true },
                            modifier = Modifier.fillMaxSize()
                        )
                    } else {
                        LazyColumn(
                            verticalArrangement = Arrangement.spacedBy(8.dp)
                        ) {
                            items(workflows, key = { it.id }) { workflow ->
                                WorkflowItem(
                                    workflow = workflow,
                                    onClick = { workflowViewModel.selectWorkflow(workflow) },
                                    onEdit = { showEditDialog = workflow },
                                    onDelete = { showDeleteConfirm = workflow },
                                    onExecute = { showExecutionDialog = workflow },
                                    isSelected = selectedWorkflow?.id == workflow.id,
                                    executions = if (selectedWorkflow?.id == workflow.id) executions else emptyList()
                                )
                            }
                        }
                    }
                }
            }
        }
    }
    
    // 创建工作流对话框
    if (showCreateDialog) {
        CreateWorkflowDialog(
            onDismiss = { showCreateDialog = false },
            onConfirm = { name, description, definition ->
                workflowViewModel.createWorkflow(name, description, definition)
                showCreateDialog = false
            },
            onError = showError
        )
    }
    
    // 编辑工作流对话框
    showEditDialog?.let { workflow ->
        EditWorkflowDialog(
            workflow = workflow,
            onDismiss = { showEditDialog = null },
            onConfirm = { name, description, definition, enabled ->
                workflowViewModel.updateWorkflow(workflow.id, name, description, definition, enabled)
                showEditDialog = null
            },
            onError = showError
        )
    }
    
    // 删除确认对话框
    showDeleteConfirm?.let { workflow ->
        AlertDialog(
            onDismissRequest = { showDeleteConfirm = null },
            title = { Text("删除工作流") },
            text = { Text("确定要删除工作流「${workflow.name}」吗？此操作不可撤销。") },
            confirmButton = {
                TextButton(
                    onClick = {
                        workflowViewModel.deleteWorkflow(workflow.id)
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
    
    // 执行工作流对话框
    showExecutionDialog?.let { workflow ->
        AlertDialog(
            onDismissRequest = { showExecutionDialog = null },
            title = { Text("执行工作流") },
            text = { Text("确定要执行工作流「${workflow.name}」吗？") },
            confirmButton = {
                TextButton(
                    onClick = {
                        workflowViewModel.executeWorkflow(workflow.id)
                        showExecutionDialog = null
                    }
                ) {
                    Text("执行")
                }
            },
            dismissButton = {
                TextButton(onClick = { showExecutionDialog = null }) {
                    Text("取消")
                }
            }
        )
    }
}

@Composable
fun WorkflowItem(
    workflow: Workflow,
    onClick: () -> Unit,
    onEdit: () -> Unit,
    onDelete: () -> Unit,
    onExecute: () -> Unit,
    isSelected: Boolean,
    executions: List<WorkflowExecution>
) {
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
                        Icons.Default.Settings,
                        contentDescription = com.exobrain.app.ui.component.AccessibilityHelper.ICON,
                        tint = MaterialTheme.colorScheme.primary
                    )
                    Column(modifier = Modifier.weight(1f)) {
                        Text(
                            text = workflow.name,
                            style = MaterialTheme.typography.titleMedium
                        )
                        workflow.description?.let { description ->
                            Text(
                                text = description,
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant
                            )
                        }
                        Row(
                            horizontalArrangement = Arrangement.spacedBy(8.dp),
                            modifier = Modifier.padding(top = 4.dp)
                        ) {
                            FilterChip(
                                selected = workflow.enabled,
                                onClick = { },
                                label = { Text(if (workflow.enabled) "已启用" else "已禁用") }
                            )
                        }
                    }
                }
                
                Row(horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                    IconButton(
                        onClick = { onExecute() },
                        modifier = Modifier.size(40.dp)
                    ) {
                        Icon(
                            Icons.Default.PlayArrow,
                            contentDescription = "执行",
                            modifier = Modifier.size(20.dp)
                        )
                    }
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
            
            if (isSelected && executions.isNotEmpty()) {
                Divider(modifier = Modifier.padding(vertical = 8.dp))
                Text(
                    text = "执行记录 (最近${executions.size}条)",
                    style = MaterialTheme.typography.titleSmall,
                    modifier = Modifier.padding(bottom = 4.dp)
                )
                executions.take(3).forEach { execution ->
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween
                    ) {
                        Text(
                            text = execution.status,
                            style = MaterialTheme.typography.bodySmall
                        )
                        Text(
                            text = execution.startedAt,
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant
                        )
                    }
                }
            }
        }
    }
}

@Composable
fun CreateWorkflowDialog(
    onDismiss: () -> Unit,
    onConfirm: (name: String, description: String?, definition: Map<String, Any>) -> Unit,
    onError: ((String) -> Unit)? = null
) {
    var name by remember { mutableStateOf("") }
    var description by remember { mutableStateOf("") }
    var definitionText by remember { mutableStateOf("{}") }
    
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text("新建工作流") },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(16.dp)) {
                OutlinedTextField(
                    value = name,
                    onValueChange = { name = it },
                    label = { Text("工作流名称") },
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth()
                )
                OutlinedTextField(
                    value = description,
                    onValueChange = { description = it },
                    label = { Text("描述（可选）") },
                    modifier = Modifier.fillMaxWidth()
                )
                OutlinedTextField(
                    value = definitionText,
                    onValueChange = { definitionText = it },
                    label = { Text("工作流定义（JSON）") },
                    modifier = Modifier.fillMaxWidth(),
                    minLines = 3,
                    maxLines = 10
                )
                Text(
                    text = "工作流定义需要是有效的JSON格式",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
        },
        confirmButton = {
            TextButton(
                onClick = {
                    try {
                        val definition = com.google.gson.Gson().fromJson(definitionText, Map::class.java) as Map<String, Any>
                        onConfirm(name, description.takeIf { it.isNotBlank() }, definition)
                    } catch (e: Exception) {
                        onError?.invoke("工作流定义格式错误: ${e.message}")
                    }
                },
                enabled = name.isNotBlank() && definitionText.isNotBlank()
            ) {
                Text("创建")
            }
        },
        dismissButton = {
            TextButton(onClick = onDismiss) {
                Text("取消")
            }
        }
    )
}

@Composable
fun EditWorkflowDialog(
    workflow: Workflow,
    onDismiss: () -> Unit,
    onConfirm: (name: String?, description: String?, definition: Map<String, Any>?, enabled: Boolean?) -> Unit,
    onError: ((String) -> Unit)? = null
) {
    var name by remember { mutableStateOf(workflow.name) }
    var description by remember { mutableStateOf(workflow.description ?: "") }
    var definitionText by remember { mutableStateOf(com.google.gson.Gson().toJson(workflow.definition)) }
    var enabled by remember { mutableStateOf(workflow.enabled) }
    
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text("编辑工作流") },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(16.dp)) {
                OutlinedTextField(
                    value = name,
                    onValueChange = { name = it },
                    label = { Text("工作流名称") },
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth()
                )
                OutlinedTextField(
                    value = description,
                    onValueChange = { description = it },
                    label = { Text("描述") },
                    modifier = Modifier.fillMaxWidth()
                )
                OutlinedTextField(
                    value = definitionText,
                    onValueChange = { definitionText = it },
                    label = { Text("工作流定义（JSON）") },
                    modifier = Modifier.fillMaxWidth(),
                    minLines = 3,
                    maxLines = 10
                )
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Text("启用工作流")
                    Switch(
                        checked = enabled,
                        onCheckedChange = { enabled = it }
                    )
                }
            }
        },
        confirmButton = {
            TextButton(
                onClick = {
                    try {
                        val definition = com.google.gson.Gson().fromJson(definitionText, Map::class.java) as Map<String, Any>
                        onConfirm(name, description.takeIf { it.isNotBlank() }, definition, enabled)
                    } catch (e: Exception) {
                        onError?.invoke("工作流定义格式错误: ${e.message}")
                        onError?.invoke("工作流定义格式错误: ${e.message}")
                    }
                },
                enabled = name.isNotBlank() && definitionText.isNotBlank()
            ) {
                Text("保存")
            }
        },
        dismissButton = {
            TextButton(onClick = onDismiss) {
                Text("取消")
            }
        }
    )
}

