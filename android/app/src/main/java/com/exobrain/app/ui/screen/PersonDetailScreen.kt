package com.exobrain.app.ui.screen

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.model.*
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.ErrorState
import com.exobrain.app.ui.component.LoadingState
import com.exobrain.app.ui.viewmodel.PersonDetailViewModel
import com.exobrain.app.ui.viewmodel.PersonDetailUiState
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter

@Composable
fun PersonDetailScreen(
    personId: Long,
    onNavigateBack: () -> Unit,
    onEdit: (Person) -> Unit = {},
    personDetailViewModel: PersonDetailViewModel = remember { PersonDetailViewModel() }
) {
    val uiState by personDetailViewModel.uiState.collectAsState()
    val personDetail by personDetailViewModel.personDetail.collectAsState()
    
    LaunchedEffect(personId) {
        personDetailViewModel.loadPerson(personId)
    }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("联系人详情") },
                navigationIcon = {
                    IconButton(onClick = onNavigateBack) {
                        Icon(Icons.Default.ArrowBack, contentDescription = "返回")
                    }
                },
                actions = {
                    personDetail?.let { detail ->
                        IconButton(onClick = {
                            onEdit(Person(
                                id = detail.id,
                                name = detail.name,
                                birthday = null,
                                notes = null,
                                stats = detail.stats,
                                createdAt = null,
                                updatedAt = null
                            ))
                        }) {
                            Icon(Icons.Default.Edit, contentDescription = "编辑")
                        }
                    }
                }
            )
        }
    ) { padding ->
        val currentState = uiState // Fix smart cast
        when (currentState) {
            is PersonDetailUiState.Loading -> {
                LoadingState()
            }
            is PersonDetailUiState.Error -> {
                ErrorState(
                    message = currentState.message,
                    onRetry = { personDetailViewModel.loadPerson(personId) }
                )
            }
            is PersonDetailUiState.Success -> {
                personDetail?.let { currentPerson ->
                    Column(
                        modifier = Modifier
                            .fillMaxSize()
                            .padding(padding)
                            .padding(16.dp)
                            .verticalScroll(rememberScrollState()),
                        verticalArrangement = Arrangement.spacedBy(16.dp)
                    ) {
                        // 头部：姓名和统计
                        Card(modifier = Modifier.fillMaxWidth()) {
                            Column(
                                modifier = Modifier.padding(24.dp),
                                horizontalAlignment = Alignment.CenterHorizontally
                            ) {
                                Icon(
                                    imageVector = Icons.Default.Person,
                                    contentDescription = null,
                                    modifier = Modifier.size(80.dp),
                                    tint = MaterialTheme.colorScheme.primary
                                )
                                Spacer(modifier = Modifier.height(16.dp))
                                Text(
                                    text = currentPerson.name,
                                    style = MaterialTheme.typography.headlineMedium
                                )
                                
                                // 统计信息
                                currentPerson.stats?.let { stats ->
                                    Spacer(modifier = Modifier.height(16.dp))
                                    Row(
                                        modifier = Modifier.fillMaxWidth(),
                                        horizontalArrangement = Arrangement.SpaceEvenly
                                    ) {
                                        StatPill("笔记", stats.notes.toString())
                                        StatPill("提醒", stats.reminders.toString())
                                        StatPill("承诺", stats.promisesPending.toString())
                                    }
                                }
                            }
                        }
                        
                        // 联系方式
                        Card(modifier = Modifier.fillMaxWidth()) {
                            Column(
                                modifier = Modifier.padding(16.dp),
                                verticalArrangement = Arrangement.spacedBy(12.dp)
                            ) {
                                Text(
                                    text = "联系方式",
                                    style = MaterialTheme.typography.titleMedium
                                )
                                
                                if (currentPerson.contacts.isNullOrEmpty()) {
                                    Text(
                                        text = "暂无联系方式",
                                        style = MaterialTheme.typography.bodySmall,
                                        color = MaterialTheme.colorScheme.onSurfaceVariant
                                    )
                                } else {
                                    currentPerson.contacts.forEach { contact ->
                                        ContactItem(contact = contact)
                                    }
                                }
                                
                                Divider()
                                
                                // 添加联系方式表单
                                AddContactForm(
                                    onAdd = { kind, value, note ->
                                        personDetailViewModel.addContact(personId, kind, value, note)
                                    }
                                )
                            }
                        }
                        
                        // 生日信息
                        currentPerson.birthday?.let { birthday ->
                            Card(modifier = Modifier.fillMaxWidth()) {
                                Row(
                                    modifier = Modifier
                                        .fillMaxWidth()
                                        .padding(16.dp),
                                    horizontalArrangement = Arrangement.spacedBy(16.dp),
                                    verticalAlignment = Alignment.CenterVertically
                                ) {
                                    Icon(
                                        imageVector = Icons.Default.Cake,
                                        contentDescription = null,
                                        tint = MaterialTheme.colorScheme.primary
                                    )
                                    Column(modifier = Modifier.weight(1f)) {
                                        Text(
                                            text = "生日",
                                            style = MaterialTheme.typography.labelMedium,
                                            color = MaterialTheme.colorScheme.onSurfaceVariant
                                        )
                                        Text(
                                            text = formatPersonBirthday(birthday),
                                            style = MaterialTheme.typography.bodyLarge
                                        )
                                        if (birthday.nextAt != null && birthday.daysLeft != null) {
                                            Text(
                                                text = "下次：${formatDate(birthday.nextAt)}（剩余 ${birthday.daysLeft} 天）",
                                                style = MaterialTheme.typography.bodySmall,
                                                color = MaterialTheme.colorScheme.onSurfaceVariant
                                            )
                                        }
                                    }
                                }
                            }
                        }
                        
                        // 承诺/跟进
                        Card(modifier = Modifier.fillMaxWidth()) {
                            Column(
                                modifier = Modifier.padding(16.dp),
                                verticalArrangement = Arrangement.spacedBy(12.dp)
                            ) {
                                Text(
                                    text = "承诺 / 跟进",
                                    style = MaterialTheme.typography.titleMedium
                                )
                                
                                if (currentPerson.openPromises.isNullOrEmpty()) {
                                    Text(
                                        text = "暂无待办",
                                        style = MaterialTheme.typography.bodySmall,
                                        color = MaterialTheme.colorScheme.onSurfaceVariant
                                    )
                                } else {
                                    currentPerson.openPromises.forEach { promise ->
                                        PromiseItem(
                                            promise = promise,
                                            onMarkDone = {
                                                personDetailViewModel.markPromiseDone(promise.id, personId)
                                            }
                                        )
                                    }
                                }
                                
                                Divider()
                                
                                // 添加承诺表单
                                AddPromiseForm(
                                    onAdd = { text, dueAt ->
                                        personDetailViewModel.addPromise(personId, text, dueAt)
                                    }
                                )
                            }
                        }
                        
                        // 相关笔记
                        if (!currentPerson.recentNotes.isNullOrEmpty()) {
                            Card(modifier = Modifier.fillMaxWidth()) {
                                Column(
                                    modifier = Modifier.padding(16.dp),
                                    verticalArrangement = Arrangement.spacedBy(8.dp)
                                ) {
                                    Text(
                                        text = "相关笔记（最近）",
                                        style = MaterialTheme.typography.titleMedium
                                    )
                                    currentPerson.recentNotes.forEach { note ->
                                        NoteItem(note = note)
                                    }
                                }
                            }
                        }
                        
                        // 即将到来的提醒
                        if (!currentPerson.upcomingReminders.isNullOrEmpty()) {
                            Card(modifier = Modifier.fillMaxWidth()) {
                                Column(
                                    modifier = Modifier.padding(16.dp),
                                    verticalArrangement = Arrangement.spacedBy(8.dp)
                                ) {
                                    Text(
                                        text = "即将到来的提醒",
                                        style = MaterialTheme.typography.titleMedium
                                    )
                                    currentPerson.upcomingReminders.forEach { reminder ->
                                        ReminderItem(reminder = reminder)
                                    }
                                }
                            }
                        }
                    }
                } ?: run {
                    EmptyState(message = "联系人不存在")
                }
            }
        }
    }
}

