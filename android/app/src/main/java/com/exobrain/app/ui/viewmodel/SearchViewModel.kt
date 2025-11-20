package com.exobrain.app.ui.viewmodel

import android.content.Context
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.local.SearchHistoryManager
import com.exobrain.app.data.model.SearchResponse
import com.exobrain.app.data.repository.SearchRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import kotlinx.coroutines.delay

class SearchViewModel(
    private val searchRepository: SearchRepository,
    context: Context? = null
) : ViewModel() {
    
    private val searchHistoryManager = context?.let { SearchHistoryManager.getInstance(it) }
    
    private val _uiState = MutableStateFlow<SearchUiState>(SearchUiState.Idle)
    val uiState: StateFlow<SearchUiState> = _uiState.asStateFlow()
    
    private val _searchResults = MutableStateFlow<SearchResponse?>(null)
    val searchResults: StateFlow<SearchResponse?> = _searchResults.asStateFlow()
    
    private val _searchHistory = MutableStateFlow<List<String>>(emptyList())
    val searchHistory: StateFlow<List<String>> = _searchHistory.asStateFlow()
    
    private val _searchSuggestions = MutableStateFlow<List<String>>(emptyList())
    val searchSuggestions: StateFlow<List<String>> = _searchSuggestions.asStateFlow()
    
    private var searchJob: kotlinx.coroutines.Job? = null
    
    init {
        loadSearchHistory()
    }
    
    /**
     * 更新搜索建议（从历史记录中匹配）
     */
    fun updateSuggestions(query: String) {
        if (query.isBlank() || query.length < 2) {
            _searchSuggestions.value = emptyList()
            return
        }
        
        val queryLower = query.lowercase()
        val matched = _searchHistory.value
            .filter { it.lowercase().contains(queryLower) }
            .distinct()
            .take(5)
        
        _searchSuggestions.value = matched
    }
    
    /**
     * 搜索（带防抖）
     */
    fun search(query: String, type: String? = null, debounceMs: Long = 300) {
        if (query.isBlank()) {
            _uiState.value = SearchUiState.Idle
            _searchResults.value = null
            _searchSuggestions.value = emptyList()
            return
        }
        
        // 更新搜索建议
        updateSuggestions(query)
        
        // 取消之前的搜索任务
        searchJob?.cancel()
        
        // 创建新的搜索任务（带防抖）
        searchJob = viewModelScope.launch {
            delay(debounceMs)
            
            _uiState.value = SearchUiState.Loading
            
            searchRepository.search(query, type)
                .onSuccess { results ->
                    _searchResults.value = results
                    _uiState.value = SearchUiState.Success
                    // 保存搜索历史
                    searchHistoryManager?.addSearchHistory(query)
                    loadSearchHistory()
                    _searchSuggestions.value = emptyList()
                }
                .onFailure { error ->
                    _uiState.value = SearchUiState.Error(error.message ?: "搜索失败")
                }
        }
    }
    
    /**
     * 立即搜索（不防抖）
     */
    fun searchImmediate(query: String, type: String? = null) {
        if (query.isBlank()) {
            _uiState.value = SearchUiState.Idle
            _searchResults.value = null
            return
        }
        
        searchJob?.cancel()
        
        viewModelScope.launch {
            _uiState.value = SearchUiState.Loading
            
            searchRepository.search(query, type)
                .onSuccess { results ->
                    _searchResults.value = results
                    _uiState.value = SearchUiState.Success
                    // 保存搜索历史
                    searchHistoryManager?.addSearchHistory(query)
                    loadSearchHistory()
                }
                .onFailure { error ->
                    _uiState.value = SearchUiState.Error(error.message ?: "搜索失败")
                }
        }
    }
    
    /**
     * 加载搜索历史
     */
    fun loadSearchHistory() {
        _searchHistory.value = searchHistoryManager?.getSearchHistory() ?: emptyList()
    }
    
    /**
     * 清除搜索历史
     */
    fun clearSearchHistory() {
        searchHistoryManager?.clearSearchHistory()
        loadSearchHistory()
    }
    
    /**
     * 删除单条搜索历史
     */
    fun removeSearchHistory(query: String) {
        searchHistoryManager?.removeSearchHistory(query)
        loadSearchHistory()
    }
    
    fun clearSearch() {
        _uiState.value = SearchUiState.Idle
        _searchResults.value = null
        _searchSuggestions.value = emptyList()
    }
    
    /**
     * 高级搜索
     */
    fun searchAdvanced(
        query: String? = null,
        type: String? = null,
        startDate: String? = null,
        endDate: String? = null,
        tags: List<String>? = null,
        limit: Int? = null
    ) {
        searchJob?.cancel()
        
        viewModelScope.launch {
            _uiState.value = SearchUiState.Loading
            
            searchRepository.searchAdvanced(query, type, startDate, endDate, tags, limit)
                .onSuccess { results ->
                    _searchResults.value = results
                    _uiState.value = SearchUiState.Success
                    // 保存搜索历史
                    if (query != null && query.isNotBlank()) {
                        searchHistoryManager?.addSearchHistory(query)
                        loadSearchHistory()
                    }
                }
                .onFailure { error ->
                    _uiState.value = SearchUiState.Error(error.message ?: "高级搜索失败")
                }
        }
    }
}

sealed class SearchUiState {
    object Idle : SearchUiState()
    object Loading : SearchUiState()
    object Success : SearchUiState()
    data class Error(val message: String) : SearchUiState()
}

