package com.exobrain.app.data.repository

import com.exobrain.app.data.model.*
import com.exobrain.app.data.network.ApiClient

class MapRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService
) {
    suspend fun geocode(lat: Double, lon: Double): Result<GeocodeResult> {
        return try {
            val response = apiService.geocode(lat, lon)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "逆地理编码失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun forwardGeocode(address: String): Result<ForwardGeocodeResult> {
        return try {
            val response = apiService.forwardGeocode(address)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "地理编码失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun searchPlace(
        keyword: String,
        lat: Double? = null,
        lon: Double? = null,
        radius: Int? = null
    ): Result<List<Place>> {
        return try {
            val response = apiService.searchPlace(keyword, lat, lon, radius)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data ?: emptyList())
            } else {
                Result.failure(Exception(response.body()?.err ?: "地点搜索失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun routePlanning(
        originLat: Double,
        originLon: Double,
        destLat: Double,
        destLon: Double,
        mode: String = "driving"
    ): Result<RouteResult> {
        return try {
            val response = apiService.routePlanning(originLat, originLon, destLat, destLon, mode)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "路线规划失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun nearbySearch(
        lat: Double,
        lon: Double,
        keyword: String? = null,
        radius: Int? = null
    ): Result<List<Place>> {
        return try {
            val response = apiService.nearbySearch(lat, lon, keyword, radius)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data ?: emptyList())
            } else {
                Result.failure(Exception(response.body()?.err ?: "周边搜索失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}

