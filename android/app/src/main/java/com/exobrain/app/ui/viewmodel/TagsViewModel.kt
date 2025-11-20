package com.exobrain.app.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.repository.Tag
import com.exobrain.app.data.repository.TagStats
import com.exobrain.app.data.repository.TagsRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class TagsViewModel(
    private val tagsRepository: TagsRepository = TagsRepository()
) : ViewModel() {
    
    private val _uiState = MutableStateFlow<TagsUiState>(TagsUiState.Idle)
    val uiState: StateFlow<TagsUiState> = _uiState.asStateFlow()
    
    private val _tags = MutableStateFlow<List<Tag>>(emptyList())
    val tags: StateFlow<List<Tag>> = _tags.asStateFlow()
    
    private val _tagStats = MutableStateFlow<TagStats?>(null)
    val tagStats: StateFlow<TagStats?> = _tagStats.asStateFlow()
    
    fun loadTags() {
        viewModelScope.launch {
            _uiState.value = TagsUiState.Loading
            
            tagsRepository.listTags()
                .onSuccess { tags ->
                    _tags.value = tags
                    _uiState.value = TagsUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = TagsUiState.Error(error.message ?: "加载标签失败")
                }
        }
    }
    
    fun loadTagStats() {
        viewModelScope.launch {
            tagsRepository.getTagStats()
                .onSuccess { stats ->
                    _tagStats.value = stats
                }
                .onFailure { error ->
                    android.util.Log.e("TagsViewModel", "Failed to load tag stats", error)
                }
        }
    }
    
    fun setTagColor(tag: String, color: String) {
        viewModelScope.launch {
            tagsRepository.setTagColor(tag, color)
                .onSuccess {
                    // 更新本地标签颜色
                    _tags.value = _tags.value.map { t ->
                        if (t.name == tag) {
                            t.copy(color = color)
                        } else {
                            t
                        }
                    }
                }
                .onFailure { error ->
                    _uiState.value = TagsUiState.Error(error.message ?: "设置标签颜色失败")
                }
        }
    }
    
    fun refresh() {
        loadTags()
        loadTagStats()
    }
}

sealed class TagsUiState {
    object Idle : TagsUiState()
    object Loading : TagsUiState()
    object Success : TagsUiState()
    data class Error(val message: String) : TagsUiState()
}

