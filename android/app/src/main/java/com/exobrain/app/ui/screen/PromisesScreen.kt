package com.exobrain.app.ui.screen

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.model.Promise
import com.exobrain.app.data.repository.PromiseRepository
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.ErrorState
import com.exobrain.app.ui.component.LoadingState
import com.exobrain.app.ui.viewmodel.PromiseViewModel
import java.time.LocalDate
import java.time.format.DateTimeFormatter

@Composable
fun PromisesScreen(
    onNavigateBack: () -> Unit,
    onPersonClick: (Long) -> Unit = {},
    promiseViewModel: PromiseViewModel = remember {
        PromiseViewModel(PromiseRepository())
    }
) {
    val uiState by promiseViewModel.uiState.collectAsState()
    val groupedPromises by promiseViewModel.groupedPromises.collectAsState()
    val peopleNames by promiseViewModel.peopleNames.collectAsState()
    
    val sections = listOf(
        SectionInfo("today", "今日到期", groupedPromises.today),
        SectionInfo("week", "未来7天", groupedPromises.week),
        SectionInfo("overdue", "已逾期", groupedPromises.overdue),
        SectionInfo("future", "更远的未来", groupedPromises.future),
        SectionInfo("nodue", "未设截止", groupedPromises.noDue)
    )
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("承诺总览") },
                navigationIcon = {
                    IconButton(onClick = onNavigateBack) {
                        Icon(Icons.Default.ArrowBack, contentDescription = "返回")
                    }
                }
            )
        }
    ) { padding ->
        when (uiState) {
            is com.exobrain.app.ui.viewmodel.PromiseUiState.Loading -> {
                LoadingState(
                    modifier = Modifier
                        .fillMaxSize()
                        .padding(padding)
                )
            }
            is com.exobrain.app.ui.viewmodel.PromiseUiState.Error -> {
                ErrorState(
                    message = (uiState as com.exobrain.app.ui.viewmodel.PromiseUiState.Error).message,
                    onRetry = { promiseViewModel.loadPromises() },
                    modifier = Modifier
                        .fillMaxSize()
                        .padding(padding)
                )
            }
            is com.exobrain.app.ui.viewmodel.PromiseUiState.Success -> {
                LazyColumn(
                    modifier = Modifier
                        .fillMaxSize()
                        .padding(padding),
                    contentPadding = PaddingValues(16.dp),
                    verticalArrangement = Arrangement.spacedBy(24.dp)
                ) {
                    item {
                        Text(
                            text = "按时间分组：今日到期 / 未来7天 / 已逾期 / 更远的未来 / 未设截止",
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant
                        )
                    }
                    
                    sections.forEach { section ->
                        if (section.promises.isNotEmpty()) {
                            item {
                                SectionHeader(
                                    title = section.title,
                                    count = section.promises.size
                                )
                            }
                            items(section.promises, key = { it.id }) { promise ->
                                PromiseItem(
                                    promise = promise,
                                    personName = promise.personId?.let { peopleNames[it] },
                                    onDone = { promiseViewModel.markDone(promise) },
                                    onPersonClick = { promise.personId?.let { onPersonClick(it) } }
                                )
                            }
                        }
                    }
                    
                    // 如果所有分组都为空
                    if (sections.all { it.promises.isEmpty() }) {
                        item {
                            EmptyState(
                                message = "暂无承诺",
                                modifier = Modifier.fillMaxWidth()
                            )
                        }
                    }
                }
            }
        }
    }
}

data class SectionInfo(
    val key: String,
    val title: String,
    val promises: List<Promise>
)

@Composable
fun SectionHeader(
    title: String,
    count: Int
) {
    Row(
        modifier = Modifier.fillMaxWidth(),
        horizontalArrangement = Arrangement.SpaceBetween,
        verticalAlignment = Alignment.CenterVertically
    ) {
        Text(
            text = title,
            style = MaterialTheme.typography.titleMedium
        )
        Surface(
            shape = MaterialTheme.shapes.small,
            color = MaterialTheme.colorScheme.surfaceVariant
        ) {
            Text(
                text = count.toString(),
                modifier = Modifier.padding(horizontal = 8.dp, vertical = 4.dp),
                style = MaterialTheme.typography.labelSmall
            )
        }
    }
}

@Composable
fun PromiseItem(
    promise: Promise,
    personName: String? = null,
    onDone: () -> Unit,
    onPersonClick: () -> Unit = {}
) {
    Card(
        modifier = Modifier.fillMaxWidth()
    ) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.Top
            ) {
                Text(
                    text = promise.text,
                    style = MaterialTheme.typography.bodyLarge,
                    modifier = Modifier.weight(1f)
                )
                Button(
                    onClick = onDone,
                    colors = ButtonDefaults.buttonColors(
                        containerColor = MaterialTheme.colorScheme.primaryContainer
                    )
                ) {
                    Icon(
                        imageVector = Icons.Default.CheckCircle,
                        contentDescription = null,
                        modifier = Modifier.size(18.dp)
                    )
                    Spacer(modifier = Modifier.width(4.dp))
                    Text("完成")
                }
            }
            
            Divider()
            
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(16.dp)
            ) {
                if (promise.personId != null) {
                    TextButton(onClick = onPersonClick) {
                        Text(
                            text = personName ?: "Person #${promise.personId}",
                            style = MaterialTheme.typography.bodySmall
                        )
                    }
                }
                
                if (promise.dueAt != null) {
                    Text(
                        text = "截止：${formatDate(promise.dueAt)}",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                } else {
                    Text(
                        text = "未设截止",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
            }
        }
    }
}

private fun formatDate(dateString: String): String {
    return try {
        val date = LocalDate.parse(dateString.substring(0, 10))
        date.format(DateTimeFormatter.ofPattern("yyyy-MM-dd"))
    } catch (e: Exception) {
        dateString
    }
}

