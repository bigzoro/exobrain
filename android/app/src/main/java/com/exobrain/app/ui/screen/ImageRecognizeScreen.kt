package com.exobrain.app.ui.screen

import android.net.Uri
import android.content.ContentValues
import android.provider.MediaStore
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.Image
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import coil.compose.rememberAsyncImagePainter
import com.exobrain.app.data.model.Note
import com.exobrain.app.data.repository.ImageRecognizeRepository
import com.exobrain.app.data.repository.PersonRepository
import com.exobrain.app.ui.viewmodel.ImageRecognizeViewModel
import com.google.accompanist.permissions.ExperimentalPermissionsApi
import com.google.accompanist.permissions.rememberMultiplePermissionsState
import java.io.File
import java.io.FileOutputStream

@OptIn(ExperimentalPermissionsApi::class)
@Composable
fun ImageRecognizeScreen(
    onNavigateBack: () -> Unit,
    onNavigateToPersonDetail: (Long) -> Unit = {},
    onNavigateToNoteDetail: (Long) -> Unit = {},
    imageRecognizeViewModel: ImageRecognizeViewModel = remember {
        ImageRecognizeViewModel(ImageRecognizeRepository())
    }
) {
    val context = LocalContext.current
    val uiState by imageRecognizeViewModel.uiState.collectAsState()
    val result by imageRecognizeViewModel.result.collectAsState()
    val chatshotResult by imageRecognizeViewModel.chatshotResult.collectAsState()
    
    // 模式选择
    var mode by remember { mutableStateOf("auto") } // auto, ocr, chatshot
    
    // 聊天截图模式字段
    var person by remember { mutableStateOf("") }
    var platform by remember { mutableStateOf("") }
    var author by remember { mutableStateOf("") }
    var personSuggestions by remember { mutableStateOf<List<com.exobrain.app.data.model.Person>>(emptyList()) }
    val personRepository = remember { PersonRepository() }
    
    // 权限请求
    val permissionsState = rememberMultiplePermissionsState(
        permissions = listOf(
            android.Manifest.permission.CAMERA,
            android.Manifest.permission.READ_EXTERNAL_STORAGE,
            android.Manifest.permission.READ_MEDIA_IMAGES
        )
    )
    
    // 多图片选择
    var selectedImageUris by remember { mutableStateOf<List<Uri>>(emptyList()) }
    
    // 图片选择器（支持多选）
    val imagePickerLauncher = rememberLauncherForActivityResult(
        contract = ActivityResultContracts.GetMultipleContents()
    ) { uris: List<Uri> ->
        selectedImageUris = uris
    }
    
    // 相机（单张）
    var singleImageUri by remember { mutableStateOf<Uri?>(null) }
    val cameraLauncher = rememberLauncherForActivityResult(
        contract = ActivityResultContracts.TakePicture()
    ) { success ->
        if (success && singleImageUri != null) {
            selectedImageUris = listOf(singleImageUri!!)
        }
    }
    
    // 创建临时文件URI用于拍照
    val tempImageUri = remember {
        val contentValues = ContentValues().apply {
            put(MediaStore.Images.Media.DISPLAY_NAME, "exobrain_${System.currentTimeMillis()}.jpg")
            put(MediaStore.Images.Media.MIME_TYPE, "image/jpeg")
        }
        context.contentResolver.insert(MediaStore.Images.Media.EXTERNAL_CONTENT_URI, contentValues)
    }
    
    // 搜索联系人
    LaunchedEffect(person) {
        if (person.isNotBlank() && mode == "chatshot") {
            personRepository.searchPeople(person, limit = 5)
                .onSuccess { people ->
                    personSuggestions = people
                }
        } else {
            personSuggestions = emptyList()
        }
    }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("图片识别") },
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
                .padding(16.dp)
                .verticalScroll(rememberScrollState()),
            verticalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            // 模式选择
            Card(modifier = Modifier.fillMaxWidth()) {
                Column(
                    modifier = Modifier.padding(16.dp),
                    verticalArrangement = Arrangement.spacedBy(12.dp)
                ) {
                    Text(
                        text = "识别模式",
                        style = MaterialTheme.typography.titleMedium
                    )
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.spacedBy(8.dp)
                    ) {
                        FilterChip(
                            selected = mode == "auto",
                            onClick = { mode = "auto" },
                            label = { Text("自动识别") }
                        )
                        FilterChip(
                            selected = mode == "ocr",
                            onClick = { mode = "ocr" },
                            label = { Text("普通图片") }
                        )
                        FilterChip(
                            selected = mode == "chatshot",
                            onClick = { mode = "chatshot" },
                            label = { Text("聊天截图") }
                        )
                    }
                }
            }
            
            // 聊天截图模式：联系人信息
            if (mode == "chatshot") {
                Card(modifier = Modifier.fillMaxWidth()) {
                    Column(
                        modifier = Modifier.padding(16.dp),
                        verticalArrangement = Arrangement.spacedBy(12.dp)
                    ) {
                        Text(
                            text = "联系人信息",
                            style = MaterialTheme.typography.titleMedium
                        )
                        
                        // 联系人姓名输入
                        OutlinedTextField(
                            value = person,
                            onValueChange = { person = it },
                            label = { Text("联系人姓名/昵称 *") },
                            modifier = Modifier.fillMaxWidth(),
                            singleLine = true
                        )
                        
                        // 联系人建议
                        if (personSuggestions.isNotEmpty()) {
                            personSuggestions.forEach { p ->
                                Card(
                                    onClick = { person = p.name },
                                    modifier = Modifier.fillMaxWidth()
                                ) {
                                    Text(
                                        text = p.name,
                                        modifier = Modifier.padding(12.dp)
                                    )
                                }
                            }
                        }
                        
                        // 平台选择
                        var platformExpanded by remember { mutableStateOf(false) }
                        ExposedDropdownMenuBox(
                            expanded = platformExpanded,
                            onExpandedChange = { platformExpanded = !platformExpanded },
                            modifier = Modifier.fillMaxWidth()
                        ) {
                            OutlinedTextField(
                                value = when (platform) {
                                    "wechat" -> "微信"
                                    "qq" -> "QQ"
                                    "telegram" -> "Telegram"
                                    "whatsapp" -> "WhatsApp"
                                    "sms" -> "短信"
                                    "other" -> "其他"
                                    else -> "选择平台（可选）"
                                },
                                onValueChange = {},
                                readOnly = true,
                                label = { Text("平台") },
                                trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(expanded = platformExpanded) },
                                modifier = Modifier.menuAnchor().fillMaxWidth()
                            )
                            ExposedDropdownMenu(
                                expanded = platformExpanded,
                                onDismissRequest = { platformExpanded = false }
                            ) {
                                listOf("", "wechat", "qq", "telegram", "whatsapp", "sms", "other").forEach { p ->
                                    DropdownMenuItem(
                                        text = {
                                            Text(
                                                when (p) {
                                                    "wechat" -> "微信"
                                                    "qq" -> "QQ"
                                                    "telegram" -> "Telegram"
                                                    "whatsapp" -> "WhatsApp"
                                                    "sms" -> "短信"
                                                    "other" -> "其他"
                                                    else -> "选择平台（可选）"
                                                }
                                            )
                                        },
                                        onClick = {
                                            platform = p
                                            platformExpanded = false
                                        }
                                    )
                                }
                            }
                        }
                        
                        // 作者输入
                        OutlinedTextField(
                            value = author,
                            onValueChange = { author = it },
                            label = { Text("作者（可选，自己或备注）") },
                            modifier = Modifier.fillMaxWidth(),
                            singleLine = true
                        )
                    }
                }
            }
            
            // 选择图片按钮
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(16.dp)
            ) {
                Button(
                    onClick = {
                        if (permissionsState.allPermissionsGranted) {
                            imagePickerLauncher.launch("image/*")
                        } else {
                            permissionsState.launchMultiplePermissionRequest()
                        }
                    },
                    modifier = Modifier.weight(1f)
                ) {
                    Icon(Icons.Default.Image, contentDescription = null)
                    Spacer(modifier = Modifier.width(8.dp))
                    Text("选择图片")
                }
                
                Button(
                    onClick = {
                        if (permissionsState.allPermissionsGranted) {
                            tempImageUri?.let { uri ->
                                singleImageUri = uri
                                cameraLauncher.launch(uri)
                            }
                        } else {
                            permissionsState.launchMultiplePermissionRequest()
                        }
                    },
                    modifier = Modifier.weight(1f),
                    enabled = tempImageUri != null
                ) {
                    Icon(Icons.Default.CameraAlt, contentDescription = null)
                    Spacer(modifier = Modifier.width(8.dp))
                    Text("拍照")
                }
            }
            
            // 权限提示
            if (!permissionsState.allPermissionsGranted) {
                Card(
                    colors = CardDefaults.cardColors(
                        containerColor = MaterialTheme.colorScheme.errorContainer
                    )
                ) {
                    Text(
                        text = "需要相机和存储权限才能使用此功能",
                        modifier = Modifier.padding(16.dp),
                        color = MaterialTheme.colorScheme.onErrorContainer
                    )
                }
            }
            
            // 选中的图片预览
            if (selectedImageUris.isNotEmpty()) {
                Card(modifier = Modifier.fillMaxWidth()) {
                    Column(
                        modifier = Modifier.padding(16.dp),
                        verticalArrangement = Arrangement.spacedBy(12.dp)
                    ) {
                        Text(
                            text = "已选择 ${selectedImageUris.size} 张图片",
                            style = MaterialTheme.typography.titleSmall
                        )
                        LazyRow(
                            horizontalArrangement = Arrangement.spacedBy(8.dp)
                        ) {
                            items(selectedImageUris) { uri ->
                                Card(
                                    modifier = Modifier
                                        .width(100.dp)
                                        .height(100.dp)
                                ) {
                                    Image(
                                        painter = rememberAsyncImagePainter(uri),
                                        contentDescription = "选中的图片",
                                        modifier = Modifier.fillMaxSize(),
                                        contentScale = ContentScale.Crop
                                    )
                                }
                            }
                        }
                        
                        Button(
                            onClick = {
                                val imageFiles = mutableListOf<File>()
                                selectedImageUris.forEach { uri ->
                                    try {
                                        val inputStream = context.contentResolver.openInputStream(uri)
                                        val tempFile = File(context.cacheDir, "temp_image_${System.currentTimeMillis()}.jpg")
                                        inputStream?.use { input ->
                                            FileOutputStream(tempFile).use { output ->
                                                input.copyTo(output)
                                            }
                                        }
                                        if (tempFile.exists()) {
                                            imageFiles.add(tempFile)
                                        }
                                    } catch (e: Exception) {
                                        // 错误处理
                                    }
                                }
                                
                                if (mode == "chatshot") {
                                    if (person.isBlank()) {
                                        // 显示错误提示
                                        return@Button
                                    }
                                    imageRecognizeViewModel.importChatshots(
                                        person = person,
                                        imageFiles = imageFiles,
                                        platform = platform.takeIf { it.isNotBlank() },
                                        author = author.takeIf { it.isNotBlank() }
                                    )
                                } else {
                                    // 普通OCR模式，只处理第一张图片
                                    imageFiles.firstOrNull()?.let {
                                        imageRecognizeViewModel.recognizeImage(it)
                                    }
                                }
                            },
                            enabled = uiState !is com.exobrain.app.ui.viewmodel.ImageRecognizeUiState.Loading &&
                                    selectedImageUris.isNotEmpty() &&
                                    (mode != "chatshot" || person.isNotBlank()),
                            modifier = Modifier.fillMaxWidth()
                        ) {
                            if (uiState is com.exobrain.app.ui.viewmodel.ImageRecognizeUiState.Loading) {
                                CircularProgressIndicator(
                                    modifier = Modifier.size(20.dp),
                                    color = MaterialTheme.colorScheme.onPrimary
                                )
                            } else {
                                Text(if (mode == "chatshot") "开始导入" else "开始识别")
                            }
                        }
                    }
                }
            }
            
            // 识别结果
            when (uiState) {
                is com.exobrain.app.ui.viewmodel.ImageRecognizeUiState.Loading -> {
                    Box(
                        modifier = Modifier.fillMaxWidth(),
                        contentAlignment = Alignment.Center
                    ) {
                        Column(
                            horizontalAlignment = Alignment.CenterHorizontally,
                            verticalArrangement = Arrangement.spacedBy(8.dp)
                        ) {
                            CircularProgressIndicator()
                            Text("正在识别...")
                        }
                    }
                }
                is com.exobrain.app.ui.viewmodel.ImageRecognizeUiState.Error -> {
                    Card(
                        colors = CardDefaults.cardColors(
                            containerColor = MaterialTheme.colorScheme.errorContainer
                        ),
                        modifier = Modifier.fillMaxWidth()
                    ) {
                        Column(
                            modifier = Modifier.padding(16.dp),
                            verticalArrangement = Arrangement.spacedBy(8.dp)
                        ) {
                            Text(
                                text = "识别失败",
                                style = MaterialTheme.typography.titleMedium,
                                color = MaterialTheme.colorScheme.onErrorContainer
                            )
                            Text(
                                text = (uiState as com.exobrain.app.ui.viewmodel.ImageRecognizeUiState.Error).message,
                                color = MaterialTheme.colorScheme.onErrorContainer
                            )
                        }
                    }
                }
                is com.exobrain.app.ui.viewmodel.ImageRecognizeUiState.Success -> {
                    // 普通OCR结果
                    result?.let { recognitionResult ->
                        Card(modifier = Modifier.fillMaxWidth()) {
                            Column(
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .padding(16.dp)
                                    .verticalScroll(rememberScrollState()),
                                verticalArrangement = Arrangement.spacedBy(12.dp)
                            ) {
                                if (recognitionResult.text != null) {
                                    Text(
                                        text = "识别文本",
                                        style = MaterialTheme.typography.titleMedium
                                    )
                                    Text(
                                        text = recognitionResult.text,
                                        style = MaterialTheme.typography.bodyMedium
                                    )
                                }
                                
                                if (recognitionResult.suggestions != null && recognitionResult.suggestions.isNotEmpty()) {
                                    Divider()
                                    Text(
                                        text = "建议",
                                        style = MaterialTheme.typography.titleMedium
                                    )
                                    recognitionResult.suggestions.forEach { suggestion ->
                                        Text(
                                            text = suggestion,
                                            style = MaterialTheme.typography.bodyMedium
                                        )
                                    }
                                }
                                
                                Button(
                                    onClick = { imageRecognizeViewModel.clearResult() },
                                    modifier = Modifier.fillMaxWidth()
                                ) {
                                    Text("清除结果")
                                }
                            }
                        }
                    }
                    
                    // 聊天截图导入结果
                    chatshotResult?.let { importResult ->
                        Card(modifier = Modifier.fillMaxWidth()) {
                            Column(
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .padding(16.dp),
                                verticalArrangement = Arrangement.spacedBy(12.dp)
                            ) {
                                Text(
                                    text = "导入完成",
                                    style = MaterialTheme.typography.titleMedium
                                )
                                
                                Text(
                                    text = "联系人 #${importResult.personId}",
                                    style = MaterialTheme.typography.bodyMedium
                                )
                                
                                Button(
                                    onClick = { onNavigateToPersonDetail(importResult.personId) },
                                    modifier = Modifier.fillMaxWidth()
                                ) {
                                    Text("查看联系人")
                                }
                                
                                if (!importResult.notes.isNullOrEmpty()) {
                                    Divider()
                                    Text(
                                        text = "创建的笔记",
                                        style = MaterialTheme.typography.titleSmall
                                    )
                                    importResult.notes.forEach { note ->
                                        Card(
                                            onClick = { onNavigateToNoteDetail(note.id) },
                                            modifier = Modifier.fillMaxWidth()
                                        ) {
                                            Column(
                                                modifier = Modifier.padding(12.dp)
                                            ) {
                                                Text(
                                                    text = "#${note.id} · ${note.title}",
                                                    style = MaterialTheme.typography.bodyMedium
                                                )
                                            }
                                        }
                                    }
                                }
                                
                                Button(
                                    onClick = {
                                        imageRecognizeViewModel.clearResult()
                                        selectedImageUris = emptyList()
                                        if (mode == "chatshot") {
                                            // 保留联系人信息以便继续上传
                                        } else {
                                            person = ""
                                            platform = ""
                                            author = ""
                                        }
                                    },
                                    modifier = Modifier.fillMaxWidth()
                                ) {
                                    Text("完成")
                                }
                            }
                        }
                    }
                }
                else -> {}
            }
        }
    }
}
