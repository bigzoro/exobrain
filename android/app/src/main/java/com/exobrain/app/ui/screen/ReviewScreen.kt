package com.exobrain.app.ui.screen

import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material.icons.filled.Edit
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.model.ReviewCard
import com.exobrain.app.data.repository.ReviewRepository
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.ErrorState
import com.exobrain.app.ui.component.LoadingState
import com.exobrain.app.ui.component.StyledStatCard
import com.exobrain.app.ui.viewmodel.ReviewViewModel
import kotlin.math.roundToInt

@Composable
fun ReviewScreen(
    onNavigateBack: () -> Unit,
    reviewViewModel: ReviewViewModel = remember {
        ReviewViewModel(ReviewRepository())
    }
) {
    val uiState by reviewViewModel.uiState.collectAsState()
    val stats by reviewViewModel.stats.collectAsState()
    val cards by reviewViewModel.cards.collectAsState()
    val dueCards by reviewViewModel.dueCards.collectAsState()
    val sessionStats by reviewViewModel.sessionStats.collectAsState()
    
    var showCreateForm by remember { mutableStateOf(false) }
    var showCardList by remember { mutableStateOf(false) }
    var editingCard by remember { mutableStateOf<ReviewCard?>(null) }
    var currentIndex by remember { mutableStateOf(0) }
    var showAnswer by remember { mutableStateOf(false) }
    
    val currentCard = if (dueCards.isNotEmpty() && currentIndex < dueCards.size) {
        dueCards[currentIndex]
    } else {
        null
    }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("智能复习") },
                navigationIcon = {
                    IconButton(onClick = onNavigateBack) {
                        Icon(Icons.Default.ArrowBack, contentDescription = "返回")
                    }
                }
            )
        }
    ) { padding ->
        when (uiState) {
            is com.exobrain.app.ui.viewmodel.ReviewUiState.Reviewing -> {
                // 复习模式
                ReviewModeContent(
                    currentCard = currentCard,
                    showAnswer = showAnswer,
                    onShowAnswer = { showAnswer = true },
                    onQualitySubmit = { quality ->
                        currentCard?.let { card ->
                            reviewViewModel.submitQuality(card.id, quality)
                            if (currentIndex < dueCards.size - 1) {
                                currentIndex++
                                showAnswer = false
                            } else {
                                reviewViewModel.endReview()
                            }
                        }
                    },
                    progress = if (dueCards.isNotEmpty()) {
                        ((currentIndex + 1).toFloat() / dueCards.size) * 100f
                    } else {
                        0f
                    },
                    onEndReview = {
                        reviewViewModel.endReview()
                        currentIndex = 0
                        showAnswer = false
                    },
                    modifier = Modifier
                        .fillMaxSize()
                        .padding(padding)
                )
            }
            else -> {
                // 仪表盘模式
                ReviewDashboardContent(
                    stats = stats,
                    cards = cards,
                    showCardList = showCardList,
                    showCreateForm = showCreateForm,
                    editingCard = editingCard,
                    onToggleCardList = { showCardList = !showCardList },
                    onToggleCreateForm = { showCreateForm = !showCreateForm },
                    onStartReview = {
                        reviewViewModel.startReview()
                        currentIndex = 0
                        showAnswer = false
                    },
                    onCreateCard = { title, front, back ->
                        reviewViewModel.createCard(title, front, back)
                        showCreateForm = false
                    },
                    onEditCard = { card ->
                        editingCard = card
                    },
                    onUpdateCard = { id, title, front, back ->
                        reviewViewModel.updateCard(id, title, front, back)
                        editingCard = null
                    },
                    onDeleteCard = { id ->
                        reviewViewModel.deleteCard(id)
                    },
                    onCancelEdit = {
                        editingCard = null
                    },
                    hasDueCards = stats?.dueCards ?: 0 > 0,
                    modifier = Modifier
                        .fillMaxSize()
                        .padding(padding)
                )
            }
        }
    }
}

