package com.exobrain.app.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.model.Person
import com.exobrain.app.data.repository.PersonRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class PeopleViewModel(
    private val personRepository: PersonRepository
) : ViewModel() {
    
    private val _uiState = MutableStateFlow<PeopleUiState>(PeopleUiState.Loading)
    val uiState: StateFlow<PeopleUiState> = _uiState.asStateFlow()
    
    private val _people = MutableStateFlow<List<Person>>(emptyList())
    val people: StateFlow<List<Person>> = _people.asStateFlow()
    
    fun loadPeople() {
        viewModelScope.launch {
            _uiState.value = PeopleUiState.Loading
            personRepository.searchPeople()
                .onSuccess { personList ->
                    _people.value = personList
                    _uiState.value = PeopleUiState.Success(personList)
                }
                .onFailure { error ->
                    _uiState.value = PeopleUiState.Error(error.message ?: "加载联系人失败")
                }
        }
    }
    
    fun searchPeople(query: String) {
        viewModelScope.launch {
            _uiState.value = PeopleUiState.Loading
            personRepository.searchPeople(query)
                .onSuccess { personList ->
                    _people.value = personList
                    _uiState.value = PeopleUiState.Success(personList)
                }
                .onFailure { error ->
                    _uiState.value = PeopleUiState.Error(error.message ?: "搜索失败")
                }
        }
    }
}

sealed class PeopleUiState {
    object Loading : PeopleUiState()
    data class Success(val people: List<Person>) : PeopleUiState()
    data class Error(val message: String) : PeopleUiState()
}

