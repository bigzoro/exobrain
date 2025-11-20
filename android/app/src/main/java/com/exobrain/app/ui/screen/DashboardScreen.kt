package com.exobrain.app.ui.screen

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.local.database.ExobrainDatabase
import com.exobrain.app.data.model.Note
import com.exobrain.app.data.model.Person
import com.exobrain.app.data.model.Reminder
import com.exobrain.app.data.repository.NoteRepository
import com.exobrain.app.data.repository.PersonRepository
import com.exobrain.app.data.repository.ReminderRepository
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.GlobalSearchBar
import com.exobrain.app.ui.component.SyncStatusIndicator
import com.exobrain.app.ui.component.StyledCard
import com.exobrain.app.ui.component.StyledStatCard
import com.exobrain.app.ui.component.StyledQuickActionButton
import com.exobrain.app.ui.component.StyledTopAppBarDefaults
import com.exobrain.app.ui.design.DesignSystem
import kotlinx.coroutines.launch
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId
import java.time.format.DateTimeFormatter

data class DashboardStats(
    val todayRemindersCount: Int = 0,
    val weekNotesCount: Int = 0,
    val totalPeopleCount: Int = 0,
    val pendingPromisesCount: Int = 0
)

@Composable
fun DashboardScreen(
    onLogout: () -> Unit,
    onNavigateToNotes: () -> Unit,
    onNavigateToReminders: () -> Unit,
    onNavigateToChat: () -> Unit,
    onNavigateToPeople: () -> Unit = {},
    onNavigateToSearch: () -> Unit = {},
    onNavigateToImageRecognize: () -> Unit = {},
    onNavigateToSettings: () -> Unit = {},
    onNavigateToPromises: () -> Unit = {},
    onNavigateToTimeline: () -> Unit = {},
    onNavigateToKnowledgeCenter: () -> Unit = {},
    onNavigateToReview: () -> Unit = {},
    onNavigateToHabits: () -> Unit = {},
    onNavigateToAnalytics: () -> Unit = {},
    onNavigateToVoiceNote: () -> Unit = {},
    onNavigateToGraph: () -> Unit = {},
    onNavigateToMap: () -> Unit = {},
    onNavigateToCalendar: () -> Unit = {},
    onNavigateToFolders: () -> Unit = {},
    onNavigateToWorkflows: () -> Unit = {},
    onNavigateToVoiceCommand: () -> Unit = {},
    onNavigateToNoteDetail: (Long) -> Unit = {},
    onNavigateToReminderDetail: (Long) -> Unit = {},
    onNavigateToPersonDetail: (Long) -> Unit = {}
) {
    val screenStart = System.currentTimeMillis()
    android.util.Log.d("DashboardScreen", "Composition started")
    
    val context = LocalContext.current
    // 延迟初始化数据库和仓库，避免阻塞主线程
    var database by remember { mutableStateOf<ExobrainDatabase?>(null) }
    var noteRepository by remember { mutableStateOf<NoteRepository?>(null) }
    var reminderRepository by remember { mutableStateOf<ReminderRepository?>(null) }
    
    val personRepoStart = System.currentTimeMillis()
    val personRepository = remember { PersonRepository() }
    android.util.Log.d("DashboardScreen", "PersonRepository init took ${System.currentTimeMillis() - personRepoStart}ms")
    
    // 待同步数量已由SyncStatusManager管理，不再需要本地状态
    var todayReminders by remember { mutableStateOf<List<Reminder>>(emptyList()) }
    var recentNotes by remember { mutableStateOf<List<Note>>(emptyList()) }
    var recentPeople by remember { mutableStateOf<List<Person>>(emptyList()) }
    var stats by remember { mutableStateOf(DashboardStats()) }
    val scope = rememberCoroutineScope()
    
    // 延迟初始化数据库和仓库
    LaunchedEffect(Unit) {
        val dbInitStart = System.currentTimeMillis()
        android.util.Log.d("DashboardScreen", "Database init LaunchedEffect started")
        // 在后台线程初始化数据库
        kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.IO) {
            val dbGetStart = System.currentTimeMillis()
            database = ExobrainDatabase.getDatabase(context)
            android.util.Log.d("DashboardScreen", "ExobrainDatabase.getDatabase took ${System.currentTimeMillis() - dbGetStart}ms")
            
            database?.let { db ->
                val repoStart = System.currentTimeMillis()
                noteRepository = NoteRepository(database = db)
                reminderRepository = ReminderRepository(database = db)
                android.util.Log.d("DashboardScreen", "Repositories init took ${System.currentTimeMillis() - repoStart}ms")
            }
        }
        android.util.Log.d("DashboardScreen", "Database init LaunchedEffect completed, took ${System.currentTimeMillis() - dbInitStart}ms")
    }
    
    fun loadDashboardData() {
        val currentReminderRepo = reminderRepository
        val currentNoteRepo = noteRepository
        val currentPersonRepo = personRepository
        
        if (currentReminderRepo == null || currentNoteRepo == null) {
            return
        }
        
        scope.launch(kotlinx.coroutines.Dispatchers.IO) {
            // 同步状态由SyncManager管理，不需要手动加载
            
            // 加载今日提醒
            currentReminderRepo.listReminders()
                .onSuccess { reminders ->
                    val today = LocalDate.now()
                    val todayStart = today.atStartOfDay(ZoneId.systemDefault()).toInstant()
                    val todayEnd = today.plusDays(1).atStartOfDay(ZoneId.systemDefault()).toInstant()
                    
                    val filtered = reminders.filter { reminder ->
                        val whenTime = reminder.whenAt?.let { Instant.parse(it) }
                            ?: return@filter false
                        whenTime >= todayStart && whenTime < todayEnd && reminder.status == "pending"
                    }.take(5)
                    
                    kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.Main) {
                        todayReminders = filtered
                        stats = stats.copy(todayRemindersCount = filtered.size)
                    }
                }
            
            // 加载最近笔记（最近一周）
            currentNoteRepo.listNotes()
                .onSuccess { notes ->
                    val weekAgo = LocalDate.now().minusDays(7)
                        .atStartOfDay(ZoneId.systemDefault()).toInstant()
                    
                    val filtered = notes.filter { note ->
                        note.createdAt?.let { Instant.parse(it) >= weekAgo } ?: false
                    }.sortedByDescending { it.createdAt }
                        .take(5)
                    
                    kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.Main) {
                        recentNotes = filtered
                        stats = stats.copy(weekNotesCount = filtered.size)
                    }
                }
            
            // 加载最近联系人
            currentPersonRepo.searchPeople(limit = 10)
                .onSuccess { people ->
                    val filtered = people.take(5)
                    kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.Main) {
                        recentPeople = filtered
                        stats = stats.copy(totalPeopleCount = people.size)
                    }
                }
        }
    }
    
    // 延迟加载数据，等待数据库初始化完成
    LaunchedEffect(database) {
        if (database != null && noteRepository != null && reminderRepository != null) {
            // 再延迟一点，确保UI先渲染
            kotlinx.coroutines.delay(50)
            loadDashboardData()
        }
    }
    
    val scaffoldStart = System.currentTimeMillis()
    android.util.Log.d("DashboardScreen", "About to compose Scaffold, elapsed: ${System.currentTimeMillis() - screenStart}ms")
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { 
                    Text(
                        text = "仪表盘",
                        style = MaterialTheme.typography.titleLarge,
                        fontWeight = FontWeight.Bold
                    )
                },
                actions = {
                    IconButton(onClick = onNavigateToSettings) {
                        Icon(Icons.Default.Settings, contentDescription = "设置")
                    }
                },
                colors = StyledTopAppBarDefaults.topAppBarColors
            )
        }
    ) { padding ->
        // 简化：先显示最基本的内容，避免复杂组件阻塞
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(padding)
                .padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            // 显示基本统计（简化版）
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                Card(
                    modifier = Modifier.weight(1f),
                    colors = CardDefaults.cardColors(
                        containerColor = MaterialTheme.colorScheme.primaryContainer
                    )
                ) {
                    Column(
                        modifier = Modifier.padding(16.dp),
                        horizontalAlignment = Alignment.CenterHorizontally
                    ) {
                        Text(
                            text = stats.todayRemindersCount.toString(),
                            style = MaterialTheme.typography.headlineMedium,
                            fontWeight = FontWeight.Bold
                        )
                        Text(
                            text = "今日提醒",
                            style = MaterialTheme.typography.bodySmall
                        )
                    }
                }
                Card(
                    modifier = Modifier.weight(1f),
                    colors = CardDefaults.cardColors(
                        containerColor = MaterialTheme.colorScheme.secondaryContainer
                    )
                ) {
                    Column(
                        modifier = Modifier.padding(16.dp),
                        horizontalAlignment = Alignment.CenterHorizontally
                    ) {
                        Text(
                            text = stats.weekNotesCount.toString(),
                            style = MaterialTheme.typography.headlineMedium,
                            fontWeight = FontWeight.Bold
                        )
                        Text(
                            text = "本周笔记",
                            style = MaterialTheme.typography.bodySmall
                        )
                    }
                }
                Card(
                    modifier = Modifier.weight(1f),
                    colors = CardDefaults.cardColors(
                        containerColor = MaterialTheme.colorScheme.tertiaryContainer
                    )
                ) {
                    Column(
                        modifier = Modifier.padding(16.dp),
                        horizontalAlignment = Alignment.CenterHorizontally
                    ) {
                        Text(
                            text = stats.totalPeopleCount.toString(),
                            style = MaterialTheme.typography.headlineMedium,
                            fontWeight = FontWeight.Bold
                        )
                        Text(
                            text = "联系人",
                            style = MaterialTheme.typography.bodySmall
                        )
                    }
                }
            }
            
            // 快速操作按钮
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(8.dp)
            ) {
                Button(
                    onClick = onNavigateToNotes,
                    modifier = Modifier.weight(1f)
                ) {
                    Icon(Icons.Default.Description, contentDescription = null)
                    Spacer(modifier = Modifier.width(8.dp))
                    Text("笔记")
                }
                Button(
                    onClick = onNavigateToReminders,
                    modifier = Modifier.weight(1f)
                ) {
                    Icon(Icons.Default.Notifications, contentDescription = null)
                    Spacer(modifier = Modifier.width(8.dp))
                    Text("提醒")
                }
                Button(
                    onClick = onNavigateToChat,
                    modifier = Modifier.weight(1f)
                ) {
                    Icon(Icons.Default.ChatBubble, contentDescription = null)
                    Spacer(modifier = Modifier.width(8.dp))
                    Text("聊天")
                }
            }
            
            // 显示加载状态
            if (database == null) {
                Box(
                    modifier = Modifier.fillMaxWidth(),
                    contentAlignment = Alignment.Center
                ) {
                    CircularProgressIndicator()
                }
            }
        }
        
        // 延迟加载完整内容
        LaunchedEffect(database) {
            if (database != null && noteRepository != null && reminderRepository != null) {
                kotlinx.coroutines.delay(100)
                loadDashboardData()
            }
        }
    }
    
    LaunchedEffect(Unit) {
        android.util.Log.d("DashboardScreen", "Composition completed, total time: ${System.currentTimeMillis() - screenStart}ms")
    }
}


