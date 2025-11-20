package com.exobrain.app.ui.screen

import androidx.compose.animation.*
import androidx.compose.animation.core.tween
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.*
import androidx.compose.foundation.clickable
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.rememberScrollState
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import com.exobrain.app.data.model.ChatThread
import com.exobrain.app.util.SpeechRecognizerUtil
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.launch
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.StyledOutlinedTextField
import com.exobrain.app.ui.component.StyledPrimaryButton
import com.exobrain.app.ui.component.StyledTopAppBarDefaults
import com.exobrain.app.ui.component.ChatSidebar
import com.exobrain.app.ui.component.formatThreadTime
import com.exobrain.app.data.model.ChatMessage
import com.exobrain.app.ui.viewmodel.ChatViewModel
import com.exobrain.app.data.local.ChatPreferenceManager
import com.exobrain.app.util.TextToSpeechHelper
import android.content.Context
import android.net.ConnectivityManager
import android.net.NetworkCapabilities
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material.icons.filled.VolumeUp
import androidx.compose.material.icons.filled.VolumeOff
import androidx.compose.material.icons.filled.OfflinePin
import androidx.compose.material.icons.filled.Check
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Switch
import androidx.compose.material3.Divider
import androidx.compose.runtime.DisposableEffect
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import android.Manifest
import com.exobrain.app.ui.design.DesignSystem