@Composable
fun StatPill(label: String, value: String) {
    Column(horizontalAlignment = Alignment.CenterHorizontally) {
        Text(
            text = value,
            style = MaterialTheme.typography.titleLarge,
            color = MaterialTheme.colorScheme.primary
        )
        Text(
            text = label,
            style = MaterialTheme.typography.labelSmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant
        )
    }
}

@Composable
fun ContactItem(contact: Contact) {
    Row(
        modifier = Modifier.fillMaxWidth(),
        horizontalArrangement = Arrangement.SpaceBetween,
        verticalAlignment = Alignment.CenterVertically
    ) {
        Column(modifier = Modifier.weight(1f)) {
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(
                    text = contact.kind,
                    style = MaterialTheme.typography.labelMedium,
                    color = MaterialTheme.colorScheme.primary
                )
                Text(
                    text = contact.value,
                    style = MaterialTheme.typography.bodyMedium
                )
            }
            if (!contact.note.isNullOrBlank()) {
                Text(
                    text = contact.note,
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
        }
    }
}

@Composable
fun AddContactForm(onAdd: (String, String, String?) -> Unit) {
    var kind by remember { mutableStateOf("phone") }
    var value by remember { mutableStateOf("") }
    var note by remember { mutableStateOf("") }
    var expanded by remember { mutableStateOf(false) }
    
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        ExposedDropdownMenuBox(
            expanded = expanded,
            onExpandedChange = { expanded = !expanded },
            modifier = Modifier.fillMaxWidth()
        ) {
            OutlinedTextField(
                value = when (kind) {
                    "phone" -> "电话"
                    "email" -> "邮箱"
                    "wechat" -> "微信"
                    else -> "其他"
                },
                onValueChange = {},
                readOnly = true,
                label = { Text("类型") },
                trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(expanded = expanded) },
                modifier = Modifier.menuAnchor().fillMaxWidth()
            )
            ExposedDropdownMenu(
                expanded = expanded,
                onDismissRequest = { expanded = false }
            ) {
                listOf("phone", "email", "wechat", "other").forEach { k ->
                    DropdownMenuItem(
                        text = {
                            Text(
                                when (k) {
                                    "phone" -> "电话"
                                    "email" -> "邮箱"
                                    "wechat" -> "微信"
                                    else -> "其他"
                                }
                            )
                        },
                        onClick = {
                            kind = k
                            expanded = false
                        }
                    )
                }
            }
        }
        
        OutlinedTextField(
            value = value,
            onValueChange = { value = it },
            label = { Text("号码/邮箱/ID") },
            modifier = Modifier.fillMaxWidth()
        )
        
        OutlinedTextField(
            value = note,
            onValueChange = { note = it },
            label = { Text("备注（可选）") },
            modifier = Modifier.fillMaxWidth()
        )
        
        Button(
            onClick = {
                if (value.isNotBlank()) {
                    onAdd(kind, value, note.takeIf { it.isNotBlank() })
                    value = ""
                    note = ""
                }
            },
            modifier = Modifier.fillMaxWidth(),
            enabled = value.isNotBlank()
        ) {
            Text("添加")
        }
    }
}

