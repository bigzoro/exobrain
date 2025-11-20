package com.exobrain.app.data.local

import android.content.Context
import android.content.SharedPreferences

/**
 * Token管理器
 * 使用SharedPreferences存储认证Token
 */
class AuthTokenManager private constructor(context: Context) {
    private val prefs: SharedPreferences = context.getSharedPreferences(
        "auth_prefs",
        Context.MODE_PRIVATE
    )
    
    companion object {
        @Volatile
        private var INSTANCE: AuthTokenManager? = null
        
        private const val KEY_TOKEN = "auth_token"
        private const val KEY_USER = "auth_user"
        
        fun getInstance(context: Context? = null): AuthTokenManager {
            return INSTANCE ?: synchronized(this) {
                val instance = INSTANCE ?: if (context != null) {
                    AuthTokenManager(context.applicationContext)
                } else {
                    throw IllegalStateException("Context must be provided for first initialization")
                }
                INSTANCE = instance
                instance
            }
        }
    }
    
    fun saveToken(token: String) {
        prefs.edit().putString(KEY_TOKEN, token).apply()
    }
    
    fun getToken(): String? {
        return prefs.getString(KEY_TOKEN, null)
    }
    
    fun clearToken() {
        prefs.edit().remove(KEY_TOKEN).remove(KEY_USER).apply()
    }
    
    fun saveUser(userJson: String) {
        prefs.edit().putString(KEY_USER, userJson).apply()
    }
    
    fun getUserJson(): String? {
        return prefs.getString(KEY_USER, null)
    }
    
    fun isLoggedIn(): Boolean {
        return getToken() != null
    }
}

