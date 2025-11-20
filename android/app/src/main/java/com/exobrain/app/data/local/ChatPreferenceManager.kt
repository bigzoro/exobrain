package com.exobrain.app.data.local

import android.content.Context
import android.content.SharedPreferences

/**
 * 聊天偏好管理器
 * 用于保存和读取用户的LLM配置偏好
 */
object ChatPreferenceManager {
    private const val PREFS_NAME = "chat_prefs"
    private const val KEY_USE_LLM = "use_llm"
    private const val KEY_PROVIDER = "provider"
    private const val KEY_MODEL = "model"
    private const val KEY_AUTO_PLAY_TTS = "auto_play_tts"
    private const val KEY_SELECTED_VOICE = "selected_voice"
    
    private fun getPreferences(context: Context): SharedPreferences {
        return context.getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)
    }
    
    /**
     * 是否使用LLM Agent模式
     * 默认true（使用Agent模式）
     */
    fun useLLM(context: Context): Boolean {
        return getPreferences(context).getBoolean(KEY_USE_LLM, true)
    }
    
    fun setUseLLM(context: Context, useLLM: Boolean) {
        getPreferences(context).edit().putBoolean(KEY_USE_LLM, useLLM).apply()
    }
    
    /**
     * 获取LLM提供商
     * 默认"qwen"
     */
    fun getProvider(context: Context): String {
        return getPreferences(context).getString(KEY_PROVIDER, "qwen") ?: "qwen"
    }
    
    fun setProvider(context: Context, provider: String) {
        getPreferences(context).edit().putString(KEY_PROVIDER, provider).apply()
    }
    
    /**
     * 获取模型名称
     * 默认空字符串（使用默认模型）
     */
    fun getModel(context: Context): String {
        return getPreferences(context).getString(KEY_MODEL, "") ?: ""
    }
    
    fun setModel(context: Context, model: String) {
        getPreferences(context).edit().putString(KEY_MODEL, model).apply()
    }
    
    /**
     * 是否自动播放TTS
     * 默认false
     */
    fun autoPlayTTS(context: Context): Boolean {
        return getPreferences(context).getBoolean(KEY_AUTO_PLAY_TTS, false)
    }
    
    fun setAutoPlayTTS(context: Context, autoPlay: Boolean) {
        getPreferences(context).edit().putBoolean(KEY_AUTO_PLAY_TTS, autoPlay).apply()
    }
    
    /**
     * 获取选择的语音URI
     */
    fun getSelectedVoice(context: Context): String {
        return getPreferences(context).getString(KEY_SELECTED_VOICE, "") ?: ""
    }
    
    fun setSelectedVoice(context: Context, voiceURI: String) {
        getPreferences(context).edit().putString(KEY_SELECTED_VOICE, voiceURI).apply()
    }
}

