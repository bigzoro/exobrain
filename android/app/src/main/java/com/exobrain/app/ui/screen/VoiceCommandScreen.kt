package com.exobrain.app.ui.screen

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
import com.exobrain.app.data.model.VoiceCommandHistory
import com.exobrain.app.data.model.VoiceCommandResponse
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.ErrorState
import com.exobrain.app.ui.component.LoadingState
import com.exobrain.app.ui.component.StyledCard
import com.exobrain.app.ui.component.StyledPrimaryButton
import com.exobrain.app.ui.component.StyledTopAppBarDefaults
import com.exobrain.app.ui.viewmodel.VoiceCommandViewModel
import kotlinx.coroutines.launch

@Composable
fun VoiceCommandScreen(
    onNavigateBack: () -> Unit,
    voiceCommandViewModel: VoiceCommandViewModel = remember { VoiceCommandViewModel() }
) {
    val uiState by voiceCommandViewModel.uiState.collectAsState()
    val lastResponse by voiceCommandViewModel.lastResponse.collectAsState()
    val history by voiceCommandViewModel.history.collectAsState()
    
    var inputText by remember { mutableStateOf("") }
    val scope = rememberCoroutineScope()
    
    LaunchedEffect(Unit) {
        voiceCommandViewModel.loadHistory()
    }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("语音指令") },
                navigationIcon = {
                    IconButton(onClick = onNavigateBack) {
                        Icon(Icons.Default.ArrowBack, contentDescription = "返回")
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
            // 输入区域
            StyledCard(
                modifier = Modifier.fillMaxWidth()
            ) {
                Column(
                    modifier = Modifier.padding(16.dp),
                    verticalArrangement = Arrangement.spacedBy(12.dp)
                ) {
                    Text(
                        text = "输入指令",
                        style = MaterialTheme.typography.titleMedium
                    )
                    OutlinedTextField(
                        value = inputText,
                        onValueChange = { inputText = it },
                        label = { Text("输入语音指令文本") },
                        placeholder = { Text("例如：明天下午3点提醒我开会") },
                        modifier = Modifier.fillMaxWidth(),
                        minLines = 2,
                        maxLines = 4
                    )
                    
                    when (uiState) {
                        is com.exobrain.app.ui.viewmodel.VoiceCommandUiState.Loading -> {
                            Row(
                                modifier = Modifier.fillMaxWidth(),
                                horizontalArrangement = Arrangement.Center
                            ) {
                                CircularProgressIndicator(modifier = Modifier.size(24.dp))
                            }
                        }
                        is com.exobrain.app.ui.viewmodel.VoiceCommandUiState.Error -> {
                            Text(
                                text = (uiState as com.exobrain.app.ui.viewmodel.VoiceCommandUiState.Error).message,
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.error
                            )
                        }
                        else -> {
                            lastResponse?.let { response ->
                                if (response.success) {
                                    Text(
                                        text = "执行成功: ${response.message ?: "指令已执行"}",
                                        style = MaterialTheme.typography.bodySmall,
                                        color = MaterialTheme.colorScheme.primary
                                    )
                                    response.command?.let { command ->
                                        Text(
                                            text = "指令类型: ${command.type}, 置信度: ${String.format("%.2f", command.confidence)}",
                                            style = MaterialTheme.typography.bodySmall,
                                            color = MaterialTheme.colorScheme.onSurfaceVariant
                                        )
                                    }
                                } else {
                                    Text(
                                        text = "执行失败: ${response.message ?: "未知错误"}",
                                        style = MaterialTheme.typography.bodySmall,
                                        color = MaterialTheme.colorScheme.error
                                    )
                                }
                            }
                        }
                    }
                    
                    StyledPrimaryButton(
                        onClick = {
                            if (inputText.isNotBlank()) {
                                scope.launch {
                                    voiceCommandViewModel.executeCommand(inputText)
                                }
                            }
                        },
                        modifier = Modifier.fillMaxWidth(),
                        enabled = inputText.isNotBlank() && uiState !is com.exobrain.app.ui.viewmodel.VoiceCommandUiState.Loading
                    ) {
                        Icon(Icons.Default.Send, contentDescription = null, modifier = Modifier.size(18.dp))
                        Spacer(modifier = Modifier.width(8.dp))
                        Text("执行指令")
                    }
                }
            }
            
            // 历史记录
            Text(
                text = "指令历史",
                style = MaterialTheme.typography.titleMedium
            )
            
            if (history.isEmpty()) {
                EmptyState(
                    message = "暂无指令历史",
                    icon = Icons.Default.History,
                    modifier = Modifier.fillMaxSize()
                )
            } else {
                LazyColumn(
                    verticalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    items(history, key = { it.id }) { item ->
                        VoiceCommandHistoryItem(
                            history = item,
                            modifier = Modifier.fillMaxWidth()
                        )
                    }
                }
            }
        }
    }
}

@Composable
fun VoiceCommandHistoryItem(
    history: VoiceCommandHistory,
    modifier: Modifier = Modifier
) {
    StyledCard(modifier = modifier) {
        Column(
            modifier = Modifier.padding(12.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    text = history.text,
                    style = MaterialTheme.typography.bodyMedium,
                    modifier = Modifier.weight(1f)
                )
                Text(
                    text = history.createdAt,
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
            
            history.command.let { command ->
                Row(
                    horizontalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    AssistChip(
                        onClick = { },
                        label = { Text(command.type, style = MaterialTheme.typography.labelSmall) }
                    )
                    AssistChip(
                        onClick = { },
                        label = { Text("${String.format("%.0f", command.confidence * 100)}%", style = MaterialTheme.typography.labelSmall) }
                    )
                }
            }
            
            if (history.result != null && history.result.isNotEmpty()) {
                Text(
                    text = "结果: ${history.result.toString()}",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
        }
    }
}