@Composable
fun ChatScreen(
    onNavigateBack: () -> Unit,
    chatViewModel: ChatViewModel = remember {
        ChatViewModel(com.exobrain.app.data.repository.ChatRepository())
    }
) {
    val context = LocalContext.current
    val uiState by chatViewModel.uiState.collectAsState()
    val messages by chatViewModel.messages.collectAsState()
    val threads by chatViewModel.threads.collectAsState()
    val currentThread by chatViewModel.currentThread.collectAsState()
    val suggestions by chatViewModel.suggestions.collectAsState()
    var inputText by remember { mutableStateOf("") }
    var showRenameDialog by remember { mutableStateOf<ChatThread?>(null) }
    var renameText by remember { mutableStateOf("") }
    var showLLMConfigDialog by remember { mutableStateOf(false) }
    var isSidebarExpanded by remember { mutableStateOf(false) }
    val listState = rememberLazyListState()
    val scope = rememberCoroutineScope()
    
    // LLM配置
    var useLLM by remember { mutableStateOf(ChatPreferenceManager.useLLM(context)) }
    var provider by remember { mutableStateOf(ChatPreferenceManager.getProvider(context)) }
    var model by remember { mutableStateOf(ChatPreferenceManager.getModel(context)) }
    
    // TTS - 延迟初始化，避免阻塞主线程
    var ttsHelper by remember { mutableStateOf<TextToSpeechHelper?>(null) }
    var autoPlayTTS by remember { mutableStateOf(ChatPreferenceManager.autoPlayTTS(context)) }
    var speakingMessageId by remember { mutableStateOf<Long?>(null) }
    var availableVoices by remember { mutableStateOf(emptyList<android.speech.tts.Voice>()) }
    var selectedVoiceURI by remember { mutableStateOf(ChatPreferenceManager.getSelectedVoice(context)) }
    
    // 网络检测 - 初始状态为 true，在后台检查
    var isOnline by remember { mutableStateOf(true) }
    val connectivityManager = remember { context.getSystemService(Context.CONNECTIVITY_SERVICE) as? ConnectivityManager }
    
    // 语音识别 - 延迟初始化
    var speechRecognizer by remember { mutableStateOf<SpeechRecognizerUtil?>(null) }
    var isRecording by remember { mutableStateOf(false) }
    var speechError by remember { mutableStateOf<String?>(null) }
    var partialTranscript by remember { mutableStateOf("") }
    
    // 实时通话相关（需要在使用前声明）
    var isVoiceCallActive by remember { mutableStateOf(false) }
    val voiceCallSpeechQueue = remember { mutableStateListOf<String>() }
    var isProcessingVoiceCall by remember { mutableStateOf(false) }
    var voiceCallRecognizer by remember { mutableStateOf<SpeechRecognizerUtil?>(null) }
    
    // 权限请求相关
    var pendingAction by remember { mutableStateOf<(() -> Unit)?>(null) }
    
    // 请求麦克风权限
    val requestPermissionLauncher = rememberLauncherForActivityResult(
        contract = ActivityResultContracts.RequestPermission()
    ) { isGranted ->
        if (isGranted) {
            // 权限授予后，执行待处理的操作
            pendingAction?.invoke()
            pendingAction = null
        } else {
            // 权限被拒绝
            speechError = "需要麦克风权限才能使用语音功能"
            isRecording = false
            isVoiceCallActive = false
            pendingAction = null
        }
    }
    
    // 快速回复建议（动态加载）
    val quickReplies = remember { mutableStateOf(listOf("你好", "帮我记一下", "明天有什么安排？", "查看我的笔记", "创建提醒")) }
    
    // 更新ViewModel配置
    LaunchedEffect(useLLM, provider, model) {
        chatViewModel.useLLM = useLLM
        chatViewModel.provider = provider
        chatViewModel.model = model
    }
    
    // 延迟初始化TTS和语音识别，避免阻塞主线程
    LaunchedEffect(Unit) {
        // 延迟初始化，让UI先渲染
        kotlinx.coroutines.delay(100)
        
        // 在后台线程初始化TTS
        kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.IO) {
            ttsHelper = TextToSpeechHelper(context)
        }
        
        // 初始化语音识别（延迟执行）
        kotlinx.coroutines.delay(50)
        speechRecognizer = SpeechRecognizerUtil(context)
        voiceCallRecognizer = SpeechRecognizerUtil(context)
        
        // 初始化TTS后加载可用语音
        kotlinx.coroutines.delay(200)
        ttsHelper?.let { helper ->
            if (helper.isReady()) {
                availableVoices = helper.getAvailableVoices()
            if (selectedVoiceURI.isNotEmpty()) {
                availableVoices.find { it.name == selectedVoiceURI }?.let {
                        helper.setVoice(it)
                    }
                }
            }
        }
    }
    
    // 保存配置
    LaunchedEffect(useLLM) {
        ChatPreferenceManager.setUseLLM(context, useLLM)
    }
    LaunchedEffect(provider) {
        ChatPreferenceManager.setProvider(context, provider)
    }
    LaunchedEffect(model) {
        ChatPreferenceManager.setModel(context, model)
    }
    LaunchedEffect(autoPlayTTS) {
        ChatPreferenceManager.setAutoPlayTTS(context, autoPlayTTS)
    }
    LaunchedEffect(selectedVoiceURI) {
        ChatPreferenceManager.setSelectedVoice(context, selectedVoiceURI)
        availableVoices.find { it.name == selectedVoiceURI }?.let {
            ttsHelper?.setVoice(it)
        }
    }
    
    // 延迟加载数据，避免阻塞UI渲染
    LaunchedEffect(Unit) {
        // 先让UI渲染，再加载数据
        kotlinx.coroutines.delay(50)
        chatViewModel.loadThreads()
        chatViewModel.loadSuggestions(10)
    }
    
    // 监听建议更新
    LaunchedEffect(suggestions) {
        if (suggestions.isNotEmpty()) {
            quickReplies.value = suggestions.take(10)
        }
    }
    
    // 网络状态检测 - 在后台线程执行
    LaunchedEffect(Unit) {
        // 在后台线程检查网络状态，避免阻塞主线程
        kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.IO) {
        isOnline = checkNetworkAvailable(connectivityManager)
        }
    }
    
    // 自动播放TTS
    LaunchedEffect(messages) {
        if (autoPlayTTS && ttsHelper?.isReady() == true && messages.isNotEmpty()) {
            val lastMessage = messages.last()
            if (lastMessage.role == "assistant" && lastMessage.content.isNotBlank() && speakingMessageId != lastMessage.id) {
                speakingMessageId = lastMessage.id
                ttsHelper?.speak(
                    text = lastMessage.content,
                    onEnd = { speakingMessageId = null }
                )
            }
        }
    }
    
    LaunchedEffect(messages.size) {
        if (messages.isNotEmpty()) {
            scope.launch {
                listState.animateScrollToItem(messages.size - 1)
            }
        }
    }
    
    // 处理实时通话队列（需要先定义）
    suspend fun processVoiceCallQueue() {
        if (isProcessingVoiceCall || voiceCallSpeechQueue.isEmpty()) {
            return
        }
        
        isProcessingVoiceCall = true
        
        while (voiceCallSpeechQueue.isNotEmpty() && isVoiceCallActive) {
            val text = voiceCallSpeechQueue.removeAt(0)
            if (text.isBlank()) {
                continue
            }
            
            try {
                // 使用流式API发送消息
                val actualUseLLM = if (!isOnline) false else useLLM
                
                var accumulatedContent = ""
                
                // 暂停语音识别（避免识别到AI的声音）
                if (voiceCallRecognizer?.isRecognizing() == true) {
                    voiceCallRecognizer?.stopListening()
                }
                
                // 使用ViewModel发送消息（这会自动添加到消息列表）
                chatViewModel.sendMessage(text, useStream = true, actualUseLLM, provider, model)
                
                // 等待AI回答（通过监听messages变化）
                var aiMessageReceived = false
                var aiMessageContent = ""
                
                // 等待一段时间让消息处理
                kotlinx.coroutines.delay(1000)
                
                // 从消息列表中获取AI回答（简化处理）
                val lastMessages = chatViewModel.messages.value
                if (lastMessages.isNotEmpty()) {
                    val lastMsg = lastMessages.last()
                    if (lastMsg.role == "assistant") {
                        aiMessageContent = lastMsg.content
                        aiMessageReceived = true
                    }
                }
                
                // 如果没有收到AI回答，等待更长时间
                if (!aiMessageReceived) {
                    kotlinx.coroutines.delay(2000)
                    val updatedMessages = chatViewModel.messages.value
                    if (updatedMessages.isNotEmpty()) {
                        val lastMsg = updatedMessages.last()
                        if (lastMsg.role == "assistant") {
                            aiMessageContent = lastMsg.content
                        }
                    }
                }
                
                accumulatedContent = aiMessageContent
                
                // 播放AI回答
                val currentTtsHelper = ttsHelper
                if (isVoiceCallActive && currentTtsHelper?.isReady() == true && accumulatedContent.isNotBlank()) {
                    val cleanText = accumulatedContent
                        .replace(Regex("<[^>]*>"), "")
                        .replace("&nbsp;", " ")
                        .replace("&amp;", "&")
                        .replace("&lt;", "<")
                        .replace("&gt;", ">")
                        .trim()
                    
                    if (cleanText.isNotEmpty()) {
                        kotlinx.coroutines.delay(300)
                        
                        currentTtsHelper.speak(
                            text = cleanText,
                            onEnd = {
                                // AI回答播放完成，恢复语音识别
                                if (isVoiceCallActive && voiceCallRecognizer?.isRecognizing() != true) {
                                    scope.launch {
                                        kotlinx.coroutines.delay(200)
                                        voiceCallRecognizer?.startListening(
                                            onResult = { result ->
                                                if (result.isNotBlank()) {
                                                    voiceCallSpeechQueue.add(result.trim())
                                                    if (!isProcessingVoiceCall) {
                                                        scope.launch {
                                                            processVoiceCallQueue()
                                                        }
                                                    }
                                                }
                                            },
                                            onError = { error ->
                                                if (error == "权限不足") {
                                                    isVoiceCallActive = false
                                                }
                                            },
                                            onPartialResult = { partial ->
                                                partialTranscript = partial ?: "正在聆听..."
                                            },
                                            continuous = true
                                        )
                                    }
                                }
                            }
                        )
                    }
                }
                
            } catch (e: Exception) {
                // 处理错误
            }
        }
        
        isProcessingVoiceCall = false
        
        // 如果队列中还有消息，继续处理
        if (voiceCallSpeechQueue.isNotEmpty() && isVoiceCallActive) {
            processVoiceCallQueue()
        }
    }
    
    // 实际启动实时通话的逻辑（提取为函数，避免重复）
    fun doStartVoiceCall() {
        isVoiceCallActive = true
        isProcessingVoiceCall = false
        voiceCallSpeechQueue.clear()
        
        // 启动连续语音识别
        voiceCallRecognizer?.startListening(
            onResult = { text ->
                if (text.isNotBlank()) {
                    voiceCallSpeechQueue.add(text.trim())
                    if (!isProcessingVoiceCall) {
                        scope.launch {
                            processVoiceCallQueue()
                        }
                    }
                }
            },
            onError = { error ->
                // 某些错误可以忽略（如无匹配结果）
                if (error != "无匹配结果" && error != "语音超时") {
                    // 严重错误，停止通话
                    if (error == "权限不足") {
                        isVoiceCallActive = false
                    }
                }
            },
            onPartialResult = { partial ->
                partialTranscript = partial ?: "正在聆听..."
            },
            continuous = true
        )
    }
    
    // 启动实时通话
    fun startVoiceCall() {
        if (speechRecognizer == null || voiceCallRecognizer == null || ttsHelper == null) {
            return
        }
        
        if (!speechRecognizer!!.isAvailable() || !ttsHelper!!.isReady() || !useLLM) {
            return
        }
        
        if (isVoiceCallActive) {
            return
        }
        
        if (!speechRecognizer!!.hasPermission()) {
            // 请求麦克风权限
            pendingAction = {
                doStartVoiceCall()
            }
            requestPermissionLauncher.launch(Manifest.permission.RECORD_AUDIO)
            return
        }
        
        // 有权限，直接启动
        doStartVoiceCall()
    }
    
    // 停止实时通话
    fun stopVoiceCall() {
        isVoiceCallActive = false
        voiceCallRecognizer?.stopAndRelease()
        ttsHelper?.stop()
        voiceCallSpeechQueue.clear()
        isProcessingVoiceCall = false
        partialTranscript = ""
    }
    
    // 组件销毁时释放资源
    DisposableEffect(Unit) {
        onDispose {
            if (isVoiceCallActive) {
                stopVoiceCall()
            }
            // 释放TTS资源
            ttsHelper?.release()
            // 释放语音识别资源
            speechRecognizer?.release()
            voiceCallRecognizer?.release()
        }
    }
    
    // 可展开侧边栏布局（覆盖模式）
    Box(modifier = Modifier.fillMaxSize()) {
        // 主内容区域（始终占满全屏）
        Box(modifier = Modifier.fillMaxSize()) {
        Scaffold(
            topBar = {
                TopAppBar(
                    title = { 
                        Column {
                            Text(
                                text = currentThread?.title ?: "AI聊天",
                                style = MaterialTheme.typography.titleLarge,
                                fontWeight = FontWeight.Bold
                            )
                        }
                    },
                    navigationIcon = {
                        // 汉堡菜单图标，用于展开/隐藏侧边栏
                        IconButton(onClick = { isSidebarExpanded = !isSidebarExpanded }) {
                            Icon(Icons.Default.Menu, contentDescription = "菜单")
                        }
                    },
                    actions = {
                        // 网络状态指示
                        if (!isOnline) {
                            Icon(
                                Icons.Default.OfflinePin,
                                contentDescription = "离线模式",
                                tint = MaterialTheme.colorScheme.error,
                                modifier = Modifier
                                    .padding(end = 4.dp)
                                    .size(20.dp)
                            )
                            }
                        // LLM模式指示（简化显示）
                        Text(
                            text = if (useLLM) "Agent" else "本地",
                            style = MaterialTheme.typography.labelSmall,
                            color = if (useLLM) {
                                MaterialTheme.colorScheme.primary
                            } else {
                                MaterialTheme.colorScheme.secondary
                            },
                            modifier = Modifier
                                .align(Alignment.CenterVertically)
                                .padding(end = DesignSystem.Spacing.SM)
                        )
                        // 实时通话按钮（需要语音识别、TTS和LLM支持）
                        if (speechRecognizer?.isAvailable() == true && ttsHelper?.isReady() == true && useLLM) {
                            IconButton(
                                onClick = {
                                    if (isVoiceCallActive) {
                                        stopVoiceCall()
                                    } else {
                                        startVoiceCall()
                                    }
                                }
                            ) {
                                Icon(
                                    imageVector = if (isVoiceCallActive) Icons.Default.Phone else Icons.Default.PhoneEnabled,
                                    contentDescription = if (isVoiceCallActive) "结束通话" else "实时通话",
                                    tint = if (isVoiceCallActive) {
                                        MaterialTheme.colorScheme.error
                                    } else {
                                        MaterialTheme.colorScheme.primary
                                    },
                                    modifier = Modifier.size(24.dp)
                                )
                        }
                        }
                        IconButton(onClick = { showLLMConfigDialog = true }) {
                            Icon(Icons.Default.Settings, contentDescription = "LLM配置")
                        }
                        IconButton(onClick = { chatViewModel.createThread() }) {
                            Icon(Icons.Default.Add, contentDescription = "新建对话")
                        }
                    },
                    colors = StyledTopAppBarDefaults.topAppBarColors
                )
            },
            content = { padding ->
            // LLM配置对话框
            if (showLLMConfigDialog) {
                LLMConfigDialog(
                    useLLM = useLLM,
                    provider = provider,
                    model = model,
                    autoPlayTTS = autoPlayTTS,
                    availableVoices = availableVoices,
                    selectedVoiceURI = selectedVoiceURI,
                    onUseLLMChange = { useLLM = it },
                    onProviderChange = { provider = it },
                    onModelChange = { model = it },
                    onAutoPlayTTSChange = { autoPlayTTS = it },
                    onVoiceChange = { selectedVoiceURI = it },
                    onTestVoice = { voice ->
                        ttsHelper?.speak("你好，这是音色试听。", onEnd = {})
                    },
                    onDismiss = { showLLMConfigDialog = false }
                )
            }
            
            // 重命名对话框
            if (showRenameDialog != null) {
                val thread = showRenameDialog!!
                var renameInput by remember { mutableStateOf(thread.title ?: "") }
                AlertDialog(
                    onDismissRequest = { showRenameDialog = null },
                    title = { Text("重命名对话") },
                    text = {
                        StyledOutlinedTextField(
                            value = renameInput,
                            onValueChange = { renameInput = it },
                            label = { Text("对话标题") },
                            modifier = Modifier.fillMaxWidth()
                        )
                    },
                    confirmButton = {
                        StyledPrimaryButton(
                            onClick = {
                                if (renameInput.isNotBlank()) {
                                    chatViewModel.renameThread(thread.id, renameInput)
                                    showRenameDialog = null
                                }
                            },
                            enabled = renameInput.isNotBlank()
                        ) {
                            Text("保存")
                        }
                    },
                    dismissButton = {
                        TextButton(onClick = { showRenameDialog = null }) {
                            Text("取消")
                        }
                    }
                )
            }
            
            Column(
                modifier = Modifier.fillMaxSize()
        ) {
            // 消息列表
            LazyColumn(
                state = listState,
                modifier = Modifier
                    .weight(1f)
                    .fillMaxWidth(),
                    contentPadding = PaddingValues(
                        start = DesignSystem.ContentPadding.horizontal,
                        end = DesignSystem.ContentPadding.horizontal,
                        top = DesignSystem.Spacing.MD,
                        bottom = DesignSystem.Spacing.MD + padding.calculateBottomPadding()
                    ),
                    verticalArrangement = Arrangement.spacedBy(DesignSystem.ListSpacing.item)
            ) {
                if (messages.isEmpty()) {
                    item {
                            Box(
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .heightIn(max = 300.dp)
                                    .padding(horizontal = DesignSystem.ContentPadding.horizontal),
                                contentAlignment = Alignment.Center
                            ) {
                        EmptyState(
                            message = "开始与AI对话吧！\n输入消息开始聊天",
                            icon = Icons.Default.ChatBubble,
                            modifier = Modifier
                                .fillMaxWidth()
                                        .wrapContentHeight()
                        )
                            }
                    }
                } else {
                    items(
                        items = messages,
                        key = { it.id }
                    ) { message ->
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
                            ChatMessageItem(
                                message = message,
                                onEdit = { chatViewModel.updateMessage(message.id, it) },
                                onDelete = { chatViewModel.deleteMessage(message.id) },
                                onSpeak = if (message.role == "assistant" && ttsHelper?.isReady() == true) {
                                    { text ->
                                        if (speakingMessageId == message.id && ttsHelper?.isSpeaking() == true) {
                                            ttsHelper?.stop()
                                            speakingMessageId = null
                                        } else {
                                            speakingMessageId = message.id
                                            ttsHelper?.speak(
                                                text = text,
                                                onEnd = { speakingMessageId = null },
                                                onError = { speakingMessageId = null }
                                            )
                                        }
                                    }
                                } else null,
                                isSpeaking = speakingMessageId == message.id && ttsHelper?.isSpeaking() == true
                            )
                        }
                    }
                }
                
                // 加载指示器
                if (uiState is com.exobrain.app.ui.viewmodel.ChatUiState.Loading) {
                    item {
                        Box(
                            modifier = Modifier
                                .fillMaxWidth()
                                .padding(16.dp),
                            contentAlignment = Alignment.Center
                        ) {
                            CircularProgressIndicator(modifier = Modifier.size(24.dp))
                        }
                    }
                }
            }
            
                // 快速回复（使用动态建议）
                if (messages.isEmpty() && quickReplies.value.isNotEmpty()) {
                QuickRepliesBar(
                        replies = quickReplies.value,
                    onReplyClick = { reply ->
                        inputText = reply
                            // 检测离线模式，离线时强制使用本地规则
                            val actualUseLLM = if (!isOnline) false else useLLM
                            chatViewModel.sendMessage(reply, useStream = true, actualUseLLM, provider, model)
                        inputText = ""
                    }
                )
            }
            
            // 输入框
                Box(
                    modifier = Modifier
                        .fillMaxWidth()
                        .heightIn(max = 200.dp)
                ) {
            ChatInputBar(
                text = inputText,
                onTextChange = { inputText = it },
                onSend = {
                    if (inputText.isNotBlank()) {
                        // 检测离线模式，离线时强制使用本地规则
                        val actualUseLLM = if (!isOnline) false else useLLM
                        chatViewModel.sendMessage(inputText, useStream = true, actualUseLLM, provider, model)
                        inputText = ""
                    }
                },
                onVoiceClick = {
                    if (!isRecording) {
                        // 检查权限
                        val currentRecognizer = speechRecognizer
                        if (currentRecognizer == null || !currentRecognizer.hasPermission()) {
                            // 请求权限
                            pendingAction = {
                                // 权限授予后启动语音识别
                                val recognizer = speechRecognizer
                                if (recognizer != null) {
                                    isRecording = true
                                    speechError = null
                                    partialTranscript = ""
                                    recognizer.startListening(
                                        onResult = { result ->
                                            inputText = result
                                            isRecording = false
                                        },
                                        onError = { error ->
                                            speechError = error
                                            isRecording = false
                                        },
                                        onPartialResult = { partial ->
                                            partialTranscript = partial
                                        }
                                    )
                                }
                            }
                            requestPermissionLauncher.launch(Manifest.permission.RECORD_AUDIO)
                            return@ChatInputBar
                        }
                        
                        // 有权限，直接启动语音识别
                        isRecording = true
                        speechError = null
                        partialTranscript = ""
                        currentRecognizer.startListening(
                            onResult = { result ->
                                inputText = result
                                isRecording = false
                            },
                            onError = { error ->
                                speechError = error
                                isRecording = false
                            },
                            onPartialResult = { partial ->
                                partialTranscript = partial
                            }
                        )
                    } else {
                        // 用户主动停止录音，清除错误提示
                        speechRecognizer?.stopListening()
                        isRecording = false
                        speechError = null
                        partialTranscript = ""
                    }
                },
                isRecording = isRecording,
                partialTranscript = partialTranscript,
                speechError = speechError,
                enabled = uiState !is com.exobrain.app.ui.viewmodel.ChatUiState.Loading
            )
        }
                
                // 实时通话状态提示
            if (isVoiceCallActive) {
                Surface(
                    modifier = Modifier.fillMaxWidth(),
                    color = MaterialTheme.colorScheme.primaryContainer.copy(alpha = 0.3f)
                ) {
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .padding(12.dp),
                        horizontalArrangement = Arrangement.spacedBy(8.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Icon(
                            Icons.Default.Phone,
                            contentDescription = null,
                            tint = MaterialTheme.colorScheme.primary,
                            modifier = Modifier.size(20.dp)
                        )
                        Text(
                            "实时通话中...",
                            style = MaterialTheme.typography.bodyMedium,
                            color = MaterialTheme.colorScheme.onPrimaryContainer,
                            fontWeight = FontWeight.Bold
                        )
                        if (partialTranscript.isNotEmpty()) {
                            Spacer(modifier = Modifier.width(8.dp))
                            Text(
                                partialTranscript,
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onPrimaryContainer.copy(alpha = 0.7f)
                            )
                        }
                        if (isProcessingVoiceCall) {
                            Spacer(modifier = Modifier.width(8.dp))
                            CircularProgressIndicator(
                                modifier = Modifier.size(16.dp),
                                strokeWidth = 2.dp,
                                color = MaterialTheme.colorScheme.primary
                            )
                            Text(
                                "AI正在回答...",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onPrimaryContainer.copy(alpha = 0.7f)
                            )
                        }
                    }
                }
            }
            
            // 语音识别状态提示（在输入框下方，非实时通话模式）
            if ((isRecording || partialTranscript.isNotEmpty() || speechError != null) && !isVoiceCallActive) {
                Surface(
                    modifier = Modifier.fillMaxWidth(),
                    color = if (speechError != null) {
                        MaterialTheme.colorScheme.errorContainer
                    } else {
                        MaterialTheme.colorScheme.primaryContainer
                    }
                ) {
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .padding(8.dp),
                        horizontalArrangement = Arrangement.spacedBy(8.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        if (isRecording) {
                            CircularProgressIndicator(
                                modifier = Modifier.size(16.dp),
                                strokeWidth = 2.dp
                            )
                        }
                        Text(
                            speechError ?: partialTranscript.ifEmpty { "正在聆听..." },
                            style = MaterialTheme.typography.bodySmall,
                            color = if (speechError != null) {
                                MaterialTheme.colorScheme.onErrorContainer
                            } else {
                                MaterialTheme.colorScheme.onPrimaryContainer
                            }
                        )
                    }
                }
            }
            }
            }
        )
        }
        
        // 遮罩层（侧边栏展开时显示）
        if (isSidebarExpanded) {
            Surface(
                modifier = Modifier
                    .fillMaxSize()
                    .clickable { isSidebarExpanded = false },
                color = MaterialTheme.colorScheme.scrim.copy(alpha = 0.5f)
            ) {}
        }
        
        // 左侧侧边栏（覆盖在主内容上）
        ChatSidebar(
            threads = threads,
            currentThreadId = currentThread?.id,
            isExpanded = isSidebarExpanded,
            onToggleExpand = { isSidebarExpanded = !isSidebarExpanded },
            onThreadSelect = { threadId ->
                chatViewModel.selectThread(threadId)
                isSidebarExpanded = false // 选择后自动隐藏侧边栏
            },
            onThreadRename = { thread ->
                renameText = thread.title ?: ""
                showRenameDialog = thread
            },
            onThreadDelete = { threadId ->
                chatViewModel.deleteThread(threadId)
            },
            onNewThread = {
                chatViewModel.createThread()
            }
        )
    }
}

