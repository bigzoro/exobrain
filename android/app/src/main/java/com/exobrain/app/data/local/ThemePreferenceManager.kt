package com.exobrain.app.data.local

import android.content.Context
import android.content.SharedPreferences

/**
 * 主题偏好管理器
 * 用于保存和读取用户的深色模式偏好
 */
object ThemePreferenceManager {
    private const val PREFS_NAME = "theme_prefs"
    private const val KEY_DARK_MODE = "dark_mode"
    private const val KEY_FOLLOW_SYSTEM = "follow_system"
    
    private fun getPreferences(context: Context): SharedPreferences {
        return context.getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)
    }
    
    /**
     * 是否使用深色模式
     * @return null 表示跟随系统，true 表示深色模式，false 表示浅色模式
     */
    fun isDarkMode(context: Context): Boolean? {
        val prefs = getPreferences(context)
        val followSystem = prefs.getBoolean(KEY_FOLLOW_SYSTEM, true)
        if (followSystem) {
            return null // 跟随系统
        }
        return prefs.getBoolean(KEY_DARK_MODE, false)
    }
    
    /**
     * 设置深色模式偏好
     * @param isDarkMode null 表示跟随系统，true 表示深色模式，false 表示浅色模式
     */
    fun setDarkMode(context: Context, isDarkMode: Boolean?) {
        val prefs = getPreferences(context)
        prefs.edit().apply {
            if (isDarkMode == null) {
                putBoolean(KEY_FOLLOW_SYSTEM, true)
            } else {
                putBoolean(KEY_FOLLOW_SYSTEM, false)
                putBoolean(KEY_DARK_MODE, isDarkMode)
            }
            apply()
        }
    }
    
    /**
     * 是否跟随系统主题
     */
    fun isFollowSystem(context: Context): Boolean {
        return getPreferences(context).getBoolean(KEY_FOLLOW_SYSTEM, true)
    }
}
