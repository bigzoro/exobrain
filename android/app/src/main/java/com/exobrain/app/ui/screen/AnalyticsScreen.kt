package com.exobrain.app.ui.screen

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material.icons.filled.Schedule
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material.icons.filled.Edit
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import com.exobrain.app.R
import com.exobrain.app.data.model.*
import com.exobrain.app.data.repository.AnalyticsRepository
import com.exobrain.app.data.repository.PatternRepository
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.ErrorState
import com.exobrain.app.ui.component.LoadingState
import com.exobrain.app.ui.component.StyledCard
import com.exobrain.app.ui.viewmodel.AnalyticsViewModel
import com.exobrain.app.ui.viewmodel.PatternViewModel
import kotlin.math.max
import kotlinx.coroutines.launch

@Composable
fun AnalyticsScreen(
    onNavigateBack: () -> Unit,
    analyticsViewModel: AnalyticsViewModel = remember {
        AnalyticsViewModel(AnalyticsRepository())
    },
    patternViewModel: PatternViewModel = remember {
        PatternViewModel(PatternRepository())
    }
) {
    var timeUsagePeriod by remember { mutableStateOf("week") }
    var timeUsageDays by remember { mutableStateOf(7) }
    var trendType by remember { mutableStateOf("note") }
    var trendPeriod by remember { mutableStateOf("day") }
    var patternDays by remember { mutableStateOf(7) }
    
    val timeUsageState by analyticsViewModel.timeUsageState.collectAsState()
    val timeUsage by analyticsViewModel.timeUsage.collectAsState()
    val trendState by analyticsViewModel.trendState.collectAsState()
    val trend by analyticsViewModel.trend.collectAsState()
    val anomaliesState by analyticsViewModel.anomaliesState.collectAsState()
    val anomalies by analyticsViewModel.anomalies.collectAsState()
    
    val patternState by patternViewModel.uiState.collectAsState()
    val patternPredictions by patternViewModel.predictions.collectAsState()
    
    LaunchedEffect(timeUsagePeriod, timeUsageDays) {
        analyticsViewModel.loadTimeUsage(timeUsagePeriod, timeUsageDays)
    }
    
    LaunchedEffect(trendType, trendPeriod) {
        analyticsViewModel.loadTrends(trendType, trendPeriod, 30)
    }
    
    LaunchedEffect(patternDays) {
        analyticsViewModel.loadAnomalies()
        patternViewModel.selectedDays = patternDays
        patternViewModel.loadPredictions(patternDays)
    }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { 
                    val context = LocalContext.current
                    Text(context.getString(R.string.analytics))
                },
                navigationIcon = {
                    IconButton(onClick = onNavigateBack) {
                        Icon(Icons.Default.ArrowBack, contentDescription = "返回")
                    }
                }
            )
        }
    ) { padding ->
        LazyColumn(
            modifier = Modifier
                .fillMaxSize()
                .padding(padding),
            contentPadding = PaddingValues(16.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            // 时间使用分析
            item {
                TimeUsageSection(
                    period = timeUsagePeriod,
                    days = timeUsageDays,
                    onPeriodChange = { timeUsagePeriod = it },
                    onDaysChange = { timeUsageDays = it },
                    state = timeUsageState,
                    analysis = timeUsage,
                    onRetry = { analyticsViewModel.loadTimeUsage(timeUsagePeriod, timeUsageDays) }
                )
            }
            
            // 趋势分析
            item {
                TrendSection(
                    type = trendType,
                    period = trendPeriod,
                    onTypeChange = { trendType = it },
                    onPeriodChange = { trendPeriod = it },
                    state = trendState,
                    analysis = trend,
                    onRetry = { analyticsViewModel.loadTrends(trendType, trendPeriod, 30) }
                )
            }
            
            // 模式预测
            item {
                PatternPredictionsSection(
                    days = patternDays,
                    onDaysChange = { patternDays = it },
                    state = patternState,
                    predictions = patternPredictions,
                    onRetry = { patternViewModel.loadPredictions(patternDays) },
                    onGenerate = { patternViewModel.generatePredictions(patternDays) },
                    patternViewModel = patternViewModel
                )
            }
            
            // 模式管理
            item {
                PatternManagementSection(
                    patternViewModel = patternViewModel
                )
            }
            
            // 异常检测
            item {
                AnomaliesSection(
                    state = anomaliesState,
                    anomalies = anomalies,
                    onRetry = { analyticsViewModel.loadAnomalies() }
                )
            }
        }
    }
}

