package com.exobrain.app.push

import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.os.Build
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import com.exobrain.app.R
import com.exobrain.app.data.local.AuthTokenManager
import com.exobrain.app.data.network.ApiClient
import com.exobrain.app.data.model.RegisterPushDeviceRequest
import com.exobrain.app.data.model.UnregisterPushDeviceRequest
import com.google.firebase.messaging.FirebaseMessaging
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.tasks.await

/**
 * 推送通知管理器
 * 负责管理FCM token和注册设备
 */
object PushNotificationManager {
    private const val CHANNEL_ID = "exobrain_notifications"
    private const val CHANNEL_NAME = "Exobrain 通知"
    private const val CHANNEL_DESCRIPTION = "接收提醒、建议和其他通知"
    
    private var notificationManager: NotificationManager? = null
    private var context: Context? = null
    
    /**
     * 初始化推送通知管理器
     */
    fun initialize(context: Context) {
        this.context = context.applicationContext
        notificationManager = context.getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager
        
        // 创建通知渠道（Android 8.0+）
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            val channel = NotificationChannel(
                CHANNEL_ID,
                CHANNEL_NAME,
                NotificationManager.IMPORTANCE_DEFAULT
            ).apply {
                description = CHANNEL_DESCRIPTION
                enableVibration(true)
                enableLights(true)
            }
            notificationManager?.createNotificationChannel(channel)
        }
    }
    
    /**
     * 获取FCM token并注册到服务器
     */
    suspend fun registerDevice(): String? {
        return try {
            val token = FirebaseMessaging.getInstance().token.await()
            registerDeviceToServer(token)
            token
        } catch (e: Exception) {
            android.util.Log.e("PushNotificationManager", "Failed to get FCM token", e)
            null
        }
    }
    
    /**
     * 注册设备到服务器（suspend版本）
     */
    suspend fun registerDeviceToServer(token: String): Boolean {
        val context = this.context ?: return false
        if (!AuthTokenManager.getInstance().isLoggedIn()) {
            return false
        }
        
        return try {
            val deviceId = android.provider.Settings.Secure.getString(
                context.contentResolver,
                android.provider.Settings.Secure.ANDROID_ID
            )
            val appVersion = try {
                val packageInfo = context.packageManager.getPackageInfo(context.packageName, 0)
                packageInfo.versionName ?: "1.0.0"
            } catch (e: Exception) {
                "1.0.0"
            }
            
            val request = RegisterPushDeviceRequest(
                platform = "android",
                token = token,
                deviceId = deviceId,
                appVersion = appVersion
            )
            
            val response = ApiClient.apiService.registerPushDevice(request)
            if (response.isSuccessful && response.body()?.ok == true) {
                android.util.Log.d("PushNotificationManager", "Device registered successfully")
                true
            } else {
                android.util.Log.e("PushNotificationManager", "Failed to register device: ${response.body()?.err}")
                false
            }
        } catch (e: Exception) {
            android.util.Log.e("PushNotificationManager", "Failed to register device", e)
            false
        }
    }
    
    /**
     * 注销设备
     */
    suspend fun unregisterDevice(token: String): Boolean {
        if (!AuthTokenManager.getInstance().isLoggedIn()) {
            return false
        }
        
        return try {
            val request = UnregisterPushDeviceRequest(token = token)
            val response = ApiClient.apiService.unregisterPushDevice(request)
            if (response.isSuccessful && response.body()?.ok == true) {
                android.util.Log.d("PushNotificationManager", "Device unregistered successfully")
                true
            } else {
                android.util.Log.e("PushNotificationManager", "Failed to unregister device: ${response.body()?.err}")
                false
            }
        } catch (e: Exception) {
            android.util.Log.e("PushNotificationManager", "Failed to unregister device", e)
            false
        }
    }
    
    /**
     * 显示通知
     */
    fun showNotification(
        notificationId: Int,
        title: String,
        body: String,
        data: Map<String, String>? = null
    ) {
        val context = this.context ?: return
        val notificationManager = this.notificationManager ?: return
        
        // 创建Intent用于点击通知时打开应用
        val intent = context.packageManager.getLaunchIntentForPackage(context.packageName)
            ?: Intent(Intent.ACTION_MAIN).apply {
                addCategory(Intent.CATEGORY_LAUNCHER)
                setPackage(context.packageName)
            }
        
        // 添加数据到Intent extras
        data?.forEach { (key, value) ->
            intent.putExtra(key, value)
        }
        
        // 创建PendingIntent
        val pendingIntent = PendingIntent.getActivity(
            context,
            notificationId,
            intent,
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        )
        
        val builder = NotificationCompat.Builder(context, CHANNEL_ID)
            .setSmallIcon(R.drawable.ic_launcher)
            .setContentTitle(title)
            .setContentText(body)
            .setPriority(NotificationCompat.PRIORITY_DEFAULT)
            .setAutoCancel(true)
            .setContentIntent(pendingIntent)
        
        // 显示通知
        try {
            notificationManager.notify(notificationId, builder.build())
        } catch (e: Exception) {
            android.util.Log.e("PushNotificationManager", "Failed to show notification", e)
        }
    }
    
    /**
     * 取消通知
     */
    fun cancelNotification(notificationId: Int) {
        notificationManager?.cancel(notificationId)
    }
    
    /**
     * 取消所有通知
     */
    fun cancelAllNotifications() {
        notificationManager?.cancelAll()
    }
}

