package com.exobrain.app.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.model.Promise
import com.exobrain.app.data.repository.PersonRepository
import com.exobrain.app.data.repository.PromiseRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.launch
import java.time.LocalDate

class PromiseViewModel(
    private val promiseRepository: PromiseRepository = PromiseRepository(),
    private val personRepository: PersonRepository = PersonRepository()
) : ViewModel() {
    
    private val _uiState = MutableStateFlow<PromiseUiState>(PromiseUiState.Loading)
    val uiState: StateFlow<PromiseUiState> = _uiState.asStateFlow()
    
    private val _promises = MutableStateFlow<List<Promise>>(emptyList())
    val promises: StateFlow<List<Promise>> = _promises.asStateFlow()
    
    private val _peopleNames = MutableStateFlow<Map<Long, String>>(emptyMap())
    val peopleNames: StateFlow<Map<Long, String>> = _peopleNames.asStateFlow()
    
    // 分组数据
    private val _groupedPromises = MutableStateFlow<PromiseGroups>(PromiseGroups())
    val groupedPromises: StateFlow<PromiseGroups> = _groupedPromises.asStateFlow()
    
    init {
        loadPromises()
        
        viewModelScope.launch {
            combine(_promises, _peopleNames) { promises, names ->
                groupPromises(promises, names)
            }.collect { groups ->
                _groupedPromises.value = groups
            }
        }
    }
    
    fun loadPromises() {
        viewModelScope.launch {
            _uiState.value = PromiseUiState.Loading
            // 优先使用overview API，如果失败则使用listPromises
            promiseRepository.getPromisesOverview()
                .onSuccess { overview ->
                    val allPromises = mutableListOf<Promise>()
                    overview.today?.let { allPromises.addAll(it) }
                    overview.week?.let { allPromises.addAll(it) }
                    overview.overdue?.let { allPromises.addAll(it) }
                    overview.future?.let { allPromises.addAll(it) }
                    overview.nodue?.let { allPromises.addAll(it) }
                    _promises.value = allPromises
                    _uiState.value = PromiseUiState.Success
                    loadPeopleNames(allPromises)
                }
                .onFailure {
                    // 如果overview失败，尝试使用listPromises
                    promiseRepository.listPromises()
                        .onSuccess { promisesList ->
                            _promises.value = promisesList
                            _uiState.value = PromiseUiState.Success
                            loadPeopleNames(promisesList)
                        }
                        .onFailure { error ->
                            _uiState.value = PromiseUiState.Error(error.message ?: "加载失败")
                        }
                }
        }
    }
    
    private suspend fun loadPeopleNames(promises: List<Promise>) {
        val personIds = promises.mapNotNull { it.personId }.distinct()
        if (personIds.isEmpty()) {
            _peopleNames.value = emptyMap()
            return
        }
        
        personRepository.getPeopleBatch(personIds)
            .onSuccess { names ->
                _peopleNames.value = names
            }
            .onFailure {
                // 如果批量获取失败，尝试逐个获取
                val namesMap = mutableMapOf<Long, String>()
                personIds.forEach { id ->
                    personRepository.getPerson(id).onSuccess { person ->
                        namesMap[id] = person.name
                    }
                }
                _peopleNames.value = namesMap
            }
    }
    
    fun markDone(promise: Promise) {
        viewModelScope.launch {
            promiseRepository.markDone(promise.id)
                .onSuccess {
                    loadPromises()
                }
                .onFailure { error ->
                    _uiState.value = PromiseUiState.Error(error.message ?: "标记完成失败")
                }
        }
    }
    
    private fun groupPromises(promises: List<Promise>, peopleNames: Map<Long, String>): PromiseGroups {
        val today = LocalDate.now()
        val weekLater = today.plusDays(7)
        
        val todayList = mutableListOf<Promise>()
        val weekList = mutableListOf<Promise>()
        val overdueList = mutableListOf<Promise>()
        val futureList = mutableListOf<Promise>()
        val noDueList = mutableListOf<Promise>()
        
        promises.forEach { promise ->
            if (promise.status == "done" || promise.status == "cancelled") {
                return@forEach // 跳过已完成或已取消的
            }
            
            val dueAt = promise.dueAt?.let {
                try {
                    LocalDate.parse(it.substring(0, 10))
                } catch (e: Exception) {
                    null
                }
            }
            
            when {
                dueAt == null -> noDueList.add(promise)
                dueAt.isBefore(today) -> overdueList.add(promise)
                dueAt == today -> todayList.add(promise)
                dueAt.isBefore(weekLater) || dueAt == weekLater -> weekList.add(promise)
                else -> futureList.add(promise)
            }
        }
        
        return PromiseGroups(
            today = todayList,
            week = weekList,
            overdue = overdueList,
            future = futureList,
            noDue = noDueList
        )
    }
}

sealed class PromiseUiState {
    object Loading : PromiseUiState()
    object Success : PromiseUiState()
    data class Error(val message: String) : PromiseUiState()
}

data class PromiseGroups(
    val today: List<Promise> = emptyList(),
    val week: List<Promise> = emptyList(),
    val overdue: List<Promise> = emptyList(),
    val future: List<Promise> = emptyList(),
    val noDue: List<Promise> = emptyList()
)

