package com.exobrain.app.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.model.TimelineItem
import com.exobrain.app.data.repository.TimelineRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import java.time.LocalDate
import java.time.format.DateTimeFormatter

class TimelineViewModel(
    private val timelineRepository: TimelineRepository = TimelineRepository()
) : ViewModel() {
    
    private val _uiState = MutableStateFlow<TimelineUiState>(TimelineUiState.Loading)
    val uiState: StateFlow<TimelineUiState> = _uiState.asStateFlow()
    
    private val _timelineItems = MutableStateFlow<List<TimelineItem>>(emptyList())
    val timelineItems: StateFlow<List<TimelineItem>> = _timelineItems.asStateFlow()
    
    // 分组数据（按日期）
    private val _groupedItems = MutableStateFlow<List<TimelineGroup>>(emptyList())
    val groupedItems: StateFlow<List<TimelineGroup>> = _groupedItems.asStateFlow()
    
    init {
        viewModelScope.launch {
            _timelineItems.collect { items ->
                _groupedItems.value = groupByDate(items)
            }
        }
    }
    
    fun loadTimeline(
        start: String? = null,
        end: String? = null,
        query: String? = null,
        types: String? = null
    ) {
        viewModelScope.launch {
            _uiState.value = TimelineUiState.Loading
            timelineRepository.getTimeline(start, end, query, types)
                .onSuccess { items ->
                    _timelineItems.value = items
                    _uiState.value = TimelineUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = TimelineUiState.Error(error.message ?: "加载失败")
                }
        }
    }
    
    private fun groupByDate(items: List<TimelineItem>): List<TimelineGroup> {
        val byDate = mutableMapOf<String, MutableList<TimelineItem>>()
        
        items.forEach { item ->
            val date = try {
                val timeStr = item.`when`
                if (timeStr.isBlank()) {
                    "未知日期"
                } else {
                    val dateStr = if (timeStr.contains("T")) {
                        timeStr.substring(0, 10) // yyyy-MM-dd
                    } else {
                        timeStr.substring(0, 10)
                    }
                    dateStr
                }
            } catch (e: Exception) {
                "未知日期"
            }
            
            if (!byDate.containsKey(date)) {
                byDate[date] = mutableListOf()
            }
            byDate[date]!!.add(item)
        }
        
        // 按日期排序（近→远）
        return byDate.entries
            .sortedByDescending { it.key }
            .map { (date, items) ->
            TimelineGroup(
                date = date,
                items = items.sortedByDescending { it.`when` }
            )
            }
    }
}

sealed class TimelineUiState {
    object Loading : TimelineUiState()
    object Success : TimelineUiState()
    data class Error(val message: String) : TimelineUiState()
}

data class TimelineGroup(
    val date: String,
    val items: List<TimelineItem>
)

