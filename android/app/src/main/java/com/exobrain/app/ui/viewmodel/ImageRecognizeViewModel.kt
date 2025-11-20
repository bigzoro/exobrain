package com.exobrain.app.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.model.ChatshotImportResponse
import com.exobrain.app.data.model.ImageRecognizeResponse
import com.exobrain.app.data.repository.ImageRecognizeRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import java.io.File

class ImageRecognizeViewModel(
    private val imageRecognizeRepository: ImageRecognizeRepository
) : ViewModel() {
    
    private val _uiState = MutableStateFlow<ImageRecognizeUiState>(ImageRecognizeUiState.Idle)
    val uiState: StateFlow<ImageRecognizeUiState> = _uiState.asStateFlow()
    
    private val _result = MutableStateFlow<ImageRecognizeResponse?>(null)
    val result: StateFlow<ImageRecognizeResponse?> = _result.asStateFlow()
    
    private val _chatshotResult = MutableStateFlow<ChatshotImportResponse?>(null)
    val chatshotResult: StateFlow<ChatshotImportResponse?> = _chatshotResult.asStateFlow()
    
    private val _selectedImagePath = MutableStateFlow<String?>(null)
    val selectedImagePath: StateFlow<String?> = _selectedImagePath.asStateFlow()
    
    fun recognizeImage(imageFile: File) {
        viewModelScope.launch {
            _uiState.value = ImageRecognizeUiState.Loading
            _selectedImagePath.value = imageFile.absolutePath
            
            imageRecognizeRepository.recognizeImage(imageFile)
                .onSuccess { response ->
                    _result.value = response
                    _uiState.value = ImageRecognizeUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = ImageRecognizeUiState.Error(error.message ?: "识别失败")
                }
        }
    }
    
    fun importChatshots(
        person: String,
        imageFiles: List<File>,
        platform: String? = null,
        author: String? = null
    ) {
        viewModelScope.launch {
            _uiState.value = ImageRecognizeUiState.Loading
            
            imageRecognizeRepository.importChatshots(person, imageFiles, platform, author)
                .onSuccess { response ->
                    _chatshotResult.value = response
                    _uiState.value = ImageRecognizeUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = ImageRecognizeUiState.Error(error.message ?: "导入失败")
                }
        }
    }
    
    fun clearResult() {
        _uiState.value = ImageRecognizeUiState.Idle
        _result.value = null
        _chatshotResult.value = null
        _selectedImagePath.value = null
    }
}

sealed class ImageRecognizeUiState {
    object Idle : ImageRecognizeUiState()
    object Loading : ImageRecognizeUiState()
    object Success : ImageRecognizeUiState()
    data class Error(val message: String) : ImageRecognizeUiState()
}

