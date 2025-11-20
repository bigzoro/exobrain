package com.exobrain.app.ui.screen

import androidx.compose.animation.*
import androidx.compose.animation.core.tween
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material.icons.filled.Edit
import androidx.compose.material.icons.filled.AccessAlarm
import androidx.compose.material3.*
import com.google.accompanist.swiperefresh.SwipeRefresh
import com.google.accompanist.swiperefresh.rememberSwipeRefreshState
import androidx.compose.runtime.*
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.launch
import com.exobrain.app.data.model.Reminder
import com.exobrain.app.data.repository.ReminderRepository
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.ErrorState
import com.exobrain.app.ui.component.LoadingState
import com.exobrain.app.ui.component.StyledCard
import com.exobrain.app.ui.component.StyledTopAppBarDefaults
import com.exobrain.app.ui.component.StyledFloatingActionButton
import com.exobrain.app.ui.component.StyledOutlinedTextField
import com.exobrain.app.ui.component.StyledPrimaryButton
import com.exobrain.app.ui.viewmodel.ReminderViewModel
import com.exobrain.app.ui.design.DesignSystem
import java.text.SimpleDateFormat
import java.util.*

@Composable
fun RemindersScreen(
    onNavigateBack: () -> Unit,
    viewModel: ReminderViewModel? = null
) {
    val context = LocalContext.current
    val viewModel: ReminderViewModel = viewModel ?: remember {
        ReminderViewModel(ReminderRepository(), context)
    }
    
    val uiState by viewModel.uiState.collectAsState()
    val reminders by viewModel.reminders.collectAsState()
    var showCreateDialog by remember { mutableStateOf(false) }
    var editingReminder by remember { mutableStateOf<Reminder?>(null) }
    
    var isRefreshing by remember { mutableStateOf(false) }
    val listState = rememberLazyListState()
    val scope = rememberCoroutineScope()
    
    val onRefresh: () -> Unit = {
        scope.launch {
            isRefreshing = true
            viewModel.loadReminders(refresh = true)
            isRefreshing = false
        }
    }
    
    LaunchedEffect(Unit) {
        viewModel.loadReminders(refresh = true)
    }
    
    // 上拉加载更多
    LaunchedEffect(listState) {
        snapshotFlow { listState.layoutInfo.visibleItemsInfo.lastOrNull()?.index }
            .collect { lastVisibleIndex ->
                if (lastVisibleIndex != null && lastVisibleIndex >= reminders.size - 3) {
                    viewModel.loadReminders()
                }
            }
    }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("提醒") },
                navigationIcon = {
                    // 返回按钮已移除
                },
                actions = {
                    IconButton(onClick = { showCreateDialog = true }) {
                        Icon(Icons.Default.Add, contentDescription = "新建提醒")
                    }
                },
                colors = StyledTopAppBarDefaults.topAppBarColors
            )
        }
    ) { padding ->
        when (uiState) {
            is com.exobrain.app.ui.viewmodel.ReminderUiState.Loading -> {
                LoadingState(
                    modifier = Modifier
                        .fillMaxSize()
                        .padding(padding)
                )
            }
            is com.exobrain.app.ui.viewmodel.ReminderUiState.Error -> {
                ErrorState(
                    message = (uiState as com.exobrain.app.ui.viewmodel.ReminderUiState.Error).message,
                    onRetry = { viewModel.loadReminders(refresh = true) },
                    modifier = Modifier
                        .fillMaxSize()
                        .padding(padding)
                )
            }
            is com.exobrain.app.ui.viewmodel.ReminderUiState.Success -> {
                if (reminders.isEmpty()) {
                    EmptyState(
                        message = "暂无提醒\n点击右上角按钮创建第一个提醒",
                        icon = Icons.Default.AccessAlarm,
                        actionLabel = "创建提醒",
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
                                items = reminders,
                                key = { it.id }
                            ) { reminder ->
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
                                    ReminderItem(
                                        reminder = reminder,
                                        onClick = { /* Navigate to detail if needed */ },
                                        onEdit = { editingReminder = reminder },
                                        onDelete = { viewModel.deleteReminder(reminder.id) },
                                        onStatusChange = { status ->
                                            viewModel.updateReminder(reminder.id, status = status)
                                        }
                                    )
                                }
                            }
                        }
                    }
                }
            }
        }
    }
    
    // 创建/编辑提醒对话框
    if (showCreateDialog || editingReminder != null) {
        ReminderDialog(
            reminder = editingReminder,
            onDismiss = {
                showCreateDialog = false
                editingReminder = null
            },
            onConfirm = { text, when_, whenAt ->
                if (editingReminder != null) {
                    viewModel.updateReminder(
                        editingReminder!!.id,
                        text = text,
                        when_ = when_,
                        whenAt = whenAt
                    )
                } else {
                    viewModel.createReminder(text, when_, whenAt)
                }
                showCreateDialog = false
                editingReminder = null
            },
            viewModel = viewModel
        )
    }
}

