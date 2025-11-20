package com.exobrain.app.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.model.VoiceCommandHistory
import com.exobrain.app.data.model.VoiceCommandResponse
import com.exobrain.app.data.repository.VoiceCommandRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class VoiceCommandViewModel(
    private val voiceCommandRepository: VoiceCommandRepository = VoiceCommandRepository()
) : ViewModel() {
    
    private val _uiState = MutableStateFlow<VoiceCommandUiState>(VoiceCommandUiState.Idle)
    val uiState: StateFlow<VoiceCommandUiState> = _uiState.asStateFlow()
    
    private val _lastResponse = MutableStateFlow<VoiceCommandResponse?>(null)
    val lastResponse: StateFlow<VoiceCommandResponse?> = _lastResponse.asStateFlow()
    
    private val _history = MutableStateFlow<List<VoiceCommandHistory>>(emptyList())
    val history: StateFlow<List<VoiceCommandHistory>> = _history.asStateFlow()
    
    fun executeCommand(text: String) {
        viewModelScope.launch {
            _uiState.value = VoiceCommandUiState.Loading
            voiceCommandRepository.executeVoiceCommand(text)
                .onSuccess { response ->
                    _lastResponse.value = response
                    _uiState.value = VoiceCommandUiState.Success
                    loadHistory() // 重新加载历史记录
                }
                .onFailure { error ->
                    _uiState.value = VoiceCommandUiState.Error(error.message ?: "执行失败")
                }
        }
    }
    
    fun loadHistory() {
        viewModelScope.launch {
            voiceCommandRepository.listVoiceCommands()
                .onSuccess { historyList ->
                    _history.value = historyList
                }
                .onFailure { }
        }
    }
}

sealed class VoiceCommandUiState {
    object Idle : VoiceCommandUiState()
    object Loading : VoiceCommandUiState()
    object Success : VoiceCommandUiState()
    data class Error(val message: String) : VoiceCommandUiState()
}

