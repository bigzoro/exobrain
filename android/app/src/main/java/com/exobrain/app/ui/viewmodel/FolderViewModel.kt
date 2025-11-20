package com.exobrain.app.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.model.Folder
import com.exobrain.app.data.model.FolderTreeResponse
import com.exobrain.app.data.repository.FolderRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class FolderViewModel(
    private val folderRepository: FolderRepository = FolderRepository()
) : ViewModel() {
    
    private val _uiState = MutableStateFlow<FolderUiState>(FolderUiState.Idle)
    val uiState: StateFlow<FolderUiState> = _uiState.asStateFlow()
    
    private val _folders = MutableStateFlow<List<Folder>>(emptyList())
    val folders: StateFlow<List<Folder>> = _folders.asStateFlow()
    
    private val _selectedFolder = MutableStateFlow<Folder?>(null)
    val selectedFolder: StateFlow<Folder?> = _selectedFolder.asStateFlow()
    
    fun loadFolders() {
        viewModelScope.launch {
            _uiState.value = FolderUiState.Loading
            folderRepository.listFolders()
                .onSuccess { response ->
                    _folders.value = response.folders
                    _uiState.value = FolderUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = FolderUiState.Error(error.message ?: "加载失败")
                }
        }
    }
    
    fun selectFolder(folder: Folder?) {
        _selectedFolder.value = folder
    }
    
    fun createFolder(name: String, parentId: Long? = null, color: String? = null, icon: String? = null) {
        viewModelScope.launch {
            _uiState.value = FolderUiState.Loading
            folderRepository.createFolder(name, parentId, color, icon)
                .onSuccess {
                    loadFolders()
                    _uiState.value = FolderUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = FolderUiState.Error(error.message ?: "创建失败")
                }
        }
    }
    
    fun updateFolder(id: Long, name: String? = null, parentId: Long? = null, color: String? = null, icon: String? = null) {
        viewModelScope.launch {
            _uiState.value = FolderUiState.Loading
            folderRepository.updateFolder(id, name, parentId, color, icon)
                .onSuccess {
                    loadFolders()
                    _uiState.value = FolderUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = FolderUiState.Error(error.message ?: "更新失败")
                }
        }
    }
    
    fun deleteFolder(id: Long) {
        viewModelScope.launch {
            _uiState.value = FolderUiState.Loading
            folderRepository.deleteFolder(id)
                .onSuccess {
                    loadFolders()
                    if (_selectedFolder.value?.id == id) {
                        _selectedFolder.value = null
                    }
                    _uiState.value = FolderUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = FolderUiState.Error(error.message ?: "删除失败")
                }
        }
    }
    
    fun getRootFolders(): List<Folder> {
        return _folders.value.filter { it.parentId == null || it.parentId == 0L }
    }
    
    fun getChildFolders(parentId: Long): List<Folder> {
        return _folders.value.filter { it.parentId == parentId }
    }
}

sealed class FolderUiState {
    object Idle : FolderUiState()
    object Loading : FolderUiState()
    object Success : FolderUiState()
    data class Error(val message: String) : FolderUiState()
}

