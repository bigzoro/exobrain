package com.exobrain.app.util

import android.content.Context
import android.speech.tts.TextToSpeech
import android.speech.tts.UtteranceProgressListener
import java.util.Locale
import kotlin.coroutines.resume
import kotlin.coroutines.suspendCoroutine

/**
 * 文本转语音（TTS）帮助类
 * 封装Android TextToSpeech API
 */
class TextToSpeechHelper(context: Context) {
    private var tts: TextToSpeech? = null
    private var isInitialized = false
    private var onStartCallback: (() -> Unit)? = null
    private var onEndCallback: (() -> Unit)? = null
    private var onErrorCallback: ((String) -> Unit)? = null
    private var currentUtteranceId: String? = null
    
    init {
        tts = TextToSpeech(context) { status ->
            if (status == TextToSpeech.SUCCESS) {
                // 设置默认语言为中文
                val result = tts?.setLanguage(Locale.CHINESE)
                if (result == TextToSpeech.LANG_MISSING_DATA || result == TextToSpeech.LANG_NOT_SUPPORTED) {
                    // 如果中文不可用，尝试使用系统默认语言
                    tts?.setLanguage(Locale.getDefault())
                }
                isInitialized = true
            } else {
                isInitialized = false
            }
        }
        
        // 设置语音播放监听器
        tts?.setOnUtteranceProgressListener(object : UtteranceProgressListener() {
            override fun onStart(utteranceId: String?) {
                onStartCallback?.invoke()
            }
            
            override fun onDone(utteranceId: String?) {
                onEndCallback?.invoke()
                currentUtteranceId = null
            }
            
            override fun onError(utteranceId: String?) {
                onErrorCallback?.invoke("TTS播放错误")
                currentUtteranceId = null
            }
        })
    }
    
    /**
     * 检查TTS是否已初始化
     */
    fun isReady(): Boolean = isInitialized && tts != null
    
    /**
     * 获取可用的语音列表
     */
    fun getAvailableVoices(): List<android.speech.tts.Voice> {
        return if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.LOLLIPOP && tts != null) {
            tts?.voices?.toList() ?: emptyList()
        } else {
            emptyList()
        }
    }
    
    /**
     * 设置语音
     */
    fun setVoice(voice: android.speech.tts.Voice) {
        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.LOLLIPOP) {
            tts?.voice = voice
        }
    }
    
    /**
     * 播放文本
     */
    fun speak(
        text: String,
        utteranceId: String = System.currentTimeMillis().toString(),
        onStart: (() -> Unit)? = null,
        onEnd: (() -> Unit)? = null,
        onError: ((String) -> Unit)? = null
    ) {
        if (!isReady() || text.isBlank()) {
            return
        }
        
        // 停止当前播放
        stop()
        
        // 保存回调
        this.onStartCallback = onStart
        this.onEndCallback = onEnd
        this.onErrorCallback = onError
        this.currentUtteranceId = utteranceId
        
        // 播放文本
        val params = android.os.Bundle()
        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.LOLLIPOP) {
            tts?.speak(text, TextToSpeech.QUEUE_FLUSH, params, utteranceId)
        } else {
            @Suppress("DEPRECATION")
            tts?.speak(text, TextToSpeech.QUEUE_FLUSH, null)
        }
    }
    
    /**
     * 停止播放
     */
    fun stop() {
        currentUtteranceId = null
        tts?.stop()
    }
    
    /**
     * 暂停播放（API 21+）
     */
    fun pause() {
        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.LOLLIPOP) {
            tts?.stop()
        }
    }
    
    /**
     * 检查是否正在播放
     */
    fun isSpeaking(): Boolean {
        return tts?.isSpeaking == true
    }
    
    /**
     * 设置语速（0.0-2.0，默认1.0）
     */
    fun setSpeechRate(rate: Float) {
        tts?.setSpeechRate(rate.coerceIn(0.1f, 2.0f))
    }
    
    /**
     * 设置音调（0.0-2.0，默认1.0）
     */
    fun setPitch(pitch: Float) {
        tts?.setPitch(pitch.coerceIn(0.1f, 2.0f))
    }
    
    /**
     * 释放资源
     */
    fun release() {
        stop()
        tts?.shutdown()
        tts = null
        isInitialized = false
    }
}

