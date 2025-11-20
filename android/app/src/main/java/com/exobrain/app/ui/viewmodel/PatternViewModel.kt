package com.exobrain.app.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.model.Pattern
import com.exobrain.app.data.model.PatternStats
import com.exobrain.app.data.repository.PatternRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

sealed class PatternUiState {
    object Loading : PatternUiState()
    data class Error(val message: String) : PatternUiState()
    data class Success(val predictions: List<PatternStats>) : PatternUiState()
}

class PatternViewModel(
    private val repository: PatternRepository = PatternRepository()
) : ViewModel() {
    private val _uiState = MutableStateFlow<PatternUiState>(PatternUiState.Loading)
    val uiState: StateFlow<PatternUiState> = _uiState.asStateFlow()
    
    private val _predictions = MutableStateFlow<List<PatternStats>>(emptyList())
    val predictions: StateFlow<List<PatternStats>> = _predictions.asStateFlow()
    
    private val _patterns = MutableStateFlow<List<Pattern>>(emptyList())
    val patterns: StateFlow<List<Pattern>> = _patterns.asStateFlow()
    
    var selectedDays = 7
    
    fun loadPredictions(days: Int = 7) {
        viewModelScope.launch {
            _uiState.value = PatternUiState.Loading
            repository.getPatternPredictions(days)
                .onSuccess { predictions ->
                    _predictions.value = predictions
                    _uiState.value = PatternUiState.Success(predictions)
                }
                .onFailure { error ->
                    _uiState.value = PatternUiState.Error(error.message ?: "加载失败")
                }
        }
    }
    
    fun loadPatterns() {
        viewModelScope.launch {
            repository.listPatterns()
                .onSuccess { patterns ->
                    _patterns.value = patterns
                }
        }
    }
    
    fun generatePredictions(daysAhead: Int = 7) {
        viewModelScope.launch {
            repository.generatePredictions(daysAhead)
                .onSuccess {
                    loadPredictions(selectedDays)
                }
        }
    }
    
    fun recordPatternOccurred(id: Long, occurred: Boolean) {
        viewModelScope.launch {
            repository.recordPatternOccurred(id, occurred)
                .onSuccess {
                    loadPredictions(selectedDays)
                }
        }
    }
    
    fun createPattern(
        type: String,
        name: String,
        description: String?,
        keywords: List<String>?,
        metadata: Map<String, Any>?
    ) {
        viewModelScope.launch {
            repository.createPattern(type, name, description, keywords, metadata)
                .onSuccess {
                    loadPatterns() // 重新加载模式列表
                }
        }
    }
    
    fun updatePattern(
        id: Long,
        isActive: Boolean?,
        description: String?,
        metadata: Map<String, Any>?
    ) {
        viewModelScope.launch {
            repository.updatePattern(id, isActive, description, metadata)
                .onSuccess {
                    loadPatterns() // 重新加载模式列表
                    loadPredictions(selectedDays) // 重新加载预测
                }
        }
    }
    
    fun deletePattern(id: Long) {
        viewModelScope.launch {
            repository.deletePattern(id)
                .onSuccess {
                    loadPatterns() // 重新加载模式列表
                    loadPredictions(selectedDays) // 重新加载预测
                }
        }
    }
    
    suspend fun getPatternAccuracy(id: Long): Result<com.exobrain.app.data.model.PatternAccuracy> {
        return repository.getPatternAccuracy(id)
    }
}

