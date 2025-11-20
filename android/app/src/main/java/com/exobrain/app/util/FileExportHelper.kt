package com.exobrain.app.util

import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Build
import androidx.core.content.FileProvider
import com.exobrain.app.data.model.ExportAllResponse
import com.exobrain.app.data.model.ExportNotesResponse
import com.exobrain.app.data.model.ExportRemindersResponse
import com.google.gson.Gson
import com.google.gson.GsonBuilder
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import java.io.File
import java.io.FileWriter
import java.text.SimpleDateFormat
import java.util.*

/**
 * 文件导出辅助类
 * 用于将数据导出为JSON文件并分享
 */
object FileExportHelper {
    
    private val gson: Gson = GsonBuilder()
        .setPrettyPrinting()
        .setDateFormat("yyyy-MM-dd'T'HH:mm:ss.SSS'Z'")
        .create()
    
    /**
     * 导出笔记为JSON文件并分享
     */
    suspend fun exportNotesToFile(
        context: Context,
        data: ExportNotesResponse
    ): Result<Uri> = withContext(Dispatchers.IO) {
        try {
            val fileName = "exobrain_notes_${getTimestamp()}.json"
            val file = createTempFile(context, fileName, data)
            val uri = getFileUri(context, file)
            Result.success(uri)
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    /**
     * 导出提醒为JSON文件并分享
     */
    suspend fun exportRemindersToFile(
        context: Context,
        data: ExportRemindersResponse
    ): Result<Uri> = withContext(Dispatchers.IO) {
        try {
            val fileName = "exobrain_reminders_${getTimestamp()}.json"
            val file = createTempFile(context, fileName, data)
            val uri = getFileUri(context, file)
            Result.success(uri)
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    /**
     * 导出全部数据为JSON文件并分享
     */
    suspend fun exportAllToFile(
        context: Context,
        data: ExportAllResponse
    ): Result<Uri> = withContext(Dispatchers.IO) {
        try {
            val fileName = "exobrain_all_${getTimestamp()}.json"
            val file = createTempFile(context, fileName, data)
            val uri = getFileUri(context, file)
            Result.success(uri)
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    
    /**
     * 创建临时文件
     */
    private fun <T> createTempFile(
        context: Context,
        fileName: String,
        data: T
    ): File {
        val cacheDir = context.cacheDir
        val file = File(cacheDir, fileName)
        
        FileWriter(file).use { writer ->
            gson.toJson(data, writer)
        }
        
        return file
    }
    
    /**
     * 获取文件URI（支持FileProvider）
     */
    private fun getFileUri(context: Context, file: File): Uri {
        return if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.N) {
            FileProvider.getUriForFile(
                context,
                "${context.packageName}.fileprovider",
                file
            )
        } else {
            Uri.fromFile(file)
        }
    }
    
    /**
     * 创建分享Intent
     */
    fun createShareIntent(context: Context, uri: Uri, title: String): Intent {
        val intent = Intent(Intent.ACTION_SEND).apply {
            type = "application/json"
            putExtra(Intent.EXTRA_STREAM, uri)
            putExtra(Intent.EXTRA_SUBJECT, title)
            addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
        }
        return Intent.createChooser(intent, "分享数据")
    }
    
    /**
     * 获取时间戳
     */
    private fun getTimestamp(): String {
        val sdf = SimpleDateFormat("yyyyMMdd_HHmmss", Locale.getDefault())
        return sdf.format(Date())
    }
}

