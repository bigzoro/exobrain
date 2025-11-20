package com.exobrain.app.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.model.*
import com.exobrain.app.data.repository.PersonRepository
import com.exobrain.app.data.repository.PromiseRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class PersonDetailViewModel(
    private val personRepository: PersonRepository = PersonRepository(),
    private val promiseRepository: PromiseRepository = PromiseRepository()
) : ViewModel() {
    
    private val _uiState = MutableStateFlow<PersonDetailUiState>(PersonDetailUiState.Loading)
    val uiState: StateFlow<PersonDetailUiState> = _uiState.asStateFlow()
    
    private val _personDetail = MutableStateFlow<PersonDetailResponse?>(null)
    val personDetail: StateFlow<PersonDetailResponse?> = _personDetail.asStateFlow()
    
    fun loadPerson(personId: Long) {
        viewModelScope.launch {
            _uiState.value = PersonDetailUiState.Loading
            personRepository.getPerson(personId)
                .onSuccess { personDetail ->
                    _personDetail.value = personDetail
                    _uiState.value = PersonDetailUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = PersonDetailUiState.Error(error.message ?: "加载失败")
                }
        }
    }
    
    fun addContact(personId: Long, kind: String, value: String, note: String? = null) {
        viewModelScope.launch {
            personRepository.addContact(personId, kind, value, note)
                .onSuccess {
                    loadPerson(personId) // 重新加载
                }
                .onFailure { error ->
                    _uiState.value = PersonDetailUiState.Error(error.message ?: "添加联系方式失败")
                }
        }
    }
    
    fun addPromise(personId: Long, text: String, dueAt: String? = null) {
        viewModelScope.launch {
            promiseRepository.createPromise(text, personId, dueAt)
                .onSuccess {
                    loadPerson(personId) // 重新加载
                }
                .onFailure { error ->
                    _uiState.value = PersonDetailUiState.Error(error.message ?: "添加承诺失败")
                }
        }
    }
    
    fun markPromiseDone(promiseId: Long, personId: Long) {
        viewModelScope.launch {
            promiseRepository.updatePromise(promiseId, status = "done")
                .onSuccess {
                    loadPerson(personId) // 重新加载
                }
                .onFailure { error ->
                    _uiState.value = PersonDetailUiState.Error(error.message ?: "标记完成失败")
                }
        }
    }
}

sealed class PersonDetailUiState {
    object Loading : PersonDetailUiState()
    object Success : PersonDetailUiState()
    data class Error(val message: String) : PersonDetailUiState()
}

