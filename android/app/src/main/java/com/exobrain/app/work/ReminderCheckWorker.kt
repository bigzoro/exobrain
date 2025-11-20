package com.exobrain.app.work

import android.content.Context
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import androidx.work.CoroutineWorker
import androidx.work.WorkerParameters
import androidx.work.workDataOf
import com.exobrain.app.R
import com.exobrain.app.data.local.AuthTokenManager
import com.exobrain.app.data.local.database.ExobrainDatabase
import com.exobrain.app.data.model.Reminder
import com.exobrain.app.data.network.ApiClient
import com.exobrain.app.push.PushNotificationManager
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

/**
 * 提醒检查Worker
 * 定期检查到期的提醒并显示通知
 */
class ReminderCheckWorker(
    context: Context,
    params: WorkerParameters
) : CoroutineWorker(context, params) {
    
    override suspend fun doWork(): Result = withContext(Dispatchers.IO) {
        try {
            // 检查是否已登录
            if (!AuthTokenManager.getInstance().isLoggedIn()) {
                return@withContext Result.success()
            }
            
            // 检查到期的提醒
            val response = ApiClient.apiService.pullDueReminders(
                com.exobrain.app.data.model.PullRemindersRequest(
                    limit = 10,
                    cooldown = 60,
                    claim = true
                )
            )
            
            if (response.isSuccessful && response.body()?.ok == true) {
                val reminders = response.body()!!.data!!
                
                // 为每个到期的提醒显示通知
                reminders.forEach { reminder ->
                    showReminderNotification(reminder)
                }
                
                Result.success(workDataOf("checked" to reminders.size))
            } else {
                Result.retry()
            }
        } catch (e: Exception) {
            android.util.Log.e("ReminderCheckWorker", "Failed to check reminders", e)
            Result.retry()
        }
    }
    
    private fun showReminderNotification(reminder: Reminder) {
        val notificationId = reminder.id.toInt()
        val title = "提醒：${reminder.text}"
        val body = reminder.whenAt ?: "现在"
        
        PushNotificationManager.showNotification(
            notificationId = notificationId,
            title = title,
            body = body,
            data = mapOf(
                "type" to "reminder",
                "reminder_id" to reminder.id.toString()
            )
        )
    }
}