@Composable
fun TimeUsageSection(
    period: String,
    days: Int,
    onPeriodChange: (String) -> Unit,
    onDaysChange: (Int) -> Unit,
    state: com.exobrain.app.ui.viewmodel.AnalyticsUiState,
    analysis: TimeUsageAnalysis?,
    onRetry: () -> Unit
) {
    Card(modifier = Modifier.fillMaxWidth()) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    text = "时间使用分析",
                    style = MaterialTheme.typography.titleMedium
                )
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    var expanded by remember { mutableStateOf(false) }
                    ExposedDropdownMenuBox(
                        expanded = expanded,
                        onExpandedChange = { expanded = !expanded }
                    ) {
                        OutlinedTextField(
                            value = when (period) {
                                "day" -> "日"
                                "week" -> "周"
                                "month" -> "月"
                                else -> period
                            },
                            onValueChange = {},
                            readOnly = true,
                            trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(expanded = expanded) },
                            modifier = Modifier.menuAnchor().width(80.dp)
                        )
                        ExposedDropdownMenu(
                            expanded = expanded,
                            onDismissRequest = { expanded = false }
                        ) {
                            DropdownMenuItem(
                                text = { 
                                    val context = LocalContext.current
                                    Text(context.getString(R.string.day))
                                },
                                onClick = {
                                    onPeriodChange("day")
                                    expanded = false
                                }
                            )
                            DropdownMenuItem(
                                text = { 
                                    val context = LocalContext.current
                                    Text(context.getString(R.string.week))
                                },
                                onClick = {
                                    onPeriodChange("week")
                                    expanded = false
                                }
                            )
                            DropdownMenuItem(
                                text = { 
                                    val context = LocalContext.current
                                    Text(context.getString(R.string.month))
                                },
                                onClick = {
                                    onPeriodChange("month")
                                    expanded = false
                                }
                            )
                        }
                    }
                    OutlinedTextField(
                        value = days.toString(),
                        onValueChange = { it.toIntOrNull()?.let { onDaysChange(it) } },
                        label = { Text("天数") },
                        modifier = Modifier.width(100.dp),
                        singleLine = true
                    )
                }
            }
            
            when (state) {
                is com.exobrain.app.ui.viewmodel.AnalyticsUiState.Loading -> {
                    LoadingState(modifier = Modifier.fillMaxWidth())
                }
                is com.exobrain.app.ui.viewmodel.AnalyticsUiState.Error -> {
                    ErrorState(
                        message = state.message,
                        onRetry = onRetry,
                        modifier = Modifier.fillMaxWidth()
                    )
                }
                is com.exobrain.app.ui.viewmodel.AnalyticsUiState.Success -> {
                    if (analysis == null) {
                        EmptyState(message = "暂无数据", modifier = Modifier.fillMaxWidth())
                    } else {
                        // 效率统计
                        analysis.efficiency?.let { efficiency ->
                            Row(
                                modifier = Modifier.fillMaxWidth(),
                                horizontalArrangement = Arrangement.spacedBy(8.dp)
                            ) {
                                EfficiencyStatCard(
                                    title = "提醒完成率",
                                    value = "${efficiency.reminderCompletionRate.toFixed(1)}%",
                                    modifier = Modifier.weight(1f)
                                )
                                EfficiencyStatCard(
                                    title = "承诺完成率",
                                    value = "${efficiency.promiseCompletionRate.toFixed(1)}%",
                                    modifier = Modifier.weight(1f)
                                )
                            }
                        }
                        
                        // 活动类型
                        if (!analysis.activityTypes.isNullOrEmpty()) {
                            Text(
                                text = "活动类型占比",
                                style = MaterialTheme.typography.titleSmall
                            )
                            analysis.activityTypes.forEach { activityType ->
                                ActivityTypeItem(activityType = activityType)
                            }
                        }
                        
                        // 每小时分布
                        if (!analysis.hourlyDist.isNullOrEmpty()) {
                            Text(
                                text = "每小时活动分布",
                                style = MaterialTheme.typography.titleSmall
                            )
                            val maxCount = analysis.hourlyDist.maxOfOrNull { it.totalCount } ?: 1
                            Row(
                                modifier = Modifier.fillMaxWidth(),
                                horizontalArrangement = Arrangement.spacedBy(4.dp)
                            ) {
                                analysis.hourlyDist.forEach { hour ->
                                    HourlyBar(
                                        hour = hour.hour,
                                        count = hour.totalCount,
                                        maxCount = maxCount,
                                        modifier = Modifier.weight(1f)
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

@Composable
fun TrendSection(
    type: String,
    period: String,
    onTypeChange: (String) -> Unit,
    onPeriodChange: (String) -> Unit,
    state: com.exobrain.app.ui.viewmodel.AnalyticsUiState,
    analysis: TrendAnalysis?,
    onRetry: () -> Unit
) {
    Card(modifier = Modifier.fillMaxWidth()) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    text = "数据趋势分析",
                    style = MaterialTheme.typography.titleMedium
                )
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    var typeExpanded by remember { mutableStateOf(false) }
                    ExposedDropdownMenuBox(
                        expanded = typeExpanded,
                        onExpandedChange = { typeExpanded = !typeExpanded }
                    ) {
                        OutlinedTextField(
                            value = when (type) {
                                "note" -> "笔记"
                                "reminder" -> "提醒"
                                "contact" -> "联系人"
                                "knowledge" -> "知识"
                                else -> type
                            },
                            onValueChange = {},
                            readOnly = true,
                            trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(expanded = typeExpanded) },
                            modifier = Modifier.menuAnchor().width(100.dp)
                        )
                        ExposedDropdownMenu(
                            expanded = typeExpanded,
                            onDismissRequest = { typeExpanded = false }
                        ) {
                            listOf("note", "reminder", "contact", "knowledge").forEach { t ->
                                DropdownMenuItem(
                                    text = {
                                        Text(
                                            when (t) {
                                                "note" -> "笔记"
                                                "reminder" -> "提醒"
                                                "contact" -> "联系人"
                                                "knowledge" -> "知识"
                                                else -> t
                                            }
                                        )
                                    },
                                    onClick = {
                                        onTypeChange(t)
                                        typeExpanded = false
                                    }
                                )
                            }
                        }
                    }
                    
                    var periodExpanded by remember { mutableStateOf(false) }
                    ExposedDropdownMenuBox(
                        expanded = periodExpanded,
                        onExpandedChange = { periodExpanded = !periodExpanded }
                    ) {
                        OutlinedTextField(
                            value = when (period) {
                                "day" -> "日"
                                "week" -> "周"
                                "month" -> "月"
                                else -> period
                            },
                            onValueChange = {},
                            readOnly = true,
                            trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(expanded = periodExpanded) },
                            modifier = Modifier.menuAnchor().width(80.dp)
                        )
                        ExposedDropdownMenu(
                            expanded = periodExpanded,
                            onDismissRequest = { periodExpanded = false }
                        ) {
                            listOf("day", "week", "month").forEach { p ->
                                DropdownMenuItem(
                                    text = {
                                        Text(
                                            when (p) {
                                                "day" -> "日"
                                                "week" -> "周"
                                                "month" -> "月"
                                                else -> p
                                            }
                                        )
                                    },
                                    onClick = {
                                        onPeriodChange(p)
                                        periodExpanded = false
                                    }
                                )
                            }
                        }
                    }
                }
            }
            
            when (state) {
                is com.exobrain.app.ui.viewmodel.AnalyticsUiState.Loading -> {
                    LoadingState(modifier = Modifier.fillMaxWidth())
                }
                is com.exobrain.app.ui.viewmodel.AnalyticsUiState.Error -> {
                    ErrorState(
                        message = state.message,
                        onRetry = onRetry,
                        modifier = Modifier.fillMaxWidth()
                    )
                }
                is com.exobrain.app.ui.viewmodel.AnalyticsUiState.Success -> {
                    if (analysis == null) {
                        EmptyState(message = "暂无数据", modifier = Modifier.fillMaxWidth())
                    } else {
                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            horizontalArrangement = Arrangement.spacedBy(16.dp)
                        ) {
                            Text(
                                text = "趋势：${getTrendLabel(analysis.trend)}",
                                style = MaterialTheme.typography.bodyMedium
                            )
                            Text(
                                text = "增长率：${if (analysis.growthRate >= 0) "+" else ""}${analysis.growthRate.toFixed(1)}%",
                                style = MaterialTheme.typography.bodyMedium,
                                color = if (analysis.growthRate >= 0) {
                                    MaterialTheme.colorScheme.primary
                                } else {
                                    MaterialTheme.colorScheme.error
                                }
                            )
                        }
                        
                        if (!analysis.dataPoints.isNullOrEmpty()) {
                            val maxValue = analysis.dataPoints.maxOfOrNull { it.value } ?: 1.0
                            Row(
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .height(200.dp),
                                horizontalArrangement = Arrangement.spacedBy(4.dp)
                            ) {
                                analysis.dataPoints.forEach { point ->
                                    TrendBar(
                                        label = formatDateLabel(point.date),
                                        value = point.value.toInt(),
                                        maxValue = maxValue.toInt(),
                                        modifier = Modifier.weight(1f)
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

@Composable
fun AnomaliesSection(
    state: com.exobrain.app.ui.viewmodel.AnalyticsUiState,
    anomalies: List<Anomaly>,
    onRetry: () -> Unit
) {
    Card(modifier = Modifier.fillMaxWidth()) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    text = "异常检测",
                    style = MaterialTheme.typography.titleMedium
                )
                TextButton(onClick = onRetry) {
                    val context = LocalContext.current
                    Text(context.getString(R.string.refresh))
                }
            }
            
            when (state) {
                is com.exobrain.app.ui.viewmodel.AnalyticsUiState.Loading -> {
                    LoadingState(modifier = Modifier.fillMaxWidth())
                }
                is com.exobrain.app.ui.viewmodel.AnalyticsUiState.Error -> {
                    ErrorState(
                        message = state.message,
                        onRetry = onRetry,
                        modifier = Modifier.fillMaxWidth()
                    )
                }
                is com.exobrain.app.ui.viewmodel.AnalyticsUiState.Success -> {
                    if (anomalies.isEmpty()) {
                        EmptyState(message = "未检测到异常", modifier = Modifier.fillMaxWidth())
                    } else {
                        anomalies.forEach { anomaly ->
                            AnomalyItem(anomaly = anomaly)
                        }
                    }
                }
            }
        }
    }
}

@Composable
fun EfficiencyStatCard(
    title: String,
    value: String,
    modifier: Modifier = Modifier
) {
    Card(modifier = modifier) {
        Column(
            modifier = Modifier.padding(16.dp),
            horizontalAlignment = Alignment.CenterHorizontally
        ) {
            Text(
                text = title,
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )
            Spacer(modifier = Modifier.height(8.dp))
            Text(
                text = value,
                style = MaterialTheme.typography.titleLarge
            )
        }
    }
}

@Composable
fun ActivityTypeItem(activityType: ActivityType) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .padding(vertical = 8.dp),
        verticalArrangement = Arrangement.spacedBy(4.dp)
    ) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.SpaceBetween
        ) {
            Text(
                text = getActivityTypeName(activityType.type),
                style = MaterialTheme.typography.bodyMedium
            )
            Text(
                text = "${activityType.count}次 ${activityType.percentage.toFixed(1)}%",
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )
        }
        LinearProgressIndicator(
            progress = (activityType.percentage / 100f).toFloat(),
            modifier = Modifier.fillMaxWidth()
        )
    }
}

@Composable
fun HourlyBar(
    hour: Int,
    count: Int,
    maxCount: Int,
    modifier: Modifier = Modifier
) {
    Column(
        modifier = modifier.height(150.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Bottom
    ) {
        Box(
            modifier = Modifier
                .fillMaxWidth()
                .weight(1f, fill = false)
                .height((count.toFloat() / maxCount * 130).dp.coerceAtLeast(4.dp))
                .background(
                    color = MaterialTheme.colorScheme.primary,
                    shape = androidx.compose.foundation.shape.RoundedCornerShape(topStart = 4.dp, topEnd = 4.dp)
                )
        )
        Text(
            text = hour.toString(),
            style = MaterialTheme.typography.labelSmall,
            modifier = Modifier.padding(top = 4.dp)
        )
    }
}

@Composable
fun TrendBar(
    label: String,
    value: Int,
    maxValue: Int,
    modifier: Modifier = Modifier
) {
    Column(
        modifier = modifier.height(200.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Bottom
    ) {
        Text(
            text = value.toString(),
            style = MaterialTheme.typography.labelSmall
        )
        Box(
            modifier = Modifier
                .fillMaxWidth()
                .weight(1f, fill = false)
                .height((value.toFloat() / maxValue * 150).dp.coerceAtLeast(4.dp))
                .background(
                    color = MaterialTheme.colorScheme.primary,
                    shape = androidx.compose.foundation.shape.RoundedCornerShape(topStart = 4.dp, topEnd = 4.dp)
                )
        )
        Text(
            text = label,
            style = MaterialTheme.typography.labelSmall,
            modifier = Modifier.padding(top = 4.dp)
        )
    }
}

@Composable
fun AnomalyItem(anomaly: Anomaly) {
    Card(
        modifier = Modifier.fillMaxWidth(),
        colors = CardDefaults.cardColors(
            containerColor = when (anomaly.severity) {
                "high" -> MaterialTheme.colorScheme.errorContainer
                "medium" -> MaterialTheme.colorScheme.tertiaryContainer
                else -> MaterialTheme.colorScheme.surfaceVariant
            }
        )
    ) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    text = getAnomalyTypeName(anomaly.type),
                    style = MaterialTheme.typography.titleSmall
                )
                Text(
                    text = getSeverityLabel(anomaly.severity),
                    style = MaterialTheme.typography.labelSmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
            Text(
                text = anomaly.description,
                style = MaterialTheme.typography.bodyMedium
            )
            Text(
                text = "检测时间：${formatTime(anomaly.detectedAt)}",
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )
        }
    }
}

private fun getActivityTypeName(type: String): String {
    return when (type) {
        "note" -> "笔记"
        "reminder" -> "提醒"
        "interaction" -> "互动"
        else -> type
    }
}

private fun getTrendLabel(trend: String): String {
    return when (trend) {
        "increasing" -> "上升"
        "decreasing" -> "下降"
        "stable" -> "稳定"
        else -> trend
    }
}

private fun getAnomalyTypeName(type: String): String {
    return when (type) {
        "reminder" -> "提醒"
        "interaction" -> "互动"
        "note" -> "笔记"
        else -> type
    }
}

private fun getSeverityLabel(severity: String): String {
    return when (severity) {
        "low" -> "低"
        "medium" -> "中"
        "high" -> "高"
        else -> severity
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

private fun formatDateLabel(dateStr: String): String {
    return try {
        // 尝试解析日期字符串（可能是 ISO 8601 格式或 yyyy-MM-dd）
        val date = if (dateStr.contains("T")) {
            java.time.Instant.parse(dateStr)
        } else {
            java.time.LocalDate.parse(dateStr).atStartOfDay(java.time.ZoneId.systemDefault()).toInstant()
        }
        java.time.format.DateTimeFormatter.ofPattern("MM-dd")
            .withZone(java.time.ZoneId.systemDefault())
            .format(date)
    } catch (e: Exception) {
        // 如果解析失败，尝试只提取月-日部分（假设格式为 yyyy-MM-dd）
        if (dateStr.length >= 10 && dateStr[4] == '-' && dateStr[7] == '-') {
            dateStr.substring(5, 10) // 提取 MM-dd 部分
        } else {
            dateStr.take(5) // 返回前5个字符
        }
    }
}

// ========== 模式预测部分 ==========

@Composable
fun PatternPredictionsSection(
    days: Int,
    onDaysChange: (Int) -> Unit,
    state: com.exobrain.app.ui.viewmodel.PatternUiState,
    predictions: List<PatternStats>,
    onRetry: () -> Unit,
    onGenerate: () -> Unit,
    patternViewModel: PatternViewModel? = null
) {
    StyledCard(modifier = Modifier.fillMaxWidth()) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    text = "模式预测",
                    style = MaterialTheme.typography.titleLarge
                )
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    var expanded by remember { mutableStateOf(false) }
                    ExposedDropdownMenuBox(
                        expanded = expanded,
                        onExpandedChange = { expanded = !expanded }
                    ) {
                        OutlinedTextField(
                            value = when (days) {
                                7 -> "未来7天"
                                14 -> "未来14天"
                                30 -> "未来30天"
                                else -> "未来${days}天"
                            },
                            onValueChange = {},
                            readOnly = true,
                            label = { Text("预测范围") },
                            trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(expanded = expanded) },
                            modifier = Modifier.menuAnchor().width(120.dp)
                        )
                        ExposedDropdownMenu(
                            expanded = expanded,
                            onDismissRequest = { expanded = false }
                        ) {
                            DropdownMenuItem(
                                text = { Text("未来7天") },
                                onClick = {
                                    onDaysChange(7)
                                    expanded = false
                                }
                            )
                            DropdownMenuItem(
                                text = { Text("未来14天") },
                                onClick = {
                                    onDaysChange(14)
                                    expanded = false
                                }
                            )
                            DropdownMenuItem(
                                text = { Text("未来30天") },
                                onClick = {
                                    onDaysChange(30)
                                    expanded = false
                                }
                            )
                        }
                    }
                    IconButton(onClick = onGenerate) {
                        Icon(
                            Icons.Default.Refresh,
                            contentDescription = "生成预测"
                        )
                    }
                }
            }
            
            when (state) {
                is com.exobrain.app.ui.viewmodel.PatternUiState.Loading -> {
                    LoadingState(
                        message = "加载预测中...",
                        modifier = Modifier
                            .fillMaxWidth()
                            .height(120.dp)
                    )
                }
                is com.exobrain.app.ui.viewmodel.PatternUiState.Error -> {
                    ErrorState(
                        message = (state as com.exobrain.app.ui.viewmodel.PatternUiState.Error).message,
                        onRetry = onRetry,
                        modifier = Modifier
                            .fillMaxWidth()
                            .height(200.dp)
                    )
                }
                is com.exobrain.app.ui.viewmodel.PatternUiState.Success -> {
                    if (predictions.isEmpty()) {
                        EmptyState(
                            message = "暂无模式预测\n系统会根据您的使用习惯生成预测",
                            modifier = Modifier
                                .fillMaxWidth()
                                .height(200.dp)
                        )
                    } else {
                        predictions.forEach { prediction ->
                            PatternPredictionItem(
                                prediction = prediction,
                                patternViewModel = patternViewModel,
                                onViewDetails = {
                                    // 查看详情
                                }
                            )
                        }
                    }
                }
            }
        }
    }
}

