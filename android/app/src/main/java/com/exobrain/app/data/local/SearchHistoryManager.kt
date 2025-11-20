package com.exobrain.app.data.local

import android.content.Context
import android.content.SharedPreferences
import com.google.gson.Gson
import com.google.gson.reflect.TypeToken

/**
 * 搜索历史管理器
 * 使用SharedPreferences存储搜索历史
 */
class SearchHistoryManager private constructor(context: Context) {
    private val prefs: SharedPreferences = context.getSharedPreferences(
        "search_history_prefs",
        Context.MODE_PRIVATE
    )
    private val gson = Gson()
    
    companion object {
        @Volatile
        private var INSTANCE: SearchHistoryManager? = null
        
        private const val KEY_HISTORY = "search_history"
        private const val MAX_HISTORY_SIZE = 20
        
        fun getInstance(context: Context? = null): SearchHistoryManager {
            return INSTANCE ?: synchronized(this) {
                val instance = INSTANCE ?: if (context != null) {
                    SearchHistoryManager(context.applicationContext)
                } else {
                    throw IllegalStateException("Context must be provided for first initialization")
                }
                INSTANCE = instance
                instance
            }
        }
    }
    
    /**
     * 添加搜索历史
     */
    fun addSearchHistory(query: String) {
        if (query.isBlank()) return
        
        val history = getSearchHistory().toMutableList()
        // 移除重复项
        history.remove(query)
        // 添加到最前面
        history.add(0, query)
        // 限制历史记录数量
        if (history.size > MAX_HISTORY_SIZE) {
            history.removeAt(history.size - 1)
        }
        
        val historyJson = gson.toJson(history)
        prefs.edit().putString(KEY_HISTORY, historyJson).apply()
    }
    
    /**
     * 获取搜索历史
     */
    fun getSearchHistory(): List<String> {
        val historyJson = prefs.getString(KEY_HISTORY, null) ?: return emptyList()
        return try {
            val type = object : TypeToken<List<String>>() {}.type
            gson.fromJson(historyJson, type) ?: emptyList()
        } catch (e: Exception) {
            emptyList()
        }
    }
    
    /**
     * 清除搜索历史
     */
    fun clearSearchHistory() {
        prefs.edit().remove(KEY_HISTORY).apply()
    }
    
    /**
     * 删除单条历史记录
     */
    fun removeSearchHistory(query: String) {
        val history = getSearchHistory().toMutableList()
        history.remove(query)
        val historyJson = gson.toJson(history)
        prefs.edit().putString(KEY_HISTORY, historyJson).apply()
    }
}