@Composable
fun TodayReminderItem(
    reminder: Reminder,
    onClick: () -> Unit
) {
    Card(
        onClick = onClick,
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(12.dp),
        colors = CardDefaults.cardColors(
            containerColor = MaterialTheme.colorScheme.surfaceVariant.copy(alpha = 0.3f)
        )
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(12.dp),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically
        ) {
            Column(modifier = Modifier.weight(1f)) {
                Text(
                    text = formatReminderTime(reminder.whenAt),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.primary,
                    fontWeight = FontWeight.Medium
                )
                Spacer(modifier = Modifier.height(6.dp))
                Text(
                    text = reminder.text,
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurface
                )
            }
            FilterChip(
                selected = false,
                onClick = { },
                label = { 
                    Text(
                        reminder.status,
                        style = MaterialTheme.typography.labelSmall
                    ) 
                },
                modifier = Modifier.padding(start = 8.dp)
            )
        }
    }
}

@Composable
fun RecentNoteItem(
    note: Note,
    onClick: () -> Unit
) {
    StyledCard(
        onClick = onClick,
        modifier = Modifier.fillMaxWidth()
    ) {
        Column(
            verticalArrangement = Arrangement.spacedBy(4.dp)
        ) {
            Text(
                text = note.title,
                style = MaterialTheme.typography.titleSmall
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

@Composable
fun RecentPersonItem(
    person: Person,
    onClick: () -> Unit
) {
    StyledCard(
        onClick = onClick,
        modifier = Modifier.fillMaxWidth()
    ) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Icon(
                imageVector = Icons.Default.Person,
                contentDescription = null,
                modifier = Modifier.padding(end = 12.dp)
            )
            Text(
                text = person.name,
                style = MaterialTheme.typography.bodyLarge
            )
        }
    }
}

private fun formatReminderTime(timeStr: String?): String {
    if (timeStr == null) return ""
    return try {
        val instant = Instant.parse(timeStr)
        val formatter = DateTimeFormatter.ofPattern("HH:mm")
            .withZone(ZoneId.systemDefault())
        formatter.format(instant)
    } catch (e: Exception) {
        timeStr
    }
}

private fun formatTime(timeStr: String): String {
    return try {
        val instant = Instant.parse(timeStr)
        val formatter = DateTimeFormatter.ofPattern("MM-dd HH:mm")
            .withZone(ZoneId.systemDefault())
        formatter.format(instant)
    } catch (e: Exception) {
        timeStr
    }
}

