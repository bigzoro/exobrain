package com.exobrain.app.ui.screen

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material.icons.filled.DarkMode
import androidx.compose.material.icons.filled.Label
import androidx.compose.material.icons.filled.LightMode
import androidx.compose.material.icons.filled.Notifications
import androidx.compose.material.icons.filled.Sync
import androidx.compose.material.icons.filled.NotificationsOff
import androidx.compose.material3.*
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.local.ThemePreferenceManager
import com.exobrain.app.data.local.database.ExobrainDatabase
import com.exobrain.app.data.repository.SettingsRepository
import com.exobrain.app.data.sync.SyncManager
import com.exobrain.app.ui.component.StyledCard
import com.exobrain.app.ui.component.StyledPrimaryButton
import com.exobrain.app.ui.component.StyledTopAppBarDefaults
import com.exobrain.app.util.FileExportHelper
import com.exobrain.app.work.WorkManagerHelper
import android.content.Context
import kotlinx.coroutines.launch

@Composable
fun SettingsScreen(
    onNavigateBack: () -> Unit,
    onLogout: () -> Unit,
    onNavigateToTags: () -> Unit = {},
    onNavigateToSuggestionPreferences: () -> Unit = {}
) {
    val context = LocalContext.current
    // 延迟初始化数据库，避免阻塞主线程
    var database by remember { mutableStateOf<ExobrainDatabase?>(null) }
    var syncManager by remember { mutableStateOf<SyncManager?>(null) }
    val settingsRepository = remember { SettingsRepository() }
    
    LaunchedEffect(Unit) {
        kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.IO) {
            database = ExobrainDatabase.getDatabase(context)
            database?.let { db ->
                syncManager = SyncManager(context, db)
            }
        }
    }
    
    var showSyncDialog by remember { mutableStateOf(false) }
    var syncStatus by remember { mutableStateOf<String?>(null) }
    var showIcsTokenDialog by remember { mutableStateOf(false) }
    var icsTokenStatus by remember { mutableStateOf<String?>(null) }
    
    // 通知设置
    val notificationPrefs = context.getSharedPreferences("notification_prefs", Context.MODE_PRIVATE)
    var reminderNotificationsEnabled by remember {
        mutableStateOf(
            notificationPrefs.getBoolean("reminder_notifications_enabled", true)
        )
    }
    var backgroundCheckEnabled by remember {
        mutableStateOf(
            notificationPrefs.getBoolean("background_check_enabled", true)
        )
    }
    
    // 主题设置
    var isFollowSystem by remember { mutableStateOf(ThemePreferenceManager.isFollowSystem(context)) }
    var isDarkMode by remember { mutableStateOf(ThemePreferenceManager.isDarkMode(context) ?: false) }
    var themeSelection by remember { mutableStateOf(0) } // 0=跟随系统, 1=浅色, 2=深色
    
    LaunchedEffect(Unit) {
        val currentTheme = ThemePreferenceManager.isDarkMode(context)
        isFollowSystem = currentTheme == null
        isDarkMode = currentTheme ?: false
        themeSelection = if (isFollowSystem) 0 else if (isDarkMode) 2 else 1
    }
    
    val scope = rememberCoroutineScope()
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("设置") },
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
            verticalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            // 数据同步
            StyledCard(
                onClick = {
                    showSyncDialog = true
                    syncStatus = "正在同步..."
                    scope.launch {
                        try {
                            syncManager?.syncAll()
                            syncStatus = "同步完成"
                        } catch (e: Exception) {
                            syncStatus = "同步失败: ${e.message}"
                        }
                    }
                },
                modifier = Modifier.fillMaxWidth()
            ) {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Icon(
                            Icons.Default.Sync,
                            contentDescription = com.exobrain.app.ui.component.AccessibilityHelper.REFRESH,
                            modifier = Modifier.padding(end = 16.dp)
                        )
                        Column {
                            Text("数据同步", style = MaterialTheme.typography.titleMedium)
                            Text(
                                "同步离线数据到服务器",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant
                            )
                        }
                    }
                }
            }
            
            // 建议偏好设置
            StyledCard(
                modifier = Modifier.fillMaxWidth(),
                onClick = onNavigateToSuggestionPreferences
            ) {
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(16.dp),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Icon(
                            Icons.Default.Notifications,
                            contentDescription = null,
                            modifier = Modifier.padding(end = 16.dp)
                        )
                        Column {
                            Text("建议偏好设置", style = MaterialTheme.typography.titleMedium)
                            Text(
                                "自定义智能建议的工作时段和通知偏好",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant
                            )
                        }
                    }
                }
            }
            
            // 标签管理
            StyledCard(
                onClick = onNavigateToTags,
                modifier = Modifier.fillMaxWidth()
            ) {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Icon(
                            Icons.Default.Label,
                            contentDescription = null,
                            modifier = Modifier.padding(end = 16.dp)
                        )
                        Column {
                            Text("标签管理", style = MaterialTheme.typography.titleMedium)
                            Text(
                                "查看和管理所有标签",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant
                            )
                        }
                    }
                }
            }
            
            // 通知设置
            StyledCard(
                modifier = Modifier.fillMaxWidth()
            ) {
                Column(
                    modifier = Modifier.fillMaxWidth(),
                    verticalArrangement = Arrangement.spacedBy(12.dp)
                ) {
                    Text(
                        "通知设置",
                        style = MaterialTheme.typography.titleMedium
                    )
                    
                    // 提醒通知开关
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Icon(
                                if (reminderNotificationsEnabled) Icons.Default.Notifications else Icons.Default.NotificationsOff,
                                contentDescription = null,
                                modifier = Modifier.padding(end = 12.dp)
                            )
                            Column {
                                Text(
                                    "提醒通知",
                                    style = MaterialTheme.typography.bodyLarge
                                )
                                Text(
                                    "启用后，提醒到期时会显示通知",
                                    style = MaterialTheme.typography.bodySmall,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant
                                )
                            }
                        }
                        Switch(
                            checked = reminderNotificationsEnabled,
                            onCheckedChange = { enabled ->
                                reminderNotificationsEnabled = enabled
                                notificationPrefs.edit()
                                    .putBoolean("reminder_notifications_enabled", enabled)
                                    .apply()
                            }
                        )
                    }
                    
                    Divider()
                    
                    // 后台检查开关
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Column {
                            Text(
                                "后台提醒检查",
                                style = MaterialTheme.typography.bodyLarge
                            )
                            Text(
                                "定期在后台检查到期的提醒",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant
                            )
                        }
                        Switch(
                            checked = backgroundCheckEnabled,
                            onCheckedChange = { enabled ->
                                backgroundCheckEnabled = enabled
                                notificationPrefs.edit()
                                    .putBoolean("background_check_enabled", enabled)
                                    .apply()
                                
                                if (enabled) {
                                    WorkManagerHelper.startReminderCheck(context)
                                } else {
                                    WorkManagerHelper.stopReminderCheck(context)
                                }
                            }
                        )
                    }
                }
            }
            
            // 深色模式设置
            StyledCard(
                modifier = Modifier.fillMaxWidth()
            ) {
                Column(
                    modifier = Modifier.fillMaxWidth()
                ) {
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Icon(
                                if (isDarkMode) Icons.Default.DarkMode else Icons.Default.LightMode,
                                contentDescription = null,
                                modifier = Modifier.padding(end = 16.dp)
                            )
                            Column {
                                Text("深色模式", style = MaterialTheme.typography.titleMedium)
                                Text(
                                    when (themeSelection) {
                                        0 -> "跟随系统"
                                        1 -> "浅色模式"
                                        2 -> "深色模式"
                                        else -> "跟随系统"
                                    },
                                    style = MaterialTheme.typography.bodySmall,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant
                                )
                            }
                        }
                    }
                    
                    Spacer(modifier = Modifier.height(12.dp))
                    
                    // 主题选择
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.spacedBy(8.dp)
                    ) {
                        FilterChip(
                            selected = themeSelection == 0,
                            onClick = {
                                themeSelection = 0
                                ThemePreferenceManager.setDarkMode(context, null)
                                isFollowSystem = true
                            },
                            label = { Text("跟随系统") },
                            modifier = Modifier.weight(1f)
                        )
                        FilterChip(
                            selected = themeSelection == 1,
                            onClick = {
                                themeSelection = 1
                                ThemePreferenceManager.setDarkMode(context, false)
                                isFollowSystem = false
                                isDarkMode = false
                            },
                            label = { Text("浅色") },
                            modifier = Modifier.weight(1f)
                        )
                        FilterChip(
                            selected = themeSelection == 2,
                            onClick = {
                                themeSelection = 2
                                ThemePreferenceManager.setDarkMode(context, true)
                                isFollowSystem = false
                                isDarkMode = true
                            },
                            label = { Text("深色") },
                            modifier = Modifier.weight(1f)
                        )
                    }
                }
            }
            
            // 数据导出
            StyledCard(
                modifier = Modifier.fillMaxWidth()
            ) {
                Column(
                    modifier = Modifier.fillMaxWidth()
                ) {
                    Text(
                        "数据导出",
                        style = MaterialTheme.typography.titleMedium,
                        modifier = Modifier.padding(bottom = 8.dp)
                    )
                    Text(
                        "导出笔记、提醒等数据为JSON格式",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        modifier = Modifier.padding(bottom = 12.dp)
                    )
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.spacedBy(8.dp)
                    ) {
                        OutlinedButton(
                            onClick = {
                                scope.launch {
                                    syncStatus = "正在导出笔记..."
                                    showSyncDialog = true
                                    com.exobrain.app.data.repository.ExportRepository()
                                        .exportNotes()
                                        .onSuccess { result ->
                                            FileExportHelper.exportNotesToFile(context, result)
                                                .onSuccess { uri ->
                                                    val shareIntent = FileExportHelper.createShareIntent(
                                                        context,
                                                        uri,
                                                        "Exobrain笔记导出"
                                                    )
                                                    context.startActivity(shareIntent)
                                                    syncStatus = "笔记导出成功 (${result.notes.size}条)，已准备分享"
                                                }
                                                .onFailure { error ->
                                                    syncStatus = "导出文件失败: ${error.message}"
                                                }
                                        }
                                        .onFailure { error ->
                                            syncStatus = "导出失败: ${error.message}"
                                        }
                                }
                            },
                            modifier = Modifier.weight(1f)
                        ) {
                            Text("导出笔记")
                        }
                        OutlinedButton(
                            onClick = {
                                scope.launch {
                                    syncStatus = "正在导出提醒..."
                                    showSyncDialog = true
                                    com.exobrain.app.data.repository.ExportRepository()
                                        .exportReminders()
                                        .onSuccess { result ->
                                            FileExportHelper.exportRemindersToFile(context, result)
                                                .onSuccess { uri ->
                                                    val shareIntent = FileExportHelper.createShareIntent(
                                                        context,
                                                        uri,
                                                        "Exobrain提醒导出"
                                                    )
                                                    context.startActivity(shareIntent)
                                                    syncStatus = "提醒导出成功 (${result.reminders.size}条)，已准备分享"
                                                }
                                                .onFailure { error ->
                                                    syncStatus = "导出文件失败: ${error.message}"
                                                }
                                        }
                                        .onFailure { error ->
                                            syncStatus = "导出失败: ${error.message}"
                                        }
                                }
                            },
                            modifier = Modifier.weight(1f)
                        ) {
                            Text("导出提醒")
                        }
                    }
                    Spacer(modifier = Modifier.height(8.dp))
                    OutlinedButton(
                        onClick = {
                            scope.launch {
                                syncStatus = "正在导出全部数据..."
                                showSyncDialog = true
                                com.exobrain.app.data.repository.ExportRepository()
                                    .exportAll()
                                    .onSuccess { result ->
                                        FileExportHelper.exportAllToFile(context, result)
                                            .onSuccess { uri ->
                                                val shareIntent = FileExportHelper.createShareIntent(
                                                    context,
                                                    uri,
                                                    "Exobrain全部数据导出"
                                                )
                                                context.startActivity(shareIntent)
                                                syncStatus = "全部数据导出成功，已准备分享"
                                            }
                                            .onFailure { error ->
                                                syncStatus = "导出文件失败: ${error.message}"
                                            }
                                    }
                                    .onFailure { error ->
                                        syncStatus = "导出失败: ${error.message}"
                                    }
                            }
                        },
                        modifier = Modifier.fillMaxWidth()
                    ) {
                        Text("导出全部数据")
                    }
                }
            }
            
            // 摘要功能
            StyledCard(
                onClick = {
                    scope.launch {
                        com.exobrain.app.data.repository.DigestRepository()
                            .sendDigest("weekly")
                            .onSuccess { result ->
                                syncStatus = result.note ?: if (result.sent == true) "摘要发送成功" else "摘要预览已生成"
                            }
                            .onFailure { error ->
                                syncStatus = "发送摘要失败: ${error.message}"
                            }
                        showSyncDialog = true
                    }
                },
                modifier = Modifier.fillMaxWidth()
            ) {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Column {
                        Text("发送周报摘要", style = MaterialTheme.typography.titleMedium)
                        Text(
                            "生成并发送每周摘要",
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant
                        )
                    }
                }
            }
            
            // ICS Token轮换
            StyledCard(
                onClick = {
                    showIcsTokenDialog = true
                    icsTokenStatus = "正在轮换..."
                    scope.launch {
                        settingsRepository.rotateIcsToken()
                            .onSuccess {
                                icsTokenStatus = "Token轮换成功"
                            }
                            .onFailure { error ->
                                icsTokenStatus = "Token轮换失败: ${error.message}"
                            }
                    }
                },
                modifier = Modifier.fillMaxWidth()
            ) {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Column {
                        Text("ICS Token轮换", style = MaterialTheme.typography.titleMedium)
                        Text(
                            "轮换日历订阅Token",
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant
                        )
                    }
                }
            }
            
            // 关于
            StyledCard(
                modifier = Modifier.fillMaxWidth()
            ) {
                Column {
                    Text("关于", style = MaterialTheme.typography.titleMedium)
                    Spacer(modifier = Modifier.height(8.dp))
                    Text("Exobrain Android", style = MaterialTheme.typography.bodyMedium)
                    Text("版本 1.0.0", style = MaterialTheme.typography.bodySmall)
                }
            }
            
            Spacer(modifier = Modifier.weight(1f))
            
            // 退出登录
            Button(
                onClick = onLogout,
                modifier = Modifier.fillMaxWidth(),
                colors = ButtonDefaults.buttonColors(
                    containerColor = MaterialTheme.colorScheme.error
                ),
                shape = RoundedCornerShape(12.dp)
            ) {
                Text("退出登录")
            }
        }
    }
    
    // 同步对话框
    if (showSyncDialog) {
        AlertDialog(
            onDismissRequest = { showSyncDialog = false },
            title = { Text("数据同步") },
            text = {
                Column {
                    if (syncStatus != null) {
                        Text(syncStatus!!)
                    } else {
                        Text("同步完成")
                    }
                }
            },
            confirmButton = {
                TextButton(onClick = { showSyncDialog = false }) {
                    Text("确定")
                }
            }
        )
    }
    
    // ICS Token轮换对话框
    if (showIcsTokenDialog) {
        AlertDialog(
            onDismissRequest = { showIcsTokenDialog = false },
            title = { Text("ICS Token轮换") },
            text = {
                Column {
                    if (icsTokenStatus != null) {
                        Text(icsTokenStatus!!)
                    } else {
                        Text("Token轮换完成")
                    }
                }
            },
            confirmButton = {
                TextButton(onClick = { showIcsTokenDialog = false }) {
                    Text("确定")
                }
            }
        )
    }
}

