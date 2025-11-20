package com.exobrain.app.ui.viewmodel

import android.content.Context
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.local.database.ExobrainDatabase
import com.exobrain.app.data.model.Note
import com.exobrain.app.data.model.PageResponse
import com.exobrain.app.data.repository.NoteRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.catch
import kotlinx.coroutines.launch

class NoteViewModel(
    private val noteRepository: NoteRepository,
    context: Context? = null
) : ViewModel() {
    
    // 如果提供了Context，使用本地数据库
    private val database = context?.let { ExobrainDatabase.getDatabase(it) }
    private val repositoryWithDb = if (database != null) {
        NoteRepository(database = database)
    } else {
        noteRepository
    }
    
    private val _uiState = MutableStateFlow<NoteUiState>(NoteUiState.Loading)
    val uiState: StateFlow<NoteUiState> = _uiState.asStateFlow()
    
    private val _notes = MutableStateFlow<List<Note>>(emptyList())
    val notes: StateFlow<List<Note>> = _notes.asStateFlow()
    
    private val _syncStatus = MutableStateFlow<SyncStatus>(SyncStatus.Idle)
    val syncStatus: StateFlow<SyncStatus> = _syncStatus.asStateFlow()
    
    private var currentPage = 1
    private var hasMore = true
    
    init {
        // 如果有数据库，监听本地数据变化
        database?.let { db ->
            viewModelScope.launch {
                repositoryWithDb.getLocalNotesFlow()?.catch { e ->
                    // 错误处理
                }?.collect { localNotes ->
                    // 如果当前没有数据或正在加载，使用本地数据
                    if (_notes.value.isEmpty() || _uiState.value is NoteUiState.Loading) {
                        _notes.value = localNotes
                        if (localNotes.isNotEmpty()) {
                            _uiState.value = NoteUiState.Success(localNotes)
                        }
                    }
                }
            }
        }
    }
    
    fun loadNotes(query: String? = null, refresh: Boolean = false) {
        viewModelScope.launch {
            if (refresh) {
                currentPage = 1
                hasMore = true
                _uiState.value = NoteUiState.Loading
            }
            
            repositoryWithDb.listNotesPage(currentPage, 20, query)
                .onSuccess { pageResponse ->
                    if (refresh) {
                        _notes.value = pageResponse.items
                    } else {
                        _notes.value = _notes.value + pageResponse.items
                    }
                    hasMore = pageResponse.items.size >= pageResponse.pageSize
                    currentPage++
                    _uiState.value = NoteUiState.Success(_notes.value)
                }
                .onFailure { error ->
                    _uiState.value = NoteUiState.Error(error.message ?: "加载失败")
                }
        }
    }
    
    fun createNote(title: String, raw: String, tags: List<String>? = null) {
        viewModelScope.launch {
            _uiState.value = NoteUiState.Loading
            repositoryWithDb.createNote(title, raw, tags)
                .onSuccess { note ->
                    _notes.value = listOf(note) + _notes.value
                    _uiState.value = NoteUiState.Success(_notes.value)
                }
                .onFailure { error ->
                    _uiState.value = NoteUiState.Error(error.message ?: "创建失败")
                }
        }
    }
    
    fun updateNote(id: Long, title: String? = null, raw: String? = null, tags: List<String>? = null) {
        viewModelScope.launch {
            repositoryWithDb.updateNote(id, title, raw, tags)
                .onSuccess { updatedNote ->
                    _notes.value = _notes.value.map { if (it.id == id) updatedNote else it }
                    _uiState.value = NoteUiState.Success(_notes.value)
                }
                .onFailure { error ->
                    _uiState.value = NoteUiState.Error(error.message ?: "更新失败")
                }
        }
    }
    
    fun deleteNote(id: Long) {
        viewModelScope.launch {
            repositoryWithDb.deleteNote(id)
                .onSuccess {
                    _notes.value = _notes.value.filter { it.id != id }
                    _uiState.value = NoteUiState.Success(_notes.value)
                }
                .onFailure { error ->
                    _uiState.value = NoteUiState.Error(error.message ?: "删除失败")
                }
        }
    }
    
    fun syncPendingNotes() {
        viewModelScope.launch {
            _syncStatus.value = SyncStatus.Syncing
            repositoryWithDb.syncPendingNotes()
                .onSuccess { count ->
                    _syncStatus.value = SyncStatus.Success(count)
                    // 同步后重新加载
                    loadNotes(refresh = true)
                }
                .onFailure { error ->
                    _syncStatus.value = SyncStatus.Error(error.message ?: "同步失败")
                }
        }
    }
}

sealed class NoteUiState {
    object Loading : NoteUiState()
    data class Success(val notes: List<Note>) : NoteUiState()
    data class Error(val message: String) : NoteUiState()
}

sealed class SyncStatus {
    object Idle : SyncStatus()
    object Syncing : SyncStatus()
    data class Success(val count: Int) : SyncStatus()
    data class Error(val message: String) : SyncStatus()
}

