package com.exobrain.app.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.model.Workflow
import com.exobrain.app.data.model.WorkflowExecution
import com.exobrain.app.data.model.WorkflowTool
import com.exobrain.app.data.repository.WorkflowRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class WorkflowViewModel(
    private val workflowRepository: WorkflowRepository = WorkflowRepository()
) : ViewModel() {
    
    private val _uiState = MutableStateFlow<WorkflowUiState>(WorkflowUiState.Idle)
    val uiState: StateFlow<WorkflowUiState> = _uiState.asStateFlow()
    
    private val _workflows = MutableStateFlow<List<Workflow>>(emptyList())
    val workflows: StateFlow<List<Workflow>> = _workflows.asStateFlow()
    
    private val _selectedWorkflow = MutableStateFlow<Workflow?>(null)
    val selectedWorkflow: StateFlow<Workflow?> = _selectedWorkflow.asStateFlow()
    
    private val _executions = MutableStateFlow<List<WorkflowExecution>>(emptyList())
    val executions: StateFlow<List<WorkflowExecution>> = _executions.asStateFlow()
    
    private val _tools = MutableStateFlow<List<WorkflowTool>>(emptyList())
    val tools: StateFlow<List<WorkflowTool>> = _tools.asStateFlow()
    
    fun loadWorkflows() {
        viewModelScope.launch {
            _uiState.value = WorkflowUiState.Loading
            workflowRepository.listWorkflows()
                .onSuccess { workflowsList ->
                    _workflows.value = workflowsList
                    _uiState.value = WorkflowUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = WorkflowUiState.Error(error.message ?: "加载失败")
                }
        }
    }
    
    fun loadTools() {
        viewModelScope.launch {
            workflowRepository.listTools()
                .onSuccess { toolsList ->
                    _tools.value = toolsList
                }
                .onFailure { }
        }
    }
    
    fun selectWorkflow(workflow: Workflow?) {
        _selectedWorkflow.value = workflow
        workflow?.let { loadExecutions(it.id) }
    }
    
    fun loadExecutions(workflowId: Long) {
        viewModelScope.launch {
            workflowRepository.listWorkflowExecutions(workflowId)
                .onSuccess { executionsList ->
                    _executions.value = executionsList
                }
                .onFailure { }
        }
    }
    
    fun createWorkflow(name: String, description: String? = null, definition: Map<String, Any>, enabled: Boolean = true) {
        viewModelScope.launch {
            _uiState.value = WorkflowUiState.Loading
            workflowRepository.createWorkflow(name, description, definition, enabled)
                .onSuccess {
                    loadWorkflows()
                    _uiState.value = WorkflowUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = WorkflowUiState.Error(error.message ?: "创建失败")
                }
        }
    }
    
    fun updateWorkflow(id: Long, name: String? = null, description: String? = null, definition: Map<String, Any>? = null, enabled: Boolean? = null) {
        viewModelScope.launch {
            _uiState.value = WorkflowUiState.Loading
            workflowRepository.updateWorkflow(id, name, description, definition, enabled)
                .onSuccess {
                    loadWorkflows()
                    _uiState.value = WorkflowUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = WorkflowUiState.Error(error.message ?: "更新失败")
                }
        }
    }
    
    fun deleteWorkflow(id: Long) {
        viewModelScope.launch {
            _uiState.value = WorkflowUiState.Loading
            workflowRepository.deleteWorkflow(id)
                .onSuccess {
                    loadWorkflows()
                    if (_selectedWorkflow.value?.id == id) {
                        _selectedWorkflow.value = null
                    }
                    _uiState.value = WorkflowUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = WorkflowUiState.Error(error.message ?: "删除失败")
                }
        }
    }
    
    fun executeWorkflow(id: Long, params: Map<String, Any>? = null) {
        viewModelScope.launch {
            _uiState.value = WorkflowUiState.Loading
            workflowRepository.executeWorkflow(id, params)
                .onSuccess { execution ->
                    selectWorkflow(_workflows.value.find { it.id == id })
                    _uiState.value = WorkflowUiState.Success
                }
                .onFailure { error ->
                    _uiState.value = WorkflowUiState.Error(error.message ?: "执行失败")
                }
        }
    }
}

sealed class WorkflowUiState {
    object Idle : WorkflowUiState()
    object Loading : WorkflowUiState()
    object Success : WorkflowUiState()
    data class Error(val message: String) : WorkflowUiState()
}

