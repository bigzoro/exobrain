package com.exobrain.app.ui.viewmodel

import android.content.Context
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.local.database.ExobrainDatabase
import com.exobrain.app.data.local.database.entity.NoteEntity
import com.exobrain.app.data.local.database.entity.ReminderEntity
import com.exobrain.app.data.local.database.mapper.ReminderMapper
import com.exobrain.app.data.model.Reminder
import com.exobrain.app.data.repository.ReminderRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.catch
import kotlinx.coroutines.launch

class ReminderViewModel(
    private val reminderRepository: ReminderRepository,
    context: Context? = null
) : ViewModel() {
    
    // 如果提供了Context，使用本地数据库
    private val database = context?.let { ExobrainDatabase.getDatabase(it) }
    private val repositoryWithDb = if (database != null) {
        ReminderRepository(database = database)
    } else {
        reminderRepository
    }
    
    private val _uiState = MutableStateFlow<ReminderUiState>(ReminderUiState.Loading)
    val uiState: StateFlow<ReminderUiState> = _uiState.asStateFlow()
    
    private val _reminders = MutableStateFlow<List<Reminder>>(emptyList())
    val reminders: StateFlow<List<Reminder>> = _reminders.asStateFlow()
    
    private var currentPage = 1
    private var hasMore = true
    
    init {
        // 如果有数据库，监听本地数据变化
        database?.let { db ->
            viewModelScope.launch {
                repositoryWithDb.getLocalRemindersFlow()?.catch { e ->
                    // 错误处理
                }?.collect { localReminders ->
                    // 如果当前没有数据或正在加载，使用本地数据
                    if (_reminders.value.isEmpty() || _uiState.value is ReminderUiState.Loading) {
                        _reminders.value = localReminders
                        if (localReminders.isNotEmpty()) {
                            _uiState.value = ReminderUiState.Success(localReminders)
                        }
                    }
                }
            }
        }
    }
    
    fun loadReminders(refresh: Boolean = false) {
        viewModelScope.launch {
            if (refresh) {
                currentPage = 1
                hasMore = true
                _uiState.value = ReminderUiState.Loading
            }
            
            // 优先使用分页接口
            repositoryWithDb.listRemindersPage(currentPage, 20)
                .onSuccess { pageResponse ->
                    if (refresh) {
                        _reminders.value = pageResponse.items
                    } else {
                        _reminders.value = _reminders.value + pageResponse.items
                    }
                    hasMore = pageResponse.items.size >= pageResponse.pageSize
                    if (hasMore) {
                        currentPage++
                    }
                    _uiState.value = ReminderUiState.Success(_reminders.value)
                }
                .onFailure { error ->
                    // 如果分页失败，回退到非分页接口
                    repositoryWithDb.listReminders()
                        .onSuccess { reminderList ->
                            _reminders.value = reminderList
                            _uiState.value = ReminderUiState.Success(reminderList)
                        }
                        .onFailure { fallbackError ->
                            _uiState.value = ReminderUiState.Error(fallbackError.message ?: "加载失败")
                        }
                }
        }
    }
    
    fun createReminder(text: String, when_: String? = null, whenAt: String? = null) {
        viewModelScope.launch {
            _uiState.value = ReminderUiState.Loading
            reminderRepository.createReminder(text, when_, whenAt)
                .onSuccess { reminder ->
                    _reminders.value = listOf(reminder) + _reminders.value
                    _uiState.value = ReminderUiState.Success(_reminders.value)
                }
                .onFailure { error ->
                    _uiState.value = ReminderUiState.Error(error.message ?: "创建失败")
                }
        }
    }
    
    fun updateReminder(id: Long, text: String? = null, when_: String? = null, whenAt: String? = null, status: String? = null) {
        viewModelScope.launch {
            reminderRepository.updateReminder(id, text, when_, whenAt, status)
                .onSuccess { updatedReminder ->
                    _reminders.value = _reminders.value.map { 
                        if (it.id == id) updatedReminder else it 
                    }
                    _uiState.value = ReminderUiState.Success(_reminders.value)
                }
                .onFailure { error ->
                    _uiState.value = ReminderUiState.Error(error.message ?: "更新失败")
                }
        }
    }
    
    suspend fun parseNaturalTime(text: String): Result<com.exobrain.app.data.model.ParseTimeResponse> {
        return reminderRepository.parseNaturalTime(text)
    }
    
    fun deleteReminder(id: Long) {
        viewModelScope.launch {
            reminderRepository.deleteReminder(id)
                .onSuccess {
                    _reminders.value = _reminders.value.filter { it.id != id }
                    _uiState.value = ReminderUiState.Success(_reminders.value)
                }
                .onFailure { error ->
                    _uiState.value = ReminderUiState.Error(error.message ?: "删除失败")
                }
        }
    }
}

sealed class ReminderUiState {
    object Loading : ReminderUiState()
    data class Success(val reminders: List<Reminder>) : ReminderUiState()
    data class Error(val message: String) : ReminderUiState()
}