@Composable
fun ChatMessageItem(
    message: ChatMessage,
    onEdit: (String) -> Unit = {},
    onDelete: () -> Unit = {},
    onSpeak: ((String) -> Unit)? = null,
    isSpeaking: Boolean = false
) {
    val isUser = message.role == "user"
    var showEditDialog by remember { mutableStateOf(false) }
    var editText by remember { mutableStateOf(message.content) }
    
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 8.dp, vertical = 4.dp),
        horizontalArrangement = if (isUser) Arrangement.End else Arrangement.Start
    ) {
        Card(
            modifier = Modifier.widthIn(max = 280.dp),
            shape = RoundedCornerShape(
                topStart = 16.dp,
                topEnd = 16.dp,
                bottomStart = if (isUser) 4.dp else 16.dp,
                bottomEnd = if (isUser) 16.dp else 4.dp
            ),
            colors = CardDefaults.cardColors(
                containerColor = if (isUser) {
                    MaterialTheme.colorScheme.primaryContainer
                } else {
                    MaterialTheme.colorScheme.surfaceVariant
                }
            ),
            elevation = CardDefaults.cardElevation(
                defaultElevation = 2.dp,
                pressedElevation = 4.dp
            )
        ) {
            Column(
                modifier = Modifier.padding(12.dp)
            ) {
                // 格式化消息内容（支持换行）
                val formattedContent = formatMessage(message.content)
                Column {
                    formattedContent.split("\n").forEach { line ->
                Text(
                            text = line,
                    style = MaterialTheme.typography.bodyMedium,
                    color = if (isUser) {
                        MaterialTheme.colorScheme.onPrimaryContainer
                    } else {
                        MaterialTheme.colorScheme.onSurfaceVariant
                    }
                )
                    }
                }
                
                // 显示编辑标记
                if (!isUser && message.editCount > 0) {
                    Spacer(modifier = Modifier.height(4.dp))
                    Text(
                        text = "已编辑${if (message.editCount > 0) "(${message.editCount}次)" else ""}",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant.copy(alpha = 0.6f)
                    )
                }
                
                // AI消息显示播放按钮
                if (!isUser && onSpeak != null) {
                    Spacer(modifier = Modifier.height(8.dp))
                    Row(
                        horizontalArrangement = Arrangement.Start,
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        IconButton(
                            onClick = { onSpeak(message.content) },
                            modifier = Modifier.size(32.dp)
                        ) {
                            Icon(
                                imageVector = if (isSpeaking) Icons.Default.VolumeOff else Icons.Default.VolumeUp,
                                contentDescription = if (isSpeaking) "停止播放" else "播放",
                                modifier = Modifier.size(20.dp),
                                tint = if (isSpeaking) {
                                    MaterialTheme.colorScheme.error
                                } else {
                                    MaterialTheme.colorScheme.primary
                                }
                            )
                        }
                        if (isSpeaking) {
                            Text(
                                "正在播放...",
                                style = MaterialTheme.typography.labelSmall,
                                color = MaterialTheme.colorScheme.primary,
                                modifier = Modifier.padding(start = 4.dp)
                            )
                        }
                    }
                }
                
                // 用户消息显示操作按钮（使用图标按钮）
                if (isUser) {
                    Spacer(modifier = Modifier.height(8.dp))
                    Row(
                        horizontalArrangement = Arrangement.End,
                        verticalAlignment = Alignment.CenterVertically,
                        modifier = Modifier.fillMaxWidth()
                    ) {
                        IconButton(
                            onClick = { showEditDialog = true },
                            modifier = Modifier.size(32.dp)
                        ) {
                            Icon(
                                Icons.Default.Edit,
                                contentDescription = "编辑",
                                modifier = Modifier.size(18.dp),
                                tint = MaterialTheme.colorScheme.primary
                            )
                        }
                        IconButton(
                            onClick = { onDelete() },
                            modifier = Modifier.size(32.dp)
                        ) {
                            Icon(
                                Icons.Default.Delete,
                                contentDescription = "删除",
                                modifier = Modifier.size(18.dp),
                                tint = MaterialTheme.colorScheme.error
                            )
                        }
                    }
                }
            }
        }
    }
    
    // 编辑对话框
    if (showEditDialog) {
        AlertDialog(
            onDismissRequest = { showEditDialog = false },
            title = { Text("编辑消息") },
            text = {
                StyledOutlinedTextField(
                    value = editText,
                    onValueChange = { editText = it },
                    label = { Text("消息内容") },
                    modifier = Modifier.fillMaxWidth(),
                    singleLine = false,
                    minLines = 3
                )
            },
            confirmButton = {
                StyledPrimaryButton(
                    onClick = {
                        if (editText.isNotBlank()) {
                            onEdit(editText)
                            showEditDialog = false
                        }
                    },
                    enabled = editText.isNotBlank()
                ) {
                    Text("保存")
                }
            },
            dismissButton = {
                TextButton(onClick = { showEditDialog = false }) {
                    Text("取消")
                }
            }
        )
    }
}

