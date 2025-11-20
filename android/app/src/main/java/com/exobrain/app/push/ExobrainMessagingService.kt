package com.exobrain.app.push

import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import androidx.core.app.NotificationCompat
import com.exobrain.app.MainActivity
import com.exobrain.app.R
import com.google.firebase.messaging.FirebaseMessagingService
import com.google.firebase.messaging.RemoteMessage
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch

/**
 * FCM消息服务
 * 处理接收到的推送通知
 */
class ExobrainMessagingService : FirebaseMessagingService() {
    
    override fun onCreate() {
        super.onCreate()
        PushNotificationManager.initialize(this)
    }
    
    /**
     * 当收到FCM消息时调用
     */
    override fun onMessageReceived(remoteMessage: RemoteMessage) {
        android.util.Log.d(TAG, "From: ${remoteMessage.from}")
        
        // 检查消息是否包含数据负载
        if (remoteMessage.data.isNotEmpty()) {
            android.util.Log.d(TAG, "Message data payload: ${remoteMessage.data}")
            handleDataMessage(remoteMessage.data)
        }
        
        // 检查消息是否包含通知负载
        remoteMessage.notification?.let {
            android.util.Log.d(TAG, "Message Notification Body: ${it.body}")
            handleNotificationMessage(remoteMessage)
        }
    }
    
    /**
     * 处理数据消息
     */
    private fun handleDataMessage(data: Map<String, String>) {
        val title = data["title"] ?: "新通知"
        val body = data["body"] ?: ""
        val type = data["type"] ?: ""
        val id = data["id"]?.toLongOrNull()
        
        // 显示通知
        val notificationId = id?.toInt() ?: System.currentTimeMillis().toInt()
        PushNotificationManager.showNotification(
            notificationId = notificationId,
            title = title,
            body = body,
            data = data
        )
        
        // 根据类型处理不同的操作
        when (type) {
            "reminder" -> {
                // 提醒通知，可以导航到提醒详情
            }
            "suggestion" -> {
                // 建议通知，可以导航到建议页面
            }
            "chat" -> {
                // 聊天通知，可以导航到聊天页面
            }
        }
    }
    
    /**
     * 处理通知消息
     */
    private fun handleNotificationMessage(remoteMessage: RemoteMessage) {
        val notification = remoteMessage.notification ?: return
        val data = remoteMessage.data
        
        val title = notification.title ?: "新通知"
        val body = notification.body ?: ""
        
        val notificationId = data["id"]?.toLongOrNull()?.toInt() 
            ?: System.currentTimeMillis().toInt()
        
        // 创建点击意图
        val intent = Intent(this, MainActivity::class.java).apply {
            flags = Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TASK
            // 添加数据到Intent
            data.forEach { (key, value) ->
                putExtra(key, value)
            }
        }
        
        val pendingIntent = PendingIntent.getActivity(
            this,
            0,
            intent,
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT
        )
        
        // 显示通知
        PushNotificationManager.showNotification(
            notificationId = notificationId,
            title = title,
            body = body,
            data = data
        )
    }
    
    /**
     * 当FCM token更新时调用
     * 需要重新注册设备
     */
    override fun onNewToken(token: String) {
        android.util.Log.d(TAG, "Refreshed token: $token")
        sendRegistrationToServer(token)
    }
    
    /**
     * 发送token到服务器
     */
    private fun sendRegistrationToServer(token: String) {
        CoroutineScope(Dispatchers.IO).launch {
            PushNotificationManager.registerDeviceToServer(token)
        }
    }
    
    companion object {
        private const val TAG = "ExobrainMessaging"
    }
}