@Composable
fun PatternPredictionItem(
    prediction: PatternStats,
    patternViewModel: PatternViewModel? = null,
    onViewDetails: () -> Unit = {}
) {
    var showDetailsDialog by remember { mutableStateOf(false) }
    var accuracy by remember { mutableStateOf<com.exobrain.app.data.model.PatternAccuracy?>(null) }
    var loadingAccuracy by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()
    
    // 在Composable顶层收集patterns状态
    val patterns by if (patternViewModel != null) {
        patternViewModel.patterns.collectAsState()
    } else {
        remember { mutableStateOf(emptyList<com.exobrain.app.data.model.Pattern>()) }
    }
    
    Card(
        modifier = Modifier.fillMaxWidth(),
        colors = CardDefaults.cardColors(
            containerColor = MaterialTheme.colorScheme.surfaceVariant
        ),
        onClick = { showDetailsDialog = true }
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
                Column(modifier = Modifier.weight(1f)) {
                    Text(
                        text = prediction.name,
                        style = MaterialTheme.typography.titleMedium
                    )
                    Text(
                        text = getPatternTypeLabel(prediction.type),
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
                Text(
                    text = "${(prediction.confidence * 100).toInt()}%",
                    style = MaterialTheme.typography.titleSmall,
                    color = MaterialTheme.colorScheme.primary
                )
            }
            
            if (prediction.nextPredicted != null) {
                Row(
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    Icon(
                        Icons.Default.Schedule,
                        contentDescription = com.exobrain.app.ui.component.AccessibilityHelper.ICON,
                        modifier = Modifier.size(16.dp),
                        tint = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                    Text(
                        text = "预测时间: ${formatPredictionTime(prediction.nextPredicted)}",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
            }
            
            if (prediction.avgInterval != null) {
                Text(
                    text = "平均间隔: ${prediction.avgInterval.toInt()}天",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
            
            LinearProgressIndicator(
                progress = prediction.confidence.toFloat(),
                modifier = Modifier.fillMaxWidth(),
                color = MaterialTheme.colorScheme.primary
            )
            
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.End
            ) {
                TextButton(
                    onClick = {
                        showDetailsDialog = true
                        // 通过名称和类型匹配找到对应的模式ID
                        patternViewModel?.let { vm ->
                            val pattern = patterns.find { 
                                it.name == prediction.name && it.type == prediction.type 
                            }
                            
                            pattern?.let { p ->
                                loadingAccuracy = true
                                scope.launch {
                                    vm.getPatternAccuracy(p.id)
                                        .onSuccess { acc ->
                                            accuracy = acc
                                            loadingAccuracy = false
                                        }
                                        .onFailure {
                                            loadingAccuracy = false
                                        }
                                }
                            } ?: run {
                                loadingAccuracy = false
                            }
                        }
                    }
                ) {
                    Text("查看详情")
                }
            }
        }
    }
    
    if (showDetailsDialog) {
        AlertDialog(
            onDismissRequest = { showDetailsDialog = false },
            title = { Text(prediction.name) },
            text = {
                Column(
                    verticalArrangement = Arrangement.spacedBy(12.dp)
                ) {
                    Text("类型: ${getPatternTypeLabel(prediction.type)}")
                    Text("置信度: ${(prediction.confidence * 100).toInt()}%")
                    Text("频率: ${prediction.frequency}次")
                    if (prediction.lastSeen != null) {
                        Text("最后出现: ${formatTime(prediction.lastSeen)}")
                    }
                    if (prediction.nextPredicted != null) {
                        Text("预测时间: ${formatPredictionTime(prediction.nextPredicted)}")
                    }
                    if (prediction.avgInterval != null) {
                        Text("平均间隔: ${prediction.avgInterval.toInt()}天")
                    }
                    
                    if (loadingAccuracy) {
                        CircularProgressIndicator(modifier = Modifier.size(24.dp))
                    } else if (accuracy != null) {
                        Divider()
                        Text("准确度统计", style = MaterialTheme.typography.titleSmall)
                        Text("总预测数: ${accuracy!!.totalPredictions}")
                        Text("正确预测数: ${accuracy!!.correctPredictions}")
                        Text("准确率: ${(accuracy!!.accuracyRate * 100).toInt()}%")
                    }
                }
            },
            confirmButton = {
                TextButton(onClick = { showDetailsDialog = false }) {
                    Text("关闭")
                }
            }
        )
    }
}

// ========== 模式管理部分 ==========

@Composable
fun PatternManagementSection(
    patternViewModel: PatternViewModel
) {
    val patterns by patternViewModel.patterns.collectAsState()
    var showCreateDialog by remember { mutableStateOf(false) }
    var showEditDialog by remember { mutableStateOf<Pattern?>(null) }
    
    LaunchedEffect(Unit) {
        patternViewModel.loadPatterns()
    }
    
    StyledCard(modifier = Modifier.fillMaxWidth()) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    text = "模式管理",
                    style = MaterialTheme.typography.titleLarge
                )
                Button(onClick = { showCreateDialog = true }) {
                    Text("创建模式")
                }
            }
            
            if (patterns.isEmpty()) {
                EmptyState(
                    message = "暂无自定义模式",
                    modifier = Modifier.fillMaxWidth()
                )
            } else {
                patterns.forEach { pattern ->
                    PatternManagementItem(
                        pattern = pattern,
                        onEdit = { showEditDialog = pattern },
                        onDelete = {
                            patternViewModel.deletePattern(pattern.id)
                        },
                        onToggleActive = {
                            patternViewModel.updatePattern(
                                pattern.id,
                                isActive = !pattern.isActive,
                                description = null,
                                metadata = null
                            )
                        }
                    )
                }
            }
        }
    }
    
    if (showCreateDialog) {
        CreatePatternDialog(
            onDismiss = { showCreateDialog = false },
            onCreate = { type, name, description, keywords, metadata ->
                patternViewModel.createPattern(type, name, description, keywords, metadata)
                showCreateDialog = false
            }
        )
    }
    
    showEditDialog?.let { pattern ->
        EditPatternDialog(
            pattern = pattern,
            onDismiss = { showEditDialog = null },
            onUpdate = { isActive, description, metadata ->
                patternViewModel.updatePattern(pattern.id, isActive, description, metadata)
                showEditDialog = null
            }
        )
    }
}