@Composable
fun PromiseItem(promise: Promise, onMarkDone: () -> Unit) {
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
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically
        ) {
            Column(modifier = Modifier.weight(1f)) {
                Text(
                    text = promise.text,
                    style = MaterialTheme.typography.bodyMedium
                )
                if (promise.dueAt != null) {
                    Text(
                        text = "截止：${formatDate(promise.dueAt)}",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
            }
            Button(
                onClick = onMarkDone,
                modifier = Modifier.padding(start = 8.dp)
            ) {
                Text("完成", style = MaterialTheme.typography.labelSmall)
            }
        }
    }
}

@Composable
fun AddPromiseForm(onAdd: (String, String?) -> Unit) {
    var text by remember { mutableStateOf("") }
    var dueAt by remember { mutableStateOf("") }
    
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        OutlinedTextField(
            value = text,
            onValueChange = { text = it },
            label = { Text("例如：周五之前把报价发给我") },
            modifier = Modifier.fillMaxWidth()
        )
        
        OutlinedTextField(
            value = dueAt,
            onValueChange = { dueAt = it },
            label = { Text("截止日期（YYYY-MM-DD，可选）") },
            modifier = Modifier.fillMaxWidth()
        )
        
        Button(
            onClick = {
                if (text.isNotBlank()) {
                    onAdd(text, dueAt.takeIf { it.isNotBlank() })
                    text = ""
                    dueAt = ""
                }
            },
            modifier = Modifier.fillMaxWidth(),
            enabled = text.isNotBlank()
        ) {
            Text("添加")
        }
    }
}

@Composable
fun NoteItem(note: Note) {
    Row(
        modifier = Modifier.fillMaxWidth(),
        horizontalArrangement = Arrangement.SpaceBetween,
        verticalAlignment = Alignment.CenterVertically
    ) {
        Column(modifier = Modifier.weight(1f)) {
            Text(
                text = note.title,
                style = MaterialTheme.typography.bodyMedium
            )
            if (note.createdAt != null) {
                Text(
                    text = formatDate(note.createdAt),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
        }
    }
}

@Composable
fun ReminderItem(reminder: Reminder) {
    Row(
        modifier = Modifier.fillMaxWidth(),
        horizontalArrangement = Arrangement.SpaceBetween,
        verticalAlignment = Alignment.CenterVertically
    ) {
        Column(modifier = Modifier.weight(1f)) {
            Text(
                text = reminder.text,
                style = MaterialTheme.typography.bodyMedium
            )
            if (reminder.whenAt != null) {
                Text(
                    text = formatDate(reminder.whenAt ?: ""),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
        }
    }
}

private fun formatBirthday(birthday: BirthdayInfo): String {
    val parts = mutableListOf<String>()
    birthday.year?.let { parts.add("${it}年") }
    parts.add("${birthday.month}月${birthday.day}日")
    return parts.joinToString("")
}

private fun formatPersonBirthday(birthday: PersonBirthdayInfo): String {
    val parts = mutableListOf<String>()
    birthday.year?.let { parts.add("${it}年") }
    parts.add("${birthday.month}月${birthday.day}日")
    return parts.joinToString("")
}

private fun formatDate(dateStr: String): String {
    if (dateStr.isBlank()) return ""
    return try {
        val instant = Instant.parse(dateStr)
        val formatter = DateTimeFormatter.ofPattern("yyyy-MM-dd")
            .withZone(ZoneId.systemDefault())
        formatter.format(instant)
    } catch (e: Exception) {
        dateStr
    }
}
