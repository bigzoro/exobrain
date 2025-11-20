package com.exobrain.app.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.model.User
import com.exobrain.app.data.repository.UserRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class UserViewModel(
    private val userRepository: UserRepository = UserRepository()
) : ViewModel() {
    
    private val _uiState = MutableStateFlow<UserUiState>(UserUiState.Loading)
    val uiState: StateFlow<UserUiState> = _uiState.asStateFlow()
    
    private val _user = MutableStateFlow<User?>(null)
    val user: StateFlow<User?> = _user.asStateFlow()
    
    fun loadUserProfile() {
        viewModelScope.launch {
            _uiState.value = UserUiState.Loading
            userRepository.getUserProfile()
                .onSuccess { user ->
                    _user.value = user
                    _uiState.value = UserUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = UserUiState.Error(error.message ?: "加载失败")
                }
        }
    }
    
    fun updateUserProfile(username: String?, email: String?) {
        viewModelScope.launch {
            _uiState.value = UserUiState.Loading
            userRepository.updateUserProfile(username, email)
                .onSuccess { user ->
                    _user.value = user
                    _uiState.value = UserUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = UserUiState.Error(error.message ?: "更新失败")
                }
        }
    }
}

sealed class UserUiState {
    object Loading : UserUiState()
    object Success : UserUiState()
    data class Error(val message: String) : UserUiState()
}

