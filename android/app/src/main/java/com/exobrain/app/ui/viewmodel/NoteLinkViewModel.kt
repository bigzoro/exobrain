package com.exobrain.app.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.model.NoteLink
import com.exobrain.app.data.repository.NoteLinkRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class NoteLinkViewModel(
    private val noteLinkRepository: NoteLinkRepository = NoteLinkRepository()
) : ViewModel() {
    
    private val _uiState = MutableStateFlow<NoteLinkUiState>(NoteLinkUiState.Idle)
    val uiState: StateFlow<NoteLinkUiState> = _uiState.asStateFlow()
    
    private val _links = MutableStateFlow<List<NoteLink>>(emptyList())
    val links: StateFlow<List<NoteLink>> = _links.asStateFlow()
    
    private val _backlinks = MutableStateFlow<List<NoteLink>>(emptyList())
    val backlinks: StateFlow<List<NoteLink>> = _backlinks.asStateFlow()
    
    fun loadNoteLinks(noteId: Long) {
        viewModelScope.launch {
            _uiState.value = NoteLinkUiState.Loading
            
            // 加载出链和入链
            noteLinkRepository.getNoteLinks(noteId)
                .onSuccess { linksList ->
                    _links.value = linksList
                }
                .onFailure { error ->
                    _uiState.value = NoteLinkUiState.Error(error.message ?: "加载链接失败")
                }
            
            noteLinkRepository.getNoteBacklinks(noteId)
                .onSuccess { backlinksList ->
                    _backlinks.value = backlinksList
                }
                .onFailure { error ->
                    _uiState.value = NoteLinkUiState.Error(error.message ?: "加载反向链接失败")
                }
            
            _uiState.value = NoteLinkUiState.Success
        }
    }
    
    fun createNoteLink(noteId: Long, toNoteId: Long, label: String? = null) {
        viewModelScope.launch {
            _uiState.value = NoteLinkUiState.Loading
            noteLinkRepository.createNoteLink(noteId, toNoteId, label)
                .onSuccess {
                    loadNoteLinks(noteId)
                    _uiState.value = NoteLinkUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = NoteLinkUiState.Error(error.message ?: "创建链接失败")
                }
        }
    }
    
    fun deleteNoteLink(noteId: Long, linkId: Long) {
        viewModelScope.launch {
            _uiState.value = NoteLinkUiState.Loading
            noteLinkRepository.deleteNoteLink(noteId, linkId)
                .onSuccess {
                    loadNoteLinks(noteId)
                    _uiState.value = NoteLinkUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = NoteLinkUiState.Error(error.message ?: "删除链接失败")
                }
        }
    }
    
    fun parseNoteLinks(noteId: Long) {
        viewModelScope.launch {
            _uiState.value = NoteLinkUiState.Loading
            noteLinkRepository.parseNoteLinks(noteId)
                .onSuccess { result ->
                    loadNoteLinks(noteId)
                    _uiState.value = NoteLinkUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = NoteLinkUiState.Error(error.message ?: "解析链接失败")
                }
        }
    }
}

sealed class NoteLinkUiState {
    object Idle : NoteLinkUiState()
    object Loading : NoteLinkUiState()
    object Success : NoteLinkUiState()
    data class Error(val message: String) : NoteLinkUiState()
}

