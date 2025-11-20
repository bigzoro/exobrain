package com.exobrain.app.util

import android.Manifest
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.speech.RecognitionListener
import android.speech.RecognizerIntent
import android.speech.SpeechRecognizer
import androidx.core.content.ContextCompat
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

/**
 * 语音识别工具类
 */
class SpeechRecognizerUtil(private val context: Context) {
    
    private var speechRecognizer: SpeechRecognizer? = null
    private var isListening = false
    private var isContinuousMode = false // 连续识别模式
    private var isUserCancelled = false // 用户主动取消标志
    private var onResultCallback: ((String) -> Unit)? = null
    private var onErrorCallback: ((String) -> Unit)? = null
    private var onPartialResultCallback: ((String) -> Unit)? = null
    
    /**
     * 检查是否有麦克风权限
     */
    fun hasPermission(): Boolean {
        return ContextCompat.checkSelfPermission(
            context,
            Manifest.permission.RECORD_AUDIO
        ) == PackageManager.PERMISSION_GRANTED
    }
    
    /**
     * 检查是否支持语音识别
     */
    fun isAvailable(): Boolean {
        return SpeechRecognizer.isRecognitionAvailable(context)
    }
    
    /**
     * 检查是否正在识别
     */
    fun isRecognizing(): Boolean {
        return isListening
    }
    
    /**
     * 开始语音识别
     */
    fun startListening(
        onResult: (String) -> Unit,
        onError: (String) -> Unit,
        onPartialResult: ((String) -> Unit)? = null,
        continuous: Boolean = false
    ): Boolean {
        if (!isAvailable()) {
            onError("设备不支持语音识别")
            return false
        }
        
        if (!hasPermission()) {
            onError("需要麦克风权限")
            return false
        }
        
        if (isListening && !continuous) {
            stopListening()
        }
        
        isContinuousMode = continuous
        isUserCancelled = false // 重置取消标志
        onResultCallback = onResult
        onErrorCallback = onError
        onPartialResultCallback = onPartialResult
        
        if (speechRecognizer == null) {
            speechRecognizer = SpeechRecognizer.createSpeechRecognizer(context)
        }
        
        val intent = Intent(RecognizerIntent.ACTION_RECOGNIZE_SPEECH).apply {
            putExtra(RecognizerIntent.EXTRA_LANGUAGE_MODEL, RecognizerIntent.LANGUAGE_MODEL_FREE_FORM)
            putExtra(RecognizerIntent.EXTRA_LANGUAGE, "zh-CN")
            putExtra(RecognizerIntent.EXTRA_PARTIAL_RESULTS, true)
        }
        
        speechRecognizer?.setRecognitionListener(object : RecognitionListener {
            override fun onReadyForSpeech(params: android.os.Bundle?) {
                isListening = true
            }
            
            override fun onBeginningOfSpeech() {}
            
            override fun onRmsChanged(rmsdB: Float) {}
            
            override fun onBufferReceived(buffer: ByteArray?) {}
            
            override fun onEndOfSpeech() {
                isListening = false
            }
            
            override fun onError(error: Int) {
                isListening = false
                
                // 如果是用户主动取消，静默处理，不显示错误
                if (isUserCancelled && error == SpeechRecognizer.ERROR_CLIENT) {
                    isUserCancelled = false // 重置标志
                    return
                }
                
                val errorMessage = when (error) {
                    SpeechRecognizer.ERROR_AUDIO -> "音频错误"
                    SpeechRecognizer.ERROR_CLIENT -> "客户端错误"
                    SpeechRecognizer.ERROR_INSUFFICIENT_PERMISSIONS -> "权限不足"
                    SpeechRecognizer.ERROR_NETWORK -> "网络错误"
                    SpeechRecognizer.ERROR_NETWORK_TIMEOUT -> "网络超时"
                    SpeechRecognizer.ERROR_NO_MATCH -> "无匹配结果"
                    SpeechRecognizer.ERROR_RECOGNIZER_BUSY -> "识别器忙碌"
                    SpeechRecognizer.ERROR_SERVER -> "服务器错误"
                    SpeechRecognizer.ERROR_SPEECH_TIMEOUT -> "语音超时"
                    else -> "未知错误"
                }
                
                // 某些错误在连续模式下可以忽略并继续
                val shouldContinue = isContinuousMode && when (error) {
                    SpeechRecognizer.ERROR_NO_MATCH,
                    SpeechRecognizer.ERROR_SPEECH_TIMEOUT -> true
                    else -> false
                }
                
                if (!shouldContinue) {
                    onErrorCallback?.invoke(errorMessage)
                } else {
                    // 静默处理，继续识别
                    CoroutineScope(Dispatchers.Main).launch {
                        delay(100)
                        if (isContinuousMode && speechRecognizer != null) {
                            try {
                                speechRecognizer?.startListening(intent)
                            } catch (e: Exception) {
                                onErrorCallback?.invoke("重启识别失败: ${e.message}")
                            }
                        }
                    }
                }
            }
            
            override fun onResults(results: android.os.Bundle?) {
                val matches = results?.getStringArrayList(SpeechRecognizer.RESULTS_RECOGNITION)
                if (!matches.isNullOrEmpty()) {
                    onResultCallback?.invoke(matches[0])
                }
                isListening = false
                
                // 如果是连续模式，自动重新开始识别
                if (isContinuousMode && speechRecognizer != null) {
                    CoroutineScope(Dispatchers.Main).launch {
                        delay(100)
                        if (isContinuousMode && speechRecognizer != null) {
                            try {
                                speechRecognizer?.startListening(intent)
                            } catch (e: Exception) {
                                onErrorCallback?.invoke("重启识别失败: ${e.message}")
                            }
                        }
                    }
                }
            }
            
            override fun onPartialResults(partialResults: android.os.Bundle?) {
                val matches = partialResults?.getStringArrayList(SpeechRecognizer.RESULTS_RECOGNITION)
                if (!matches.isNullOrEmpty()) {
                    onPartialResultCallback?.invoke(matches[0])
                }
            }
            
            override fun onEvent(eventType: Int, params: android.os.Bundle?) {}
        })
        
        speechRecognizer?.startListening(intent)
        return true
    }
    
    /**
     * 停止语音识别（但保留实例，用于连续模式）
     */
    fun stopListening() {
        isContinuousMode = false
        isUserCancelled = true // 标记为用户主动取消
        speechRecognizer?.stopListening()
        speechRecognizer?.cancel()
        isListening = false
    }
    
    /**
     * 完全停止并释放资源
     */
    fun stopAndRelease() {
        stopListening()
        speechRecognizer?.destroy()
        speechRecognizer = null
        onResultCallback = null
        onErrorCallback = null
        onPartialResultCallback = null
    }
    
    /**
     * 释放资源
     */
    fun release() {
        stopAndRelease()
    }
}

