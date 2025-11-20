package com.exobrain.app.ui.screen

import android.app.Activity
import android.content.Intent
import android.speech.RecognizerIntent
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.animation.core.*
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material.icons.filled.Mic
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.scale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import com.google.accompanist.permissions.ExperimentalPermissionsApi
import com.google.accompanist.permissions.isGranted
import com.google.accompanist.permissions.rememberPermissionState
import com.google.accompanist.permissions.shouldShowRationale
import com.exobrain.app.data.model.Note
import com.exobrain.app.data.repository.NoteRepository
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.viewmodel.VoiceNoteViewModel
import java.time.format.DateTimeFormatter

@OptIn(ExperimentalPermissionsApi::class)
@Composable
fun VoiceNoteScreen(
    onNavigateBack: () -> Unit,
    onNoteClick: (Long) -> Unit = {},
    voiceNoteViewModel: VoiceNoteViewModel = remember {
        VoiceNoteViewModel(NoteRepository())
    }
) {
    val context = LocalContext.current
    val uiState by voiceNoteViewModel.uiState.collectAsState()
    val content by voiceNoteViewModel.content.collectAsState()
    val recentNotes by voiceNoteViewModel.recentNotes.collectAsState()
    
    var isRecording by remember { mutableStateOf(false) }
    var showPermissionRationale by remember { mutableStateOf(false) }
    
    // 录音权限
    val recordAudioPermissionState = rememberPermissionState(
        android.Manifest.permission.RECORD_AUDIO
    )
    
    val speechLauncher = rememberLauncherForActivityResult(
        contract = ActivityResultContracts.StartActivityForResult()
    ) { result ->
        when (result.resultCode) {
            Activity.RESULT_OK -> {
                val results = result.data?.getStringArrayListExtra(RecognizerIntent.EXTRA_RESULTS)
                results?.firstOrNull()?.let { text ->
                    voiceNoteViewModel.appendContent(text)
                }
            }
            RecognizerIntent.RESULT_AUDIO_ERROR -> {
                voiceNoteViewModel.setError("音频错误，请重试")
            }
            RecognizerIntent.RESULT_CLIENT_ERROR -> {
                voiceNoteViewModel.setError("客户端错误，请检查语音识别服务")
            }
            RecognizerIntent.RESULT_NETWORK_ERROR -> {
                voiceNoteViewModel.setError("网络错误，请检查网络连接")
            }
            RecognizerIntent.RESULT_NO_MATCH -> {
                voiceNoteViewModel.setError("未识别到语音，请重试")
            }
            RecognizerIntent.RESULT_SERVER_ERROR -> {
                voiceNoteViewModel.setError("服务器错误，请稍后重试")
            }
            else -> {
                voiceNoteViewModel.setError("识别失败，请重试")
            }
        }
        isRecording = false
    }
    
    fun startRecording() {
        if (isRecording) return
        
        // 检查权限
        when {
            recordAudioPermissionState.status.isGranted -> {
                isRecording = true
                val intent = voiceNoteViewModel.createSpeechRecognitionIntent(context)
                try {
                    if (intent.resolveActivity(context.packageManager) != null) {
                        speechLauncher.launch(intent)
                    } else {
                        isRecording = false
                        voiceNoteViewModel.setError("未找到语音识别服务，请安装Google应用")
                    }
                } catch (e: Exception) {
                    isRecording = false
                    voiceNoteViewModel.setError("启动语音识别失败: ${e.message}")
                }
            }
            recordAudioPermissionState.status.shouldShowRationale -> {
                showPermissionRationale = true
            }
            else -> {
                recordAudioPermissionState.launchPermissionRequest()
            }
        }
    }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("语音笔记") },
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
            // 录音区域
            Card(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(16.dp)
            ) {
                Column(
                    modifier = Modifier.padding(16.dp),
                    verticalArrangement = Arrangement.spacedBy(16.dp)
                ) {
                    if (isRecording) {
                        RecordingIndicator()
                    } else if (content.isNotBlank()) {
                        Text(
                            text = "当前内容：",
                            style = MaterialTheme.typography.titleSmall
                        )
                        Text(
                            text = content,
                            style = MaterialTheme.typography.bodyMedium,
                            modifier = Modifier
                                .fillMaxWidth()
                                .background(
                                    MaterialTheme.colorScheme.surfaceVariant,
                                    MaterialTheme.shapes.small
                                )
                                .padding(12.dp)
                        )
                    } else {
                        EmptyState(
                            message = "点击下方按钮开始语音笔记",
                            modifier = Modifier.fillMaxWidth()
                        )
                    }
                    
                    // 控制按钮
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.spacedBy(8.dp)
                    ) {
                        Button(
                            onClick = { startRecording() },
                            enabled = !isRecording,
                            modifier = Modifier.weight(1f)
                        ) {
                            Icon(Icons.Default.Mic, contentDescription = null)
                            Spacer(modifier = Modifier.width(8.dp))
                            Text(if (isRecording) "录音中..." else "开始录音")
                        }
                        
                        if (content.isNotBlank() && !isRecording) {
                            OutlinedButton(
                                onClick = { voiceNoteViewModel.saveNote() },
                                enabled = uiState !is com.exobrain.app.ui.viewmodel.VoiceNoteUiState.Saving,
                                modifier = Modifier.weight(1f)
                            ) {
                                Text(if (uiState is com.exobrain.app.ui.viewmodel.VoiceNoteUiState.Saving) "保存中..." else "保存笔记")
                            }
                            
                            OutlinedButton(
                                onClick = {
                                    voiceNoteViewModel.clearContent()
                                },
                                modifier = Modifier.weight(1f)
                            ) {
                                Icon(Icons.Default.Delete, contentDescription = null)
                                Spacer(modifier = Modifier.width(4.dp))
                                Text("清空")
                            }
                        }
                    }
                    
                    // 状态提示
                    when (uiState) {
                        is com.exobrain.app.ui.viewmodel.VoiceNoteUiState.Saved -> {
                            Text(
                                text = "笔记已保存",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.primary
                            )
                        }
                        is com.exobrain.app.ui.viewmodel.VoiceNoteUiState.Error -> {
                            Text(
                                text = (uiState as com.exobrain.app.ui.viewmodel.VoiceNoteUiState.Error).message,
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.error
                            )
                        }
                        else -> {}
                    }
                    
                    // 权限提示
                    if (!recordAudioPermissionState.status.isGranted) {
                        Card(
                            modifier = Modifier.fillMaxWidth(),
                            colors = CardDefaults.cardColors(
                                containerColor = MaterialTheme.colorScheme.surfaceVariant
                            )
                        ) {
                            Row(
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .padding(12.dp),
                                verticalAlignment = Alignment.CenterVertically,
                                horizontalArrangement = Arrangement.spacedBy(8.dp)
                            ) {
                                Icon(
                                    Icons.Default.Mic,
                                    contentDescription = null,
                                    tint = MaterialTheme.colorScheme.primary
                                )
                                Column(modifier = Modifier.weight(1f)) {
                                    Text(
                                        text = "需要录音权限",
                                        style = MaterialTheme.typography.bodyMedium
                                    )
                                    Text(
                                        text = "点击录音按钮将请求录音权限",
                                        style = MaterialTheme.typography.bodySmall,
                                        color = MaterialTheme.colorScheme.onSurfaceVariant
                                    )
                                }
                            }
                        }
                    }
                }
            }
            
            // 最近语音笔记
            if (recentNotes.isNotEmpty()) {
                Text(
                    text = "最近语音笔记",
                    style = MaterialTheme.typography.titleMedium,
                    modifier = Modifier.padding(horizontal = 16.dp, vertical = 8.dp)
                )
                
                LazyColumn(
                    modifier = Modifier
                        .fillMaxSize()
                        .weight(1f),
                    contentPadding = PaddingValues(horizontal = 16.dp, vertical = 8.dp),
                    verticalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    items(recentNotes, key = { it.id }) { note ->
                        VoiceNoteItem(
                            note = note,
                            onClick = { onNoteClick(note.id) }
                        )
                    }
                }
            }
        }
    }
}