@Composable
fun PatternManagementItem(
    pattern: Pattern,
    onEdit: () -> Unit,
    onDelete: () -> Unit,
    onToggleActive: () -> Unit
) {
    Card(
        modifier = Modifier.fillMaxWidth(),
        colors = CardDefaults.cardColors(
            containerColor = MaterialTheme.colorScheme.surfaceVariant
        )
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
                Column(modifier = Modifier.weight(1f)) {
                    Text(
                        text = pattern.name,
                        style = MaterialTheme.typography.titleMedium
                    )
                    Text(
                        text = getPatternTypeLabel(pattern.type),
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                    if (pattern.description != null) {
                        Text(
                            text = pattern.description,
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant
                        )
                    }
                }
                Switch(
                    checked = pattern.isActive,
                    onCheckedChange = { onToggleActive() }
                )
            }
            
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.End
            ) {
                TextButton(onClick = onEdit) {
                    Text("编辑")
                }
                TextButton(
                    onClick = onDelete,
                    colors = ButtonDefaults.textButtonColors(
                        contentColor = MaterialTheme.colorScheme.error
                    )
                ) {
                    Text("删除")
                }
            }
        }
    }
}

@Composable
fun CreatePatternDialog(
    onDismiss: () -> Unit,
    onCreate: (String, String, String?, List<String>?, Map<String, Any>?) -> Unit
) {
    var type by remember { mutableStateOf("custom") }
    var name by remember { mutableStateOf("") }
    var description by remember { mutableStateOf("") }
    var keywordsText by remember { mutableStateOf("") }
    
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text("创建模式") },
        text = {
            Column(
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                var expanded by remember { mutableStateOf(false) }
                ExposedDropdownMenuBox(
                    expanded = expanded,
                    onExpandedChange = { expanded = !expanded }
                ) {
                    OutlinedTextField(
                        value = getPatternTypeLabel(type),
                        onValueChange = {},
                        readOnly = true,
                        label = { Text("类型") },
                        trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(expanded = expanded) },
                        modifier = Modifier
                            .fillMaxWidth()
                            .menuAnchor()
                    )
                    ExposedDropdownMenu(
                        expanded = expanded,
                        onDismissRequest = { expanded = false }
                    ) {
                        listOf("meeting", "time", "workday", "learning", "social", "periodic", "topic", "custom").forEach { t ->
                            DropdownMenuItem(
                                text = { Text(getPatternTypeLabel(t)) },
                                onClick = {
                                    type = t
                                    expanded = false
                                }
                            )
                        }
                    }
                }
                OutlinedTextField(
                    value = name,
                    onValueChange = { name = it },
                    label = { Text("名称") },
                    modifier = Modifier.fillMaxWidth()
                )
                OutlinedTextField(
                    value = description,
                    onValueChange = { description = it },
                    label = { Text("描述（可选）") },
                    modifier = Modifier.fillMaxWidth(),
                    maxLines = 3
                )
                OutlinedTextField(
                    value = keywordsText,
                    onValueChange = { keywordsText = it },
                    label = { Text("关键词（逗号分隔，可选）") },
                    modifier = Modifier.fillMaxWidth()
                )
            }
        },
        confirmButton = {
            Button(
                onClick = {
                    val keywords = if (keywordsText.isNotBlank()) {
                        keywordsText.split(",").map { it.trim() }.filter { it.isNotBlank() }
                    } else null
                    onCreate(type, name, if (description.isNotBlank()) description else null, keywords, null)
                },
                enabled = name.isNotBlank()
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
fun EditPatternDialog(
    pattern: Pattern,
    onDismiss: () -> Unit,
    onUpdate: (Boolean?, String?, Map<String, Any>?) -> Unit
) {
    var isActive by remember { mutableStateOf(pattern.isActive) }
    var description by remember { mutableStateOf(pattern.description ?: "") }
    
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text("编辑模式") },
        text = {
            Column(
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Text("激活状态")
                    Switch(checked = isActive, onCheckedChange = { isActive = it })
                }
                OutlinedTextField(
                    value = description,
                    onValueChange = { description = it },
                    label = { Text("描述") },
                    modifier = Modifier.fillMaxWidth(),
                    maxLines = 3
                )
            }
        },
        confirmButton = {
            Button(
                onClick = {
                    onUpdate(isActive, if (description.isNotBlank()) description else null, null)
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

private fun getPatternTypeLabel(type: String): String {
    return when (type) {
        "meeting" -> "会议"
        "time" -> "时间"
        "workday" -> "工作日"
        "learning" -> "学习"
        "social" -> "社交"
        "periodic" -> "周期性"
        "topic" -> "主题"
        "custom" -> "自定义"
        else -> type
    }
}

private fun formatPredictionTime(timeStr: String): String {
    return try {
        val instant = java.time.Instant.parse(timeStr)
        val formatter = java.time.format.DateTimeFormatter.ofPattern("MM-dd HH:mm")
            .withZone(java.time.ZoneId.systemDefault())
        formatter.format(instant)
    } catch (e: Exception) {
        timeStr
    }
}

private fun Double.toFixed(decimals: Int): String {
    return "%.${decimals}f".format(this)
}

