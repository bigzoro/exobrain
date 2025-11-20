package com.exobrain.app.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.model.ActiveSuggestion
import com.exobrain.app.data.model.ContextualSuggestion
import com.exobrain.app.data.model.SuggestionContext
import com.exobrain.app.data.model.SuggestionPreferences
import com.exobrain.app.data.repository.SuggestionsRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class SuggestionsViewModel(
    private val suggestionsRepository: SuggestionsRepository = SuggestionsRepository()
) : ViewModel() {
    
    private val _uiState = MutableStateFlow<SuggestionsUiState>(SuggestionsUiState.Loading)
    val uiState: StateFlow<SuggestionsUiState> = _uiState.asStateFlow()
    
    private val _suggestions = MutableStateFlow<List<ActiveSuggestion>>(emptyList())
    val suggestions: StateFlow<List<ActiveSuggestion>> = _suggestions.asStateFlow()
    
    private val _dismissedIds = MutableStateFlow<Set<String>>(emptySet())
    val dismissedIds: StateFlow<Set<String>> = _dismissedIds.asStateFlow()
    
    private val _contextualSuggestions = MutableStateFlow<List<ContextualSuggestion>>(emptyList())
    val contextualSuggestions: StateFlow<List<ContextualSuggestion>> = _contextualSuggestions.asStateFlow()
    
    private val _suggestionContext = MutableStateFlow<SuggestionContext?>(null)
    val suggestionContext: StateFlow<SuggestionContext?> = _suggestionContext.asStateFlow()
    
    private val _preferences = MutableStateFlow<SuggestionPreferences?>(null)
    val preferences: StateFlow<SuggestionPreferences?> = _preferences.asStateFlow()
    
    fun loadSuggestions(time: String? = null, location: String? = null) {
        viewModelScope.launch {
            _uiState.value = SuggestionsUiState.Loading
            suggestionsRepository.getActiveSuggestions(time, location)
                .onSuccess { suggestionsList ->
                    _suggestions.value = suggestionsList
                    _uiState.value = SuggestionsUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = SuggestionsUiState.Error(error.message ?: "加载失败")
                }
        }
    }
    
    fun loadContextualSuggestions(limit: Int = 10, includeAnomalies: Boolean = true, includePredictions: Boolean = true) {
        viewModelScope.launch {
            _uiState.value = SuggestionsUiState.Loading
            suggestionsRepository.getContextualSuggestions(limit, includeAnomalies, includePredictions)
                .onSuccess { suggestions ->
                    _contextualSuggestions.value = suggestions
                    _uiState.value = SuggestionsUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = SuggestionsUiState.Error(error.message ?: "加载上下文建议失败")
                }
        }
    }
    
    fun loadSuggestionContext() {
        viewModelScope.launch {
            suggestionsRepository.getSuggestionContext()
                .onSuccess { context ->
                    _suggestionContext.value = context
                }
                .onFailure { error ->
                    android.util.Log.e("SuggestionsViewModel", "Failed to load suggestion context", error)
                }
        }
    }
    
    fun loadPreferences() {
        viewModelScope.launch {
            suggestionsRepository.getSuggestionPreferences()
                .onSuccess { prefs ->
                    _preferences.value = prefs
                }
                .onFailure { error ->
                    android.util.Log.e("SuggestionsViewModel", "Failed to load preferences", error)
                }
        }
    }
    
    fun updatePreferences(preferences: SuggestionPreferences) {
        viewModelScope.launch {
            suggestionsRepository.updateSuggestionPreferences(preferences)
                .onSuccess { updated ->
                    _preferences.value = updated
                }
                .onFailure { error ->
                    android.util.Log.e("SuggestionsViewModel", "Failed to update preferences", error)
                }
        }
    }
    
    fun dismissSuggestion(id: String) {
        _dismissedIds.value = _dismissedIds.value + id
    }
    
    fun clearDismissed() {
        _dismissedIds.value = emptySet()
    }
}

sealed class SuggestionsUiState {
    object Loading : SuggestionsUiState()
    object Success : SuggestionsUiState()
    data class Error(val message: String) : SuggestionsUiState()
}

