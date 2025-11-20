package com.exobrain.app.data.repository

import com.exobrain.app.data.model.*
import com.exobrain.app.data.network.ApiClient

class WorkflowRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService
) {
    suspend fun listWorkflows(): Result<List<Workflow>> {
        return try {
            val response = apiService.listWorkflows()
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取工作流列表失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun getWorkflow(id: Long): Result<Workflow> {
        return try {
            val response = apiService.getWorkflow(id)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取工作流失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun createWorkflow(name: String, description: String? = null, definition: Map<String, Any>, enabled: Boolean = true): Result<Workflow> {
        return try {
            val response = apiService.createWorkflow(CreateWorkflowRequest(name, description, definition, enabled))
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "创建工作流失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun updateWorkflow(id: Long, name: String? = null, description: String? = null, definition: Map<String, Any>? = null, enabled: Boolean? = null): Result<Workflow> {
        return try {
            val response = apiService.updateWorkflow(id, UpdateWorkflowRequest(name, description, definition, enabled))
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "更新工作流失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun deleteWorkflow(id: Long): Result<Unit> {
        return try {
            val response = apiService.deleteWorkflow(id)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(Unit)
            } else {
                Result.failure(Exception(response.body()?.err ?: "删除工作流失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun executeWorkflow(id: Long, params: Map<String, Any>? = null): Result<WorkflowExecution> {
        return try {
            val response = apiService.executeWorkflow(id, ExecuteWorkflowRequest(params))
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "执行工作流失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun listWorkflowExecutions(workflowId: Long, limit: Int = 20): Result<List<WorkflowExecution>> {
        return try {
            val response = apiService.listWorkflowExecutions(workflowId, limit)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取执行记录失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun listTools(): Result<List<WorkflowTool>> {
        return try {
            val response = apiService.listTools()
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取工具列表失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun executeTool(name: String, params: Map<String, Any>): Result<Map<String, Any>> {
        return try {
            val response = apiService.executeTool(name, params)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!! ?: emptyMap())
            } else {
                Result.failure(Exception(response.body()?.err ?: "执行工具失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}