@Composable
fun RecordingIndicator() {
    val infiniteTransition = rememberInfiniteTransition(label = "pulse")
    val scale by infiniteTransition.animateFloat(
        initialValue = 1f,
        targetValue = 1.2f,
        animationSpec = infiniteRepeatable(
            animation = tween(1000, easing = FastOutSlowInEasing),
            repeatMode = RepeatMode.Reverse
        ),
        label = "scale"
    )
    
    Row(
        modifier = Modifier.fillMaxWidth(),
        horizontalArrangement = Arrangement.Center,
        verticalAlignment = Alignment.CenterVertically
    ) {
        Box(
            modifier = Modifier
                .size(12.dp)
                .scale(scale)
                .background(
                    MaterialTheme.colorScheme.error,
                    CircleShape
                )
        )
        Spacer(modifier = Modifier.width(8.dp))
        Text(
            text = "正在录音...",
            style = MaterialTheme.typography.bodyLarge,
            color = MaterialTheme.colorScheme.error
        )
    }
}

@Composable
fun VoiceNoteItem(
    note: Note,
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
            Text(
                text = note.title,
                style = MaterialTheme.typography.titleMedium
            )
            if (note.raw.isNotBlank()) {
                Text(
                    text = note.raw.take(100) + if (note.raw.length > 100) "..." else "",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
            if (note.createdAt != null) {
                Text(
                    text = formatTime(note.createdAt),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
        }
    }
}

private fun formatTime(timeStr: String): String {
    return try {
        val date = java.time.Instant.parse(timeStr)
        java.time.format.DateTimeFormatter.ofPattern("yyyy-MM-dd HH:mm")
            .withZone(java.time.ZoneId.systemDefault())
            .format(date)
    } catch (e: Exception) {
        timeStr
    }
}