@Composable
fun ChatThreadsDrawer(
    threads: List<ChatThread>,
    currentThreadId: Long?,
    onThreadSelect: (Long) -> Unit,
    onThreadRename: (ChatThread) -> Unit,
    onThreadDelete: (Long) -> Unit,
    onNewThread: () -> Unit,
    onClose: () -> Unit
) {
    Surface(
        modifier = Modifier.fillMaxSize(),
        color = MaterialTheme.colorScheme.surface
) {
    Column(modifier = Modifier.fillMaxSize()) {
        // 标题栏
            Surface(
                modifier = Modifier.fillMaxWidth(),
                color = MaterialTheme.colorScheme.surfaceVariant.copy(alpha = 0.3f),
                shadowElevation = 2.dp
            ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                        .padding(horizontal = 16.dp, vertical = 12.dp),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically
        ) {
            Text(
                "对话列表",
                style = MaterialTheme.typography.titleLarge,
                        fontWeight = FontWeight.Bold,
                        color = MaterialTheme.colorScheme.onSurface
            )
            IconButton(onClick = onClose) {
                        Icon(
                            Icons.Default.Close, 
                            contentDescription = "关闭",
                            tint = MaterialTheme.colorScheme.onSurface
                        )
                    }
            }
        }
        
        // 新建按钮
            StyledPrimaryButton(
            onClick = onNewThread,
            modifier = Modifier
                .fillMaxWidth()
                    .padding(horizontal = 16.dp, vertical = 12.dp)
        ) {
                Icon(
                    Icons.Default.Add, 
                    contentDescription = null, 
                    modifier = Modifier.size(20.dp)
                )
            Spacer(modifier = Modifier.width(8.dp))
            Text("新建对话")
        }
        
            Divider(
                thickness = 1.dp,
                color = MaterialTheme.colorScheme.outline.copy(alpha = 0.2f)
            )
        
        // 线程列表
        LazyColumn(
                modifier = Modifier.weight(1f),
                contentPadding = PaddingValues(vertical = DesignSystem.Spacing.SM)
        ) {
            if (threads.isEmpty()) {
                item {
                        EmptyState(
                            message = "暂无对话\n点击上方按钮创建第一个对话",
                            icon = Icons.Default.ChatBubble,
                            actionLabel = "新建对话",
                            onAction = onNewThread,
                        modifier = Modifier
                            .fillMaxWidth()
                                .padding(32.dp)
                        )
                }
            } else {
                items(threads, key = { it.id }) { thread ->
                    var showMenu by remember { mutableStateOf(false) }
                        val isSelected = thread.id == currentThreadId
                    
                        Surface(
                        modifier = Modifier
                            .fillMaxWidth()
                                .padding(horizontal = 12.dp, vertical = 4.dp)
                            .clickable { onThreadSelect(thread.id) },
                            color = if (isSelected) {
                                MaterialTheme.colorScheme.primaryContainer.copy(alpha = 0.5f)
                            } else {
                                MaterialTheme.colorScheme.surface
                            },
                            shape = RoundedCornerShape(12.dp),
                            shadowElevation = if (isSelected) 2.dp else 0.dp,
                            tonalElevation = if (isSelected) 1.dp else 0.dp
                    ) {
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                    .padding(horizontal = 16.dp, vertical = 14.dp),
                            horizontalArrangement = Arrangement.SpaceBetween,
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                                Column(
                                    modifier = Modifier
                                        .weight(1f)
                                        .padding(end = 8.dp)
                                ) {
                                Text(
                                    thread.title ?: "未命名对话",
                                        style = MaterialTheme.typography.titleMedium,
                                        fontWeight = if (isSelected) FontWeight.Bold else FontWeight.Normal,
                                        color = if (isSelected) {
                                            MaterialTheme.colorScheme.onPrimaryContainer
                                        } else {
                                            MaterialTheme.colorScheme.onSurface
                                        },
                                        maxLines = 1,
                                        overflow = androidx.compose.ui.text.style.TextOverflow.Ellipsis
                                )
                                    Spacer(modifier = Modifier.height(4.dp))
                                Text(
                                        formatThreadTime(thread.updatedAt ?: thread.createdAt),
                                    style = MaterialTheme.typography.bodySmall,
                                        color = if (isSelected) {
                                            MaterialTheme.colorScheme.onPrimaryContainer.copy(alpha = 0.7f)
                                        } else {
                                            MaterialTheme.colorScheme.onSurfaceVariant
                                        }
                                )
                            }
                            
                            Box {
                                    IconButton(
                                        onClick = { showMenu = true },
                                        modifier = Modifier.size(40.dp)
                                    ) {
                                        Icon(
                                            Icons.Default.MoreVert, 
                                            contentDescription = "更多",
                                            modifier = Modifier.size(20.dp),
                                            tint = MaterialTheme.colorScheme.onSurfaceVariant
                                        )
                                }
                                
                                DropdownMenu(
                                    expanded = showMenu,
                                    onDismissRequest = { showMenu = false }
                                ) {
                                    DropdownMenuItem(
                                        text = { Text("重命名") },
                                        onClick = {
                                            onThreadRename(thread)
                                            showMenu = false
                                        },
                                        leadingIcon = {
                                                Icon(
                                                    Icons.Default.Edit, 
                                                    contentDescription = null,
                                                    modifier = Modifier.size(20.dp)
                                                )
                                        }
                                    )
                                    DropdownMenuItem(
                                            text = { 
                                                Text(
                                                    "删除",
                                                    color = MaterialTheme.colorScheme.error
                                                ) 
                                            },
                                        onClick = {
                                            onThreadDelete(thread.id)
                                            showMenu = false
                                        },
                                        leadingIcon = {
                                                Icon(
                                                    Icons.Default.Delete, 
                                                    contentDescription = null,
                                                    tint = MaterialTheme.colorScheme.error,
                                                    modifier = Modifier.size(20.dp)
                                                )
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
    }
}

/**
 * 格式化线程时间
 */
fun formatThreadTime(timeStr: String?): String {
    if (timeStr == null || timeStr.isEmpty()) return ""
    return try {
        val instant = java.time.Instant.parse(timeStr)
        val now = java.time.Instant.now()
        val duration = java.time.Duration.between(instant, now)
        
        when {
            duration.toMinutes() < 1 -> "刚刚"
            duration.toMinutes() < 60 -> "${duration.toMinutes()}分钟前"
            duration.toHours() < 24 -> "${duration.toHours()}小时前"
            duration.toDays() < 7 -> "${duration.toDays()}天前"
            else -> {
                val formatter = java.time.format.DateTimeFormatter.ofPattern("MM-dd")
                    .withZone(java.time.ZoneId.systemDefault())
                formatter.format(instant)
            }
        }
    } catch (e: Exception) {
        timeStr
    }
}

@Composable
fun QuickRepliesBar(
    replies: List<String>,
    onReplyClick: (String) -> Unit
) {
    Surface(
        modifier = Modifier.fillMaxWidth(),
        color = MaterialTheme.colorScheme.surfaceVariant.copy(alpha = 0.5f)
    ) {
        Column(
            modifier = Modifier.padding(vertical = 8.dp)
        ) {
            Text(
                "快速回复：",
                style = MaterialTheme.typography.labelSmall,
                modifier = Modifier.padding(horizontal = 16.dp, vertical = 4.dp),
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )
            Row(
                modifier = Modifier
                    .horizontalScroll(rememberScrollState())
                    .padding(horizontal = 8.dp),
                horizontalArrangement = Arrangement.spacedBy(8.dp)
            ) {
                replies.forEach { reply ->
                    FilterChip(
                        selected = false,
                        onClick = { onReplyClick(reply) },
                        label = { Text(reply, style = MaterialTheme.typography.labelSmall) }
                    )
                }
            }
        }
    }
}

@Composable
fun ChatInputBar(
    text: String,
    onTextChange: (String) -> Unit,
    onSend: () -> Unit,
    onVoiceClick: () -> Unit = {},
    isRecording: Boolean = false,
    partialTranscript: String = "",
    speechError: String? = null,
    enabled: Boolean = true
) {
    Column {
        Surface(
            modifier = Modifier.fillMaxWidth(),
            shadowElevation = 8.dp
        ) {
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(horizontal = 12.dp, vertical = 8.dp),
                horizontalArrangement = Arrangement.spacedBy(8.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                // 语音输入按钮（独立显示）
                IconButton(
                    onClick = onVoiceClick,
                    enabled = enabled,
                    modifier = Modifier.size(48.dp)
                ) {
                    Icon(
                        imageVector = if (isRecording) Icons.Default.Mic else Icons.Default.MicNone,
                        contentDescription = "语音输入",
                        modifier = Modifier.size(24.dp),
                        tint = if (isRecording) {
                            MaterialTheme.colorScheme.error
                        } else {
                            MaterialTheme.colorScheme.onSurface.copy(alpha = 0.7f)
                        }
                    )
                }
                
                // 输入框
                StyledOutlinedTextField(
                    value = text,
                    onValueChange = onTextChange,
                    modifier = Modifier
                        .weight(1f)
                        .heightIn(min = 48.dp, max = 120.dp),
                    placeholder = { 
                        Text(
                            text = if (isRecording) "正在聆听..." else "输入消息...",
                            color = if (isRecording) {
                                MaterialTheme.colorScheme.primary
                            } else {
                                MaterialTheme.colorScheme.onSurfaceVariant.copy(alpha = 0.6f)
                            }
                        )
                    },
                    enabled = enabled && !isRecording,
                    singleLine = false,
                    minLines = 1,
                    maxLines = 4,
                    trailingIcon = {
                        if (text.isNotBlank() && !isRecording) {
                            IconButton(
                                onClick = onSend,
                                enabled = enabled && text.isNotBlank()
                            ) {
                                Icon(
                                    imageVector = Icons.Default.Send,
                                    contentDescription = "发送",
                                    modifier = Modifier.size(24.dp),
                                    tint = if (enabled && text.isNotBlank()) {
                                        MaterialTheme.colorScheme.primary
                                    } else {
                                        MaterialTheme.colorScheme.onSurface.copy(alpha = 0.38f)
                                    }
                                )
                            }
                        }
                    }
                )
            }
        }
    }
        }
        
/**
 * 格式化消息内容（支持换行和基本格式化）
 */
fun formatMessage(text: String): String {
    // 基本格式化：移除HTML标签（如果有），保留换行
    return text
        .replace("&nbsp;", " ")
        .replace("<br/>", "\n")
        .replace("<br>", "\n")
        .replace("<p>", "")
        .replace("</p>", "\n")
        .trim()
}

/**
 * 检查网络是否可用
 */
fun checkNetworkAvailable(connectivityManager: ConnectivityManager?): Boolean {
    if (connectivityManager == null) return false
    if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.M) {
        val network = connectivityManager.activeNetwork ?: return false
        val capabilities = connectivityManager.getNetworkCapabilities(network) ?: return false
        return capabilities.hasCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET) &&
               capabilities.hasCapability(NetworkCapabilities.NET_CAPABILITY_VALIDATED)
                } else {
        @Suppress("DEPRECATION")
        val networkInfo = connectivityManager.activeNetworkInfo
        return networkInfo?.isConnected == true
    }
}

/**
 * LLM配置对话框
 */
@Composable
fun LLMConfigDialog(
    useLLM: Boolean,
    provider: String,
    model: String,
    autoPlayTTS: Boolean,
    availableVoices: List<android.speech.tts.Voice>,
    selectedVoiceURI: String,
    onUseLLMChange: (Boolean) -> Unit,
    onProviderChange: (String) -> Unit,
    onModelChange: (String) -> Unit,
    onAutoPlayTTSChange: (Boolean) -> Unit,
    onVoiceChange: (String) -> Unit,
    onTestVoice: (android.speech.tts.Voice) -> Unit,
    onDismiss: () -> Unit
) {
    var providerInput by remember { mutableStateOf(provider) }
    var modelInput by remember { mutableStateOf(model) }
    
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text("LLM配置") },
        text = {
            Column(
                    modifier = Modifier
                        .fillMaxWidth()
                    .verticalScroll(rememberScrollState()),
                verticalArrangement = Arrangement.spacedBy(16.dp)
            ) {
                // LLM模式切换
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Text("使用LLM Agent模式")
                    Switch(
                        checked = useLLM,
                        onCheckedChange = onUseLLMChange
                    )
                }
                
                if (useLLM) {
                    // Provider选择
                    StyledOutlinedTextField(
                        value = providerInput,
                        onValueChange = { providerInput = it },
                        label = { Text("Provider") },
                        placeholder = { Text("例如: qwen, openai") },
                        modifier = Modifier.fillMaxWidth(),
                        singleLine = true
                    )
                    
                    // Model选择
                    StyledOutlinedTextField(
                        value = modelInput,
                        onValueChange = { modelInput = it },
                        label = { Text("Model (可选)") },
                        placeholder = { Text("留空使用默认模型") },
                        modifier = Modifier.fillMaxWidth(),
                        singleLine = true
                    )
                }
                
                Divider()
                
                // 自动播放TTS
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Text("自动播放AI回复")
                    Switch(
                        checked = autoPlayTTS,
                        onCheckedChange = onAutoPlayTTSChange
                    )
                }
                
                // 音色选择
                Divider()
                Text("选择音色", style = MaterialTheme.typography.titleSmall)
                if (availableVoices.isNotEmpty()) {
                    availableVoices.take(5).forEach { voice ->
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .clickable { onVoiceChange(voice.name) },
                            horizontalArrangement = Arrangement.SpaceBetween,
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                            Column(modifier = Modifier.weight(1f)) {
                    Text(
                                    text = voice.name,
                                    style = MaterialTheme.typography.bodyMedium
                                )
                                if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.LOLLIPOP) {
                                    Text(
                                        text = voice.locale.displayName,
                        style = MaterialTheme.typography.bodySmall,
                                        color = MaterialTheme.colorScheme.onSurfaceVariant
                                    )
                                }
                            }
                            Row(
                                horizontalArrangement = Arrangement.spacedBy(8.dp)
                            ) {
                                if (voice.name == selectedVoiceURI) {
                                    Icon(
                                        Icons.Default.Check,
                                        contentDescription = "已选择",
                                        tint = MaterialTheme.colorScheme.primary
                                    )
                                }
                                IconButton(onClick = { onTestVoice(voice) }) {
                                    Icon(
                                        Icons.Default.VolumeUp,
                                        contentDescription = "试听",
                                        modifier = Modifier.size(20.dp)
                                    )
                                }
                            }
                        }
                    }
                } else {
                    Text(
                        "暂无可用音色，请确保TTS已初始化",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
            }
        },
        confirmButton = {
            StyledPrimaryButton(
                onClick = {
                    onProviderChange(providerInput)
                    onModelChange(modelInput)
                    onDismiss()
                        }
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
