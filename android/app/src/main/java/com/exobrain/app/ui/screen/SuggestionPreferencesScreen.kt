package com.exobrain.app.ui.screen

import androidx.compose.foundation.layout.*
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.model.SuggestionPreferences
import com.exobrain.app.data.model.WorkHours
import com.exobrain.app.data.repository.SuggestionsRepository
import com.exobrain.app.ui.component.StyledCard
import com.exobrain.app.ui.component.StyledTopAppBarDefaults
import com.exobrain.app.ui.viewmodel.SuggestionsViewModel
import kotlinx.coroutines.launch

@Composable
fun SuggestionPreferencesScreen(
    onNavigateBack: () -> Unit,
    suggestionsViewModel: SuggestionsViewModel = remember {
        SuggestionsViewModel(SuggestionsRepository())
    }
) {
    val preferences by suggestionsViewModel.preferences.collectAsState()
    var workStartHour by remember { mutableStateOf(9) }
    var workEndHour by remember { mutableStateOf(18) }
    var notificationPref by remember { mutableStateOf("normal") }
    var enabled by remember { mutableStateOf(true) }
    var minPriority by remember { mutableStateOf(1) }
    var excludeExpired by remember { mutableStateOf(true) }
    var notificationEnabled by remember { mutableStateOf(true) }
    
    val scope = rememberCoroutineScope()
    var showSaveSuccess by remember { mutableStateOf(false) }
    
    LaunchedEffect(Unit) {
        suggestionsViewModel.loadPreferences()
    }
    
    LaunchedEffect(preferences) {
        preferences?.let { prefs ->
            workStartHour = prefs.workHours?.startHour ?: 9
            workEndHour = prefs.workHours?.endHour ?: 18
            notificationPref = prefs.notificationPref ?: "normal"
            enabled = prefs.enabled
            minPriority = prefs.minPriority
            excludeExpired = prefs.excludeExpired
            notificationEnabled = prefs.notificationEnabled
        }
    }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("建议偏好设置") },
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
            if (showSaveSuccess) {
                Card(
                    modifier = Modifier.fillMaxWidth(),
                    colors = CardDefaults.cardColors(
                        containerColor = MaterialTheme.colorScheme.primaryContainer
                    )
                ) {
                    Text(
                        text = "偏好设置已保存",
                        modifier = Modifier.padding(16.dp),
                        color = MaterialTheme.colorScheme.onPrimaryContainer
                    )
                }
                LaunchedEffect(Unit) {
                    kotlinx.coroutines.delay(2000)
                    showSaveSuccess = false
                }
            }
            
            // 启用建议
            StyledCard(modifier = Modifier.fillMaxWidth()) {
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(16.dp),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Column {
                        Text(
                            "启用智能建议",
                            style = MaterialTheme.typography.titleMedium
                        )
                        Text(
                            "开启后系统会根据您的使用习惯提供智能建议",
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant
                        )
                    }
                    Switch(
                        checked = enabled,
                        onCheckedChange = { enabled = it }
                    )
                }
            }
            
            // 工作时段
            StyledCard(modifier = Modifier.fillMaxWidth()) {
                Column(
                    modifier = Modifier.padding(16.dp),
                    verticalArrangement = Arrangement.spacedBy(12.dp)
                ) {
                    Text(
                        "工作时段",
                        style = MaterialTheme.typography.titleMedium
                    )
                    Text(
                        "设置您的工作时间，系统会在此时间段内优先推送建议",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                    
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.spacedBy(16.dp)
                    ) {
                        Column(modifier = Modifier.weight(1f)) {
                            Text(
                                "开始时间",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant
                            )
                            OutlinedTextField(
                                value = workStartHour.toString(),
                                onValueChange = {
                                    it.toIntOrNull()?.let { hour ->
                                        if (hour in 0..23) {
                                            workStartHour = hour
                                        }
                                    }
                                },
                                modifier = Modifier.fillMaxWidth(),
                                suffix = { Text("时") }
                            )
                        }
                        Column(modifier = Modifier.weight(1f)) {
                            Text(
                                "结束时间",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant
                            )
                            OutlinedTextField(
                                value = workEndHour.toString(),
                                onValueChange = {
                                    it.toIntOrNull()?.let { hour ->
                                        if (hour in 0..23) {
                                            workEndHour = hour
                                        }
                                    }
                                },
                                modifier = Modifier.fillMaxWidth(),
                                suffix = { Text("时") }
                            )
                        }
                    }
                }
            }
            
            // 通知偏好
            StyledCard(modifier = Modifier.fillMaxWidth()) {
                Column(
                    modifier = Modifier.padding(16.dp),
                    verticalArrangement = Arrangement.spacedBy(12.dp)
                ) {
                    Text(
                        "通知偏好",
                        style = MaterialTheme.typography.titleMedium
                    )
                    Text(
                        "选择您希望接收建议通知的频率",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                    
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.spacedBy(8.dp)
                    ) {
                        FilterChip(
                            selected = notificationPref == "quiet",
                            onClick = { notificationPref = "quiet" },
                            label = { Text("安静") },
                            modifier = Modifier.weight(1f)
                        )
                        FilterChip(
                            selected = notificationPref == "normal",
                            onClick = { notificationPref = "normal" },
                            label = { Text("正常") },
                            modifier = Modifier.weight(1f)
                        )
                        FilterChip(
                            selected = notificationPref == "active",
                            onClick = { notificationPref = "active" },
                            label = { Text("活跃") },
                            modifier = Modifier.weight(1f)
                        )
                    }
                }
            }
            
            // 其他设置
            StyledCard(modifier = Modifier.fillMaxWidth()) {
                Column(
                    modifier = Modifier.padding(16.dp),
                    verticalArrangement = Arrangement.spacedBy(12.dp)
                ) {
                    Text(
                        "其他设置",
                        style = MaterialTheme.typography.titleMedium
                    )
                    
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Column {
                            Text("最低优先级")
                            Text(
                                "只显示优先级≥${minPriority}的建议",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant
                            )
                        }
                        OutlinedTextField(
                            value = minPriority.toString(),
                            onValueChange = {
                                it.toIntOrNull()?.let { priority ->
                                    if (priority in 1..10) {
                                        minPriority = priority
                                    }
                                }
                            },
                            modifier = Modifier.width(80.dp),
                            suffix = { Text("/10") }
                        )
                    }
                    
                    Divider()
                    
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Column {
                            Text("排除已过期建议")
                            Text(
                                "不显示已过期的建议",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant
                            )
                        }
                        Switch(
                            checked = excludeExpired,
                            onCheckedChange = { excludeExpired = it }
                        )
                    }
                    
                    Divider()
                    
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Column {
                            Text("启用通知")
                            Text(
                                "允许系统发送建议通知",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant
                            )
                        }
                        Switch(
                            checked = notificationEnabled,
                            onCheckedChange = { notificationEnabled = it }
                        )
                    }
                }
            }
            
            Spacer(modifier = Modifier.weight(1f))
            
            // 保存按钮
            Button(
                onClick = {
                    scope.launch {
                        val updatedPrefs = SuggestionPreferences(
                            enabled = enabled,
                            minPriority = minPriority,
                            types = null,
                            excludeExpired = excludeExpired,
                            notificationEnabled = notificationEnabled,
                            workHours = WorkHours(workStartHour, workEndHour),
                            notificationPref = notificationPref
                        )
                        suggestionsViewModel.updatePreferences(updatedPrefs)
                        showSaveSuccess = true
                    }
                },
                modifier = Modifier.fillMaxWidth()
            ) {
                Text("保存设置")
            }
        }
    }
}

