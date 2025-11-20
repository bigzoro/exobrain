package com.exobrain.app.data.repository

import com.exobrain.app.data.model.*
import com.exobrain.app.data.network.ApiClient

class ReviewRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService
) {
    suspend fun listCards(params: Map<String, String> = emptyMap()): Result<List<ReviewCard>> {
        return try {
            val response = apiService.listReviewCards(params)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取复习卡片失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun getCard(id: Long): Result<ReviewCard> {
        return try {
            val response = apiService.getReviewCard(id)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取复习卡片失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun createCard(title: String, front: String, back: String, sourceType: String = "custom"): Result<ReviewCard> {
        return try {
            val request = CreateReviewCardRequest(
                title = title,
                front = front,
                back = back,
                sourceType = sourceType
            )
            val response = apiService.createReviewCard(request)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "创建复习卡片失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun updateCard(id: Long, title: String? = null, front: String? = null, back: String? = null): Result<ReviewCard> {
        return try {
            val request = UpdateReviewCardRequest(
                title = title,
                front = front,
                back = back
            )
            val response = apiService.updateReviewCard(id, request)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "更新复习卡片失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun deleteCard(id: Long): Result<Unit> {
        return try {
            val response = apiService.deleteReviewCard(id)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(Unit)
            } else {
                Result.failure(Exception(response.body()?.err ?: "删除复习卡片失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun getDueCards(limit: Int = 20): Result<List<ReviewCard>> {
        return try {
            val response = apiService.getReviewDue(limit)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取待复习卡片失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun submitReview(cardId: Long, quality: Int, sessionId: Long? = null): Result<Unit> {
        return try {
            val request = ReviewSubmitRequest(
                cardId = cardId,
                quality = quality,
                sessionId = sessionId
            )
            val response = apiService.submitReview(request)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(Unit)
            } else {
                Result.failure(Exception(response.body()?.err ?: "提交复习失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun startSession(): Result<ReviewSession> {
        return try {
            val response = apiService.startReviewSession()
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "开始复习会话失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun endSession(sessionId: Long, totalCards: Int, reviewedCards: Int, newCards: Int? = null, reviewCards: Int? = null): Result<Unit> {
        return try {
            val request = ReviewSessionEndRequest(
                totalCards = totalCards,
                reviewedCards = reviewedCards,
                newCards = newCards,
                reviewCards = reviewCards
            )
            val response = apiService.endReviewSession(sessionId, request)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(Unit)
            } else {
                Result.failure(Exception(response.body()?.err ?: "结束复习会话失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun getStats(): Result<ReviewStats> {
        return try {
            val response = apiService.getReviewStats()
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取复习统计失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun generateFromNote(noteId: Long): Result<ReviewCard> {
        return try {
            val response = apiService.generateCardFromNote(noteId)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "从笔记生成卡片失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}