@Composable
fun ReminderItem(
    reminder: Reminder,
    onClick: () -> Unit = {},
    onEdit: () -> Unit,
    onDelete: () -> Unit,
    onStatusChange: (String) -> Unit
) {
    StyledCard(
        onClick = onClick,
        modifier = Modifier.fillMaxWidth()
    ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Column(modifier = Modifier.weight(1f)) {
                    Text(
                        text = reminder.text,
                        style = MaterialTheme.typography.titleMedium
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
                
                // 状态标签
                FilterChip(
                    selected = reminder.status == "done",
                    onClick = {
                        val newStatus = if (reminder.status == "done") "pending" else "done"
                        onStatusChange(newStatus)
                    },
                    label = { Text(reminder.status) }
                )
            }
            
            Spacer(modifier = Modifier.height(8.dp))
            
            // 操作按钮
            Row(
                horizontalArrangement = Arrangement.spacedBy(8.dp)
            ) {
                TextButton(onClick = onEdit) {
                    Icon(Icons.Default.Edit, contentDescription = null, modifier = Modifier.size(18.dp))
                    Spacer(modifier = Modifier.width(4.dp))
                    Text("编辑")
                }
                TextButton(
                    onClick = onDelete,
                    colors = ButtonDefaults.textButtonColors(
                        contentColor = MaterialTheme.colorScheme.error
                    )
                ) {
                    Icon(Icons.Default.Delete, contentDescription = null, modifier = Modifier.size(18.dp))
                    Spacer(modifier = Modifier.width(4.dp))
                    Text("删除")
                }
            }
        }
}

@Composable
fun ReminderDialog(
    reminder: Reminder?,
    onDismiss: () -> Unit,
    onConfirm: (String, String?, String?) -> Unit,
    viewModel: ReminderViewModel? = null
) {
    var text by remember { mutableStateOf(reminder?.text ?: "") }
    var whenText by remember { mutableStateOf(reminder?.whenAt ?: "") }
    var isParsing by remember { mutableStateOf(false) }
    var parseResult by remember { mutableStateOf<String?>(null) }
    val scope = rememberCoroutineScope()
    
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(if (reminder != null) "编辑提醒" else "新建提醒") },
        text = {
            Column(
                verticalArrangement = Arrangement.spacedBy(16.dp)
            ) {
                StyledOutlinedTextField(
                    value = text,
                    onValueChange = { text = it },
                    label = { Text("提醒内容") },
                    modifier = Modifier.fillMaxWidth(),
                    singleLine = false,
                    minLines = 3
                )
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.spacedBy(8.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    StyledOutlinedTextField(
                        value = whenText,
                        onValueChange = { whenText = it; parseResult = null },
                        label = { Text("提醒时间（可选，如：明天下午3点）") },
                        modifier = Modifier.weight(1f),
                        singleLine = true,
                        trailingIcon = {
                            if (viewModel != null && whenText.isNotBlank() && !isParsing) {
                                TextButton(
                                    onClick = {
                                        isParsing = true
                                        parseResult = null
                                        scope.launch {
                                            viewModel.parseNaturalTime(whenText)
                                                .onSuccess { result ->
                                                    if (result.found && result.`when` != null) {
                                                        whenText = result.whenDisplay ?: result.`when`
                                                        parseResult = "解析成功：${result.whenDisplay ?: result.`when`}"
                                                    } else {
                                                        parseResult = result.message ?: "无法解析时间"
                                                    }
                                                    isParsing = false
                                                }
                                                .onFailure { error ->
                                                    parseResult = "解析失败：${error.message}"
                                                    isParsing = false
                                                }
                                        }
                                    }
                                ) {
                                    Text("解析", style = MaterialTheme.typography.labelSmall)
                                }
                            }
                        }
                    )
                }
                if (isParsing) {
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.Center,
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        CircularProgressIndicator(modifier = Modifier.size(16.dp))
                        Spacer(modifier = Modifier.width(8.dp))
                        Text(
                            "正在解析时间...",
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant
                        )
                    }
                }
                if (parseResult != null) {
                    Text(
                        text = parseResult!!,
                        style = MaterialTheme.typography.bodySmall,
                        color = if (parseResult!!.startsWith("解析成功")) {
                            MaterialTheme.colorScheme.primary
                        } else {
                            MaterialTheme.colorScheme.error
                        }
                    )
                }
            }
        },
        confirmButton = {
            StyledPrimaryButton(
                onClick = {
                    val when_ = if (whenText.isNotBlank()) whenText else null
                    onConfirm(text, when_, null)
                },
                enabled = text.isNotBlank()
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

