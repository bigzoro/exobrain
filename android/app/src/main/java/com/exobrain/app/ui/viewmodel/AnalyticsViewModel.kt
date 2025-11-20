package com.exobrain.app.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.model.Anomaly
import com.exobrain.app.data.model.TimeUsageAnalysis
import com.exobrain.app.data.model.TrendAnalysis
import com.exobrain.app.data.repository.AnalyticsRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class AnalyticsViewModel(
    private val analyticsRepository: AnalyticsRepository = AnalyticsRepository()
) : ViewModel() {
    
    private val _timeUsageState = MutableStateFlow<AnalyticsUiState>(AnalyticsUiState.Loading)
    val timeUsageState: StateFlow<AnalyticsUiState> = _timeUsageState.asStateFlow()
    
    private val _timeUsage = MutableStateFlow<TimeUsageAnalysis?>(null)
    val timeUsage: StateFlow<TimeUsageAnalysis?> = _timeUsage.asStateFlow()
    
    private val _trendState = MutableStateFlow<AnalyticsUiState>(AnalyticsUiState.Loading)
    val trendState: StateFlow<AnalyticsUiState> = _trendState.asStateFlow()
    
    private val _trend = MutableStateFlow<TrendAnalysis?>(null)
    val trend: StateFlow<TrendAnalysis?> = _trend.asStateFlow()
    
    private val _anomaliesState = MutableStateFlow<AnalyticsUiState>(AnalyticsUiState.Loading)
    val anomaliesState: StateFlow<AnalyticsUiState> = _anomaliesState.asStateFlow()
    
    private val _anomalies = MutableStateFlow<List<Anomaly>>(emptyList())
    val anomalies: StateFlow<List<Anomaly>> = _anomalies.asStateFlow()
    
    fun loadTimeUsage(period: String? = null, days: Int? = null) {
        viewModelScope.launch {
            _timeUsageState.value = AnalyticsUiState.Loading
            analyticsRepository.getTimeUsageAnalysis(period, days)
                .onSuccess { analysis ->
                    _timeUsage.value = analysis
                    _timeUsageState.value = AnalyticsUiState.Success
                }
                .onFailure { error ->
                    _timeUsageState.value = AnalyticsUiState.Error(error.message ?: "加载失败")
                }
        }
    }
    
    fun loadTrends(type: String? = null, period: String? = null, days: Int? = null) {
        viewModelScope.launch {
            _trendState.value = AnalyticsUiState.Loading
            analyticsRepository.getTrendAnalysis(type, period, days)
                .onSuccess { analysis ->
                    _trend.value = analysis
                    _trendState.value = AnalyticsUiState.Success
                }
                .onFailure { error ->
                    _trendState.value = AnalyticsUiState.Error(error.message ?: "加载失败")
                }
        }
    }
    
    fun loadAnomalies() {
        viewModelScope.launch {
            _anomaliesState.value = AnalyticsUiState.Loading
            analyticsRepository.getAnomalies()
                .onSuccess { anomaliesList ->
                    _anomalies.value = anomaliesList
                    _anomaliesState.value = AnalyticsUiState.Success
                }
                .onFailure { error ->
                    _anomaliesState.value = AnalyticsUiState.Error(error.message ?: "加载失败")
                }
        }
    }
}

sealed class AnalyticsUiState {
    object Loading : AnalyticsUiState()
    object Success : AnalyticsUiState()
    data class Error(val message: String) : AnalyticsUiState()
}

