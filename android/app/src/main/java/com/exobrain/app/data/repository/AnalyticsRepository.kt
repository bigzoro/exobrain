package com.exobrain.app.data.repository

import com.exobrain.app.data.model.Anomaly
import com.exobrain.app.data.model.TimeUsageAnalysis
import com.exobrain.app.data.model.TrendAnalysis
import com.exobrain.app.data.network.ApiClient

class AnalyticsRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService
) {
    suspend fun getTimeUsageAnalysis(period: String? = null, days: Int? = null): Result<TimeUsageAnalysis> {
        return try {
            val response = apiService.getTimeUsageAnalysis(period, days)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取时间使用分析失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun getTrendAnalysis(type: String? = null, period: String? = null, days: Int? = null): Result<TrendAnalysis> {
        return try {
            val response = apiService.getTrendAnalysis(type, period, days)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取趋势分析失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun getAnomalies(): Result<List<Anomaly>> {
        return try {
            val response = apiService.getAnomalies()
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "获取异常检测失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}

