package com.exobrain.app.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.model.GraphNode
import com.exobrain.app.data.model.GraphEdge
import com.exobrain.app.data.model.GraphResponse
import com.exobrain.app.data.model.Person
import com.exobrain.app.data.repository.GraphRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class GraphViewModel(
    private val graphRepository: GraphRepository = GraphRepository()
) : ViewModel() {
    
    private val _uiState = MutableStateFlow<GraphUiState>(GraphUiState.Idle)
    val uiState: StateFlow<GraphUiState> = _uiState.asStateFlow()
    
    private val _nodes = MutableStateFlow<List<GraphNode>>(emptyList())
    val nodes: StateFlow<List<GraphNode>> = _nodes.asStateFlow()
    
    private val _edges = MutableStateFlow<List<GraphEdge>>(emptyList())
    val edges: StateFlow<List<GraphEdge>> = _edges.asStateFlow()
    
    private val _selectedNode = MutableStateFlow<GraphNode?>(null)
    val selectedNode: StateFlow<GraphNode?> = _selectedNode.asStateFlow()
    
    fun findPersonByName(name: String) {
        viewModelScope.launch {
            _uiState.value = GraphUiState.Loading
            graphRepository.findPersonByName(name)
                .onSuccess { person ->
                    _uiState.value = GraphUiState.PersonFound(person)
                }
                .onFailure { error ->
                    _uiState.value = GraphUiState.Error(error.message ?: "查找人物失败")
                }
        }
    }
    
    fun loadGraph(type: String, id: Long, depth: Int = 2, limit: Int = 800) {
        viewModelScope.launch {
            _uiState.value = GraphUiState.Loading
            graphRepository.getGraphEgo(type, id, depth, limit)
                .onSuccess { response ->
                    _nodes.value = response.nodes ?: emptyList()
                    _edges.value = response.edges ?: emptyList()
                    _uiState.value = GraphUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = GraphUiState.Error(error.message ?: "加载图谱失败")
                }
        }
    }
    
    fun selectNode(node: GraphNode?) {
        _selectedNode.value = node
    }
    
    fun resetView() {
        _selectedNode.value = null
    }
}

sealed class GraphUiState {
    object Idle : GraphUiState()
    object Loading : GraphUiState()
    object Success : GraphUiState()
    data class PersonFound(val person: Person) : GraphUiState()
    data class Error(val message: String) : GraphUiState()
}

