package com.exobrain.app.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.model.PersonalizedRecommendation
import com.exobrain.app.data.model.UserHabit
import com.exobrain.app.data.repository.HabitsRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class HabitsViewModel(
    private val habitsRepository: HabitsRepository = HabitsRepository()
) : ViewModel() {
    
    private val _uiState = MutableStateFlow<HabitsUiState>(HabitsUiState.Loading)
    val uiState: StateFlow<HabitsUiState> = _uiState.asStateFlow()
    
    private val _habits = MutableStateFlow<List<UserHabit>>(emptyList())
    val habits: StateFlow<List<UserHabit>> = _habits.asStateFlow()
    
    private val _recommendations = MutableStateFlow<List<PersonalizedRecommendation>>(emptyList())
    val recommendations: StateFlow<List<PersonalizedRecommendation>> = _recommendations.asStateFlow()
    
    fun loadHabits(days: Int = 30) {
        viewModelScope.launch {
            _uiState.value = HabitsUiState.Loading
            habitsRepository.getUserHabits(days)
                .onSuccess { habitsList ->
                    _habits.value = habitsList
                    loadRecommendations(days)
                }
                .onFailure { error ->
                    _uiState.value = HabitsUiState.Error(error.message ?: "加载失败")
                }
        }
    }
    
    private suspend fun loadRecommendations(days: Int) {
        habitsRepository.getPersonalizedRecommendations(days)
            .onSuccess { recommendationsList ->
                _recommendations.value = recommendationsList
                _uiState.value = HabitsUiState.Success
            }
            .onFailure { error ->
                _uiState.value = HabitsUiState.Error(error.message ?: "加载推荐失败")
            }
    }
}

sealed class HabitsUiState {
    object Loading : HabitsUiState()
    object Success : HabitsUiState()
    data class Error(val message: String) : HabitsUiState()
}

