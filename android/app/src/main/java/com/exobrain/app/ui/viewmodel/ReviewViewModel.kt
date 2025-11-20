package com.exobrain.app.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.model.ReviewCard
import com.exobrain.app.data.model.ReviewSession
import com.exobrain.app.data.model.ReviewStats
import com.exobrain.app.data.repository.ReviewRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class ReviewViewModel(
    private val reviewRepository: ReviewRepository = ReviewRepository()
) : ViewModel() {
    
    private val _uiState = MutableStateFlow<ReviewUiState>(ReviewUiState.Loading)
    val uiState: StateFlow<ReviewUiState> = _uiState.asStateFlow()
    
    private val _stats = MutableStateFlow<ReviewStats?>(null)
    val stats: StateFlow<ReviewStats?> = _stats.asStateFlow()
    
    private val _cards = MutableStateFlow<List<ReviewCard>>(emptyList())
    val cards: StateFlow<List<ReviewCard>> = _cards.asStateFlow()
    
    private val _dueCards = MutableStateFlow<List<ReviewCard>>(emptyList())
    val dueCards: StateFlow<List<ReviewCard>> = _dueCards.asStateFlow()
    
    private val _currentSession = MutableStateFlow<ReviewSession?>(null)
    val currentSession: StateFlow<ReviewSession?> = _currentSession.asStateFlow()
    
    private val _sessionStats = MutableStateFlow<SessionStats>(SessionStats())
    val sessionStats: StateFlow<SessionStats> = _sessionStats.asStateFlow()
    
    init {
        loadStats()
        loadCards()
    }
    
    fun loadStats() {
        viewModelScope.launch {
            reviewRepository.getStats()
                .onSuccess { statsData ->
                    _stats.value = statsData
                }
                .onFailure { error ->
                    _uiState.value = ReviewUiState.Error(error.message ?: "加载统计失败")
                }
        }
    }
    
    fun loadCards() {
        viewModelScope.launch {
            val params = mapOf("status" to "active", "limit" to "50")
            reviewRepository.listCards(params)
                .onSuccess { cardsList ->
                    _cards.value = cardsList
                }
                .onFailure { error ->
                    _uiState.value = ReviewUiState.Error(error.message ?: "加载卡片失败")
                }
        }
    }
    
    fun startReview() {
        viewModelScope.launch {
            _uiState.value = ReviewUiState.Loading
            reviewRepository.getDueCards(20)
                .onSuccess { dueCardsList ->
                    if (dueCardsList.isEmpty()) {
                        _uiState.value = ReviewUiState.Error("没有待复习的卡片")
                        return@onSuccess
                    }
                    
                    reviewRepository.startSession()
                        .onSuccess { session ->
                            _currentSession.value = session
                            _dueCards.value = dueCardsList
                            _sessionStats.value = SessionStats(
                                totalCards = dueCardsList.size,
                                reviewedCards = 0
                            )
                            _uiState.value = ReviewUiState.Reviewing
                        }
                        .onFailure { error ->
                            _uiState.value = ReviewUiState.Error(error.message ?: "开始复习失败")
                        }
                }
                .onFailure { error ->
                    _uiState.value = ReviewUiState.Error(error.message ?: "获取待复习卡片失败")
                }
        }
    }
    
    fun submitQuality(cardId: Long, quality: Int) {
        viewModelScope.launch {
            val sessionId = _currentSession.value?.id
            reviewRepository.submitReview(cardId, quality, sessionId)
                .onSuccess {
                    val currentStats = _sessionStats.value
                    _sessionStats.value = currentStats.copy(
                        reviewedCards = currentStats.reviewedCards + 1
                    )
                }
                .onFailure { error ->
                    _uiState.value = ReviewUiState.Error(error.message ?: "提交复习失败")
                }
        }
    }
    
    fun endReview() {
        viewModelScope.launch {
            val sessionId = _currentSession.value?.id
            if (sessionId != null) {
                val stats = _sessionStats.value
                reviewRepository.endSession(
                    sessionId,
                    stats.totalCards,
                    stats.reviewedCards
                )
            }
            
            _currentSession.value = null
            _dueCards.value = emptyList()
            _sessionStats.value = SessionStats()
            _uiState.value = ReviewUiState.Idle
            
            loadStats()
            loadCards()
        }
    }
    
    fun createCard(title: String, front: String, back: String) {
        viewModelScope.launch {
            reviewRepository.createCard(title, front, back)
                .onSuccess {
                    loadCards()
                    loadStats()
                }
                .onFailure { error ->
                    _uiState.value = ReviewUiState.Error(error.message ?: "创建卡片失败")
                }
        }
    }
    
    fun updateCard(id: Long, title: String, front: String, back: String) {
        viewModelScope.launch {
            reviewRepository.updateCard(id, title, front, back)
                .onSuccess {
                    loadCards()
                    loadStats()
                }
                .onFailure { error ->
                    _uiState.value = ReviewUiState.Error(error.message ?: "更新卡片失败")
                }
        }
    }
    
    fun deleteCard(id: Long) {
        viewModelScope.launch {
            reviewRepository.deleteCard(id)
                .onSuccess {
                    loadCards()
                    loadStats()
                }
                .onFailure { error ->
                    _uiState.value = ReviewUiState.Error(error.message ?: "删除卡片失败")
                }
        }
    }
}

sealed class ReviewUiState {
    object Idle : ReviewUiState()
    object Loading : ReviewUiState()
    object Reviewing : ReviewUiState()
    data class Error(val message: String) : ReviewUiState()
}

data class SessionStats(
    val totalCards: Int = 0,
    val reviewedCards: Int = 0,
    val newCards: Int = 0,
    val reviewCards: Int = 0
)

