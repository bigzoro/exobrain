package com.exobrain.app.data.repository

import com.exobrain.app.data.model.SetTagColorRequest
import com.exobrain.app.data.network.ApiClient

data class Tag(
    val name: String,
    val count: Int = 0,
    val color: String? = null
)

data class TagStats(
    val totalTags: Int,
    val tags: List<Tag>
)

class TagsRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService
) {
    suspend fun listTags(): Result<List<Tag>> {
        return try {
            val response = apiService.listTags()
            if (response.isSuccessful && response.body()?.ok == true) {
                val tags = response.body()!!.data!!.map { tagName ->
                    Tag(name = tagName as String)
                }
                Result.success(tags)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取标签列表失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun getTagStats(): Result<TagStats> {
        return try {
            val response = apiService.getTagStats()
            if (response.isSuccessful && response.body()?.ok == true) {
                val stats = response.body()!!.data!!
                val tags = (stats["tags"] as? Map<*, *>)?.map { (name, count) ->
                    Tag(
                        name = name as String,
                        count = (count as? Number)?.toInt() ?: 0
                    )
                } ?: emptyList()
                
                Result.success(TagStats(
                    totalTags = tags.size,
                    tags = tags
                ))
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取标签统计失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun setTagColor(tag: String, color: String): Result<Unit> {
        return try {
            val response = apiService.setTagColor(tag, SetTagColorRequest(color))
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(Unit)
            } else {
                Result.failure(Exception(response.body()?.err ?: "设置标签颜色失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}