@Composable
fun ReviewDashboardContent(
    stats: com.exobrain.app.data.model.ReviewStats?,
    cards: List<ReviewCard>,
    showCardList: Boolean,
    showCreateForm: Boolean,
    editingCard: ReviewCard?,
    onToggleCardList: () -> Unit,
    onToggleCreateForm: () -> Unit,
    onStartReview: () -> Unit,
    onCreateCard: (String, String, String) -> Unit,
    onEditCard: (ReviewCard) -> Unit,
    onUpdateCard: (Long, String, String, String) -> Unit,
    onDeleteCard: (Long) -> Unit,
    onCancelEdit: () -> Unit,
    hasDueCards: Boolean,
    modifier: Modifier = Modifier
) {
    LazyColumn(
        modifier = modifier,
        contentPadding = PaddingValues(16.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp)
    ) {
        // 统计卡片
        item {
            Text(
                text = "复习统计",
                style = MaterialTheme.typography.titleLarge
            )
        }
        
        item {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                StyledStatCard(
                    title = "总卡片数",
                    value = (stats?.totalCards ?: 0).toString(),
                    modifier = Modifier.weight(1f)
                )
                StyledStatCard(
                    title = "待复习",
                    value = (stats?.dueCards ?: 0).toString(),
                    modifier = Modifier.weight(1f)
                )
            }
        }
        
        item {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                StyledStatCard(
                    title = "今日复习",
                    value = (stats?.reviewedToday ?: 0).toString(),
                    modifier = Modifier.weight(1f)
                )
                StyledStatCard(
                    title = "平均掌握度",
                    value = String.format("%.1f", stats?.avgMastery ?: 0.0),
                    modifier = Modifier.weight(1f)
                )
            }
        }
        
        // 操作按钮
        item {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(8.dp)
            ) {
                Button(
                    onClick = onStartReview,
                    enabled = hasDueCards,
                    modifier = Modifier.weight(1f)
                ) {
                    Text("开始复习 (${stats?.dueCards ?: 0})")
                }
                OutlinedButton(
                    onClick = onToggleCardList,
                    modifier = Modifier.weight(1f)
                ) {
                    Text(if (showCardList) "隐藏列表" else "显示列表")
                }
                OutlinedButton(
                    onClick = onToggleCreateForm,
                    modifier = Modifier.weight(1f)
                ) {
                    Text(if (showCreateForm) "取消" else "创建")
                }
            }
        }
        
        // 创建卡片表单
        if (showCreateForm) {
            item {
                CreateCardForm(
                    onCreate = onCreateCard,
                    onCancel = onToggleCreateForm
                )
            }
        }
        
        // 编辑卡片对话框
        editingCard?.let { card ->
            item {
                EditCardForm(
                    card = card,
                    onUpdate = { title, front, back ->
                        onUpdateCard(card.id, title, front, back)
                    },
                    onCancel = onCancelEdit
                )
            }
        }
        
        // 卡片列表
        if (showCardList) {
            item {
                Text(
                    text = "所有卡片",
                    style = MaterialTheme.typography.titleMedium,
                    modifier = Modifier.padding(vertical = 8.dp)
                )
            }
            items(cards, key = { it.id }) { card ->
                ReviewCardItem(
                    card = card,
                    onEdit = { onEditCard(card) },
                    onDelete = { onDeleteCard(card.id) }
                )
            }
        }
    }
}

