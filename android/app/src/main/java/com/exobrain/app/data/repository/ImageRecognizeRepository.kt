package com.exobrain.app.data.repository

import com.exobrain.app.data.model.ChatshotImportResponse
import com.exobrain.app.data.model.ImageRecognizeResponse
import com.exobrain.app.data.network.ApiClient
import okhttp3.MediaType.Companion.toMediaTypeOrNull
import okhttp3.MultipartBody
import okhttp3.RequestBody.Companion.asRequestBody
import okhttp3.RequestBody.Companion.toRequestBody
import java.io.File

class ImageRecognizeRepository(
    private val apiService: com.exobrain.app.data.network.ApiService = ApiClient.apiService
) {
    suspend fun recognizeImage(imageFile: File): Result<ImageRecognizeResponse> {
        return try {
            val requestFile = imageFile.asRequestBody("image/*".toMediaTypeOrNull())
            val body = MultipartBody.Part.createFormData("file", imageFile.name, requestFile)
            
            val response = apiService.imageRecognize(body)
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "图片识别失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    suspend fun importChatshots(
        person: String,
        imageFiles: List<File>,
        platform: String? = null,
        author: String? = null
    ): Result<ChatshotImportResponse> {
        return try {
            // 添加图片文件
            val fileParts = imageFiles.map { file ->
                val requestFile = file.asRequestBody("image/*".toMediaTypeOrNull())
                MultipartBody.Part.createFormData("files", file.name, requestFile)
            }
            
            val response = apiService.importChatshots(
                person = person,
                platform = platform,
                author = author,
                files = fileParts
            )
            if (response.isSuccessful && response.body()?.ok == true) {
                Result.success(response.body()!!.data!!)
            } else {
                Result.failure(Exception(response.body()?.err ?: "聊天截图导入失败"))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}

