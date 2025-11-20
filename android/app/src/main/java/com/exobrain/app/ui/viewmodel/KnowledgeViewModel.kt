package com.exobrain.app.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.model.KnowledgeDailyResponse
import com.exobrain.app.data.model.KnowledgeItemResponse
import com.exobrain.app.data.model.KnowledgeSummaryResponse
import com.exobrain.app.data.repository.KnowledgeRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class KnowledgeViewModel(
    private val knowledgeRepository: KnowledgeRepository = KnowledgeRepository()
) : ViewModel() {
    
    private val _uiState = MutableStateFlow<KnowledgeUiState>(KnowledgeUiState.Loading)
    val uiState: StateFlow<KnowledgeUiState> = _uiState.asStateFlow()
    
    private val _dailyKnowledge = MutableStateFlow<KnowledgeDailyResponse?>(null)
    val dailyKnowledge: StateFlow<KnowledgeDailyResponse?> = _dailyKnowledge.asStateFlow()
    
    private val _summaries = MutableStateFlow<List<KnowledgeSummaryResponse>>(emptyList())
    val summaries: StateFlow<List<KnowledgeSummaryResponse>> = _summaries.asStateFlow()
    
    private val _searchResults = MutableStateFlow<List<KnowledgeItemResponse>>(emptyList())
    val searchResults: StateFlow<List<KnowledgeItemResponse>> = _searchResults.asStateFlow()
    
    fun loadDailyKnowledge(date: String? = null) {
        viewModelScope.launch {
            _uiState.value = KnowledgeUiState.Loading
            knowledgeRepository.getDailyKnowledge(date)
                .onSuccess { daily ->
                    _dailyKnowledge.value = daily
                    _uiState.value = KnowledgeUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = KnowledgeUiState.Error(error.message ?: "加载失败")
                }
        }
    }
    
    fun loadSummaries() {
        viewModelScope.launch {
            _uiState.value = KnowledgeUiState.Loading
            knowledgeRepository.getKnowledgeSummaries()
                .onSuccess { summariesList ->
                    _summaries.value = summariesList
                    _uiState.value = KnowledgeUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = KnowledgeUiState.Error(error.message ?: "加载失败")
                }
        }
    }
    
    fun searchKnowledge(query: String) {
        if (query.isBlank()) {
            _searchResults.value = emptyList()
            return
        }
        
        viewModelScope.launch {
            _uiState.value = KnowledgeUiState.Loading
            knowledgeRepository.searchKnowledge(query)
                .onSuccess { results ->
                    _searchResults.value = results
                    _uiState.value = KnowledgeUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = KnowledgeUiState.Error(error.message ?: "搜索失败")
                }
        }
    }
}

sealed class KnowledgeUiState {
    object Loading : KnowledgeUiState()
    object Success : KnowledgeUiState()
    data class Error(val message: String) : KnowledgeUiState()
}