@Composable
fun ReviewModeContent(
    currentCard: ReviewCard?,
    showAnswer: Boolean,
    onShowAnswer: () -> Unit,
    onQualitySubmit: (Int) -> Unit,
    progress: Float,
    onEndReview: () -> Unit,
    modifier: Modifier = Modifier
) {
    if (currentCard == null) {
        Column(
            modifier = modifier.fillMaxSize(),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.Center
        ) {
            Text("复习完成！", style = MaterialTheme.typography.headlineMedium)
            Spacer(modifier = Modifier.height(16.dp))
            Button(onClick = onEndReview) {
                Text("结束复习")
            }
        }
        return
    }
    
    Column(
        modifier = modifier.fillMaxSize(),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(16.dp)
    ) {
        // 进度条
        LinearProgressIndicator(
            progress = progress / 100f,
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 16.dp)
        )
        Text(
            text = "${(progress).roundToInt()}%",
            style = MaterialTheme.typography.bodySmall
        )
        
        Spacer(modifier = Modifier.height(32.dp))
        
        // 复习卡片
        ReviewCardFlip(
            card = currentCard,
            showAnswer = showAnswer,
            onShowAnswer = onShowAnswer,
            onQualitySubmit = onQualitySubmit
        )
    }
}

@Composable
fun ReviewCardFlip(
    card: ReviewCard,
    showAnswer: Boolean,
    onShowAnswer: () -> Unit,
    onQualitySubmit: (Int) -> Unit
) {
    val rotationYState = animateFloatAsState(
        targetValue = if (showAnswer) 180f else 0f,
        animationSpec = tween(600)
    )
    
    Box(
        modifier = Modifier
            .fillMaxWidth()
            .height(400.dp)
            .padding(16.dp),
        contentAlignment = Alignment.Center
    ) {
        Card(
            modifier = Modifier
                .fillMaxWidth()
                .fillMaxHeight()
                .graphicsLayer {
                    rotationY = rotationYState.value
                    cameraDistance = 12f * density
                }
                .clip(RoundedCornerShape(16.dp)),
            elevation = CardDefaults.cardElevation(defaultElevation = 8.dp)
        ) {
            if (rotationYState.value < 90f) {
                // 正面
                CardFront(
                    card = card,
                    onShowAnswer = onShowAnswer
                )
            } else {
                // 背面
                CardBack(
                    card = card,
                    onQualitySubmit = onQualitySubmit
                )
            }
        }
    }
}

@Composable
fun CardFront(
    card: ReviewCard,
    onShowAnswer: () -> Unit
) {
    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(24.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center
    ) {
        Text(
            text = card.title,
            style = MaterialTheme.typography.titleLarge,
            modifier = Modifier.padding(bottom = 16.dp)
        )
        Text(
            text = card.front,
            style = MaterialTheme.typography.bodyLarge
        )
        Spacer(modifier = Modifier.height(32.dp))
        Button(onClick = onShowAnswer) {
            Text("显示答案")
        }
    }
}

@Composable
fun CardBack(
    card: ReviewCard,
    onQualitySubmit: (Int) -> Unit
) {
    val qualityLabels = listOf(
        "完全忘记",
        "困难",
        "困难但能回忆",
        "容易",
        "很容易",
        "完全掌握"
    )
    
    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(24.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center
    ) {
        Text(
            text = card.title,
            style = MaterialTheme.typography.titleLarge,
            modifier = Modifier.padding(bottom = 16.dp)
        )
        Text(
            text = card.back,
            style = MaterialTheme.typography.bodyLarge
        )
        Spacer(modifier = Modifier.height(32.dp))
        
        // 质量按钮
        Column(
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            qualityLabels.forEachIndexed { index, label ->
                Button(
                    onClick = { onQualitySubmit(index) },
                    modifier = Modifier.fillMaxWidth()
                ) {
                    Text(label)
                }
            }
        }
    }
}

