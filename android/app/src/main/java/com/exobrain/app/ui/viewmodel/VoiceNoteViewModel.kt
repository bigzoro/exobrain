package com.exobrain.app.ui.viewmodel

import android.content.Context
import android.content.Intent
import android.speech.RecognizerIntent
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.model.Note
import com.exobrain.app.data.repository.NoteRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class VoiceNoteViewModel(
    private val noteRepository: NoteRepository = NoteRepository()
) : ViewModel() {
    
    private val _uiState = MutableStateFlow<VoiceNoteUiState>(VoiceNoteUiState.Idle)
    val uiState: StateFlow<VoiceNoteUiState> = _uiState.asStateFlow()
    
    private val _content = MutableStateFlow<String>("")
    val content: StateFlow<String> = _content.asStateFlow()
    
    private val _recentNotes = MutableStateFlow<List<Note>>(emptyList())
    val recentNotes: StateFlow<List<Note>> = _recentNotes.asStateFlow()
    
    init {
        loadRecentNotes()
    }
    
    fun setContent(text: String) {
        _content.value = text
    }
    
    fun clearContent() {
        _content.value = ""
    }
    
    fun appendContent(text: String) {
        _content.value = if (_content.value.isBlank()) {
            text
        } else {
            "${_content.value}\n$text"
        }
    }
    
    fun setError(message: String) {
        _uiState.value = VoiceNoteUiState.Error(message)
    }
    
    fun saveNote() {
        if (_content.value.isBlank()) {
            _uiState.value = VoiceNoteUiState.Error("没有内容可保存")
            return
        }
        
        viewModelScope.launch {
            _uiState.value = VoiceNoteUiState.Saving
            val title = "语音笔记 ${java.time.LocalDateTime.now().format(java.time.format.DateTimeFormatter.ofPattern("yyyy-MM-dd HH:mm"))}"
            noteRepository.createNote(
                title = title,
                raw = _content.value.trim()
            )
                .onSuccess {
                    _content.value = ""
                    _uiState.value = VoiceNoteUiState.Saved
                    loadRecentNotes()
                }
                .onFailure { error ->
                    _uiState.value = VoiceNoteUiState.Error(error.message ?: "保存失败")
                }
        }
    }
    
    private fun loadRecentNotes() {
        viewModelScope.launch {
            noteRepository.listNotes()
                .onSuccess { notes ->
                    _recentNotes.value = notes
                        .filter { it.title.contains("语音笔记") }
                        .take(5)
                }
                .onFailure {
                    // 忽略错误
                }
        }
    }
    
    fun createSpeechRecognitionIntent(context: Context): Intent {
        return Intent(RecognizerIntent.ACTION_RECOGNIZE_SPEECH).apply {
            putExtra(RecognizerIntent.EXTRA_LANGUAGE_MODEL, RecognizerIntent.LANGUAGE_MODEL_FREE_FORM)
            putExtra(RecognizerIntent.EXTRA_LANGUAGE, "zh-CN")
            putExtra(RecognizerIntent.EXTRA_PARTIAL_RESULTS, true)
            putExtra(RecognizerIntent.EXTRA_MAX_RESULTS, 1)
        }
    }
}

sealed class VoiceNoteUiState {
    object Idle : VoiceNoteUiState()
    object Recording : VoiceNoteUiState()
    object Saving : VoiceNoteUiState()
    object Saved : VoiceNoteUiState()
    data class Error(val message: String) : VoiceNoteUiState()
}

