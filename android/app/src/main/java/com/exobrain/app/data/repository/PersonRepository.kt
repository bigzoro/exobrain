package com.exobrain.app.data.repository

import com.exobrain.app.data.model.Person
import com.exobrain.app.data.network.ApiClient

class PersonRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService
) {
    suspend fun searchPeople(query: String? = null, limit: Int? = null): Result<List<Person>> {
        return try {
            val response = apiService.searchPeople(query, limit)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "搜索联系人失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun getPerson(id: Long): Result<com.exobrain.app.data.model.PersonDetailResponse> {
        return try {
            val response = apiService.getPerson(id)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取联系人信息失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun getPeopleBatch(ids: List<Long>): Result<Map<Long, String>> {
        return try {
            if (ids.isEmpty()) {
                return Result.success(emptyMap())
            }
            val idsString = ids.joinToString(",")
            val response = apiService.getPeopleBatch(idsString)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "批量获取联系人失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun addContact(personId: Long, kind: String, value: String, note: String? = null): Result<com.exobrain.app.data.model.Contact> {
        return try {
            val request = com.exobrain.app.data.model.AddContactRequest(kind, value, note)
            val response = apiService.addContact(personId, request)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "添加联系方式失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}