@Composable
fun CreateCardForm(
    onCreate: (String, String, String) -> Unit,
    onCancel: () -> Unit
) {
    var title by remember { mutableStateOf("") }
    var front by remember { mutableStateOf("") }
    var back by remember { mutableStateOf("") }
    
    Card(
        modifier = Modifier.fillMaxWidth()
    ) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            Text("创建复习卡片", style = MaterialTheme.typography.titleMedium)
            
            OutlinedTextField(
                value = title,
                onValueChange = { title = it },
                label = { Text("标题") },
                modifier = Modifier.fillMaxWidth(),
                singleLine = true
            )
            
            OutlinedTextField(
                value = front,
                onValueChange = { front = it },
                label = { Text("正面（问题）") },
                modifier = Modifier.fillMaxWidth(),
                minLines = 3
            )
            
            OutlinedTextField(
                value = back,
                onValueChange = { back = it },
                label = { Text("背面（答案）") },
                modifier = Modifier.fillMaxWidth(),
                minLines = 5
            )
            
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(8.dp)
            ) {
                OutlinedButton(
                    onClick = onCancel,
                    modifier = Modifier.weight(1f)
                ) {
                    Text("取消")
                }
                Button(
                    onClick = {
                        if (title.isNotBlank() && front.isNotBlank() && back.isNotBlank()) {
                            onCreate(title, front, back)
                            title = ""
                            front = ""
                            back = ""
                        }
                    },
                    enabled = title.isNotBlank() && front.isNotBlank() && back.isNotBlank(),
                    modifier = Modifier.weight(1f)
                ) {
                    Text("创建")
                }
            }
        }
    }
}

@Composable
fun EditCardForm(
    card: ReviewCard,
    onUpdate: (String, String, String) -> Unit,
    onCancel: () -> Unit
) {
    var title by remember { mutableStateOf(card.title) }
    var front by remember { mutableStateOf(card.front) }
    var back by remember { mutableStateOf(card.back) }
    
    Card(
        modifier = Modifier.fillMaxWidth()
    ) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            Text("编辑复习卡片", style = MaterialTheme.typography.titleMedium)
            
            OutlinedTextField(
                value = title,
                onValueChange = { title = it },
                label = { Text("标题") },
                modifier = Modifier.fillMaxWidth(),
                singleLine = true
            )
            
            OutlinedTextField(
                value = front,
                onValueChange = { front = it },
                label = { Text("正面（问题）") },
                modifier = Modifier.fillMaxWidth(),
                minLines = 3
            )
            
            OutlinedTextField(
                value = back,
                onValueChange = { back = it },
                label = { Text("背面（答案）") },
                modifier = Modifier.fillMaxWidth(),
                minLines = 5
            )
            
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(8.dp)
            ) {
                OutlinedButton(
                    onClick = onCancel,
                    modifier = Modifier.weight(1f)
                ) {
                    Text("取消")
                }
                Button(
                    onClick = {
                        if (title.isNotBlank() && front.isNotBlank() && back.isNotBlank()) {
                            onUpdate(title, front, back)
                        }
                    },
                    enabled = title.isNotBlank() && front.isNotBlank() && back.isNotBlank(),
                    modifier = Modifier.weight(1f)
                ) {
                    Text("保存")
                }
            }
        }
    }
}

@Composable
fun ReviewCardItem(
    card: ReviewCard,
    onEdit: () -> Unit,
    onDelete: () -> Unit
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
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    text = card.title,
                    style = MaterialTheme.typography.titleMedium
                )
                if (card.masteryLevel != null) {
                    Text(
                        text = "掌握度: ${card.masteryLevel}/5",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
            }
            
            Text(
                text = card.front,
                style = MaterialTheme.typography.bodyMedium
            )
            
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(8.dp)
            ) {
                if (card.nextReviewAt != null) {
                    Text(
                        text = "下次复习: ${card.nextReviewAt}",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
                if (card.repetitions != null) {
                    Text(
                        text = "复习次数: ${card.repetitions}",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
            }
            
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.End
            ) {
                TextButton(onClick = onEdit) {
                    Icon(Icons.Default.Edit, contentDescription = null)
                    Spacer(modifier = Modifier.width(4.dp))
                    Text("编辑")
                }
                TextButton(
                    onClick = onDelete,
                    colors = ButtonDefaults.textButtonColors(
                        contentColor = MaterialTheme.colorScheme.error
                    )
                ) {
                    Icon(Icons.Default.Delete, contentDescription = null)
                    Spacer(modifier = Modifier.width(4.dp))
                    Text("删除")
                }
            }
        }
    }
}

