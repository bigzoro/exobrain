package com.exobrain.app.work

import android.content.Context
import androidx.work.Constraints
import androidx.work.ExistingPeriodicWorkPolicy
import androidx.work.NetworkType
import androidx.work.PeriodicWorkRequestBuilder
import androidx.work.WorkManager
import java.util.concurrent.TimeUnit

/**
 * WorkManager辅助类
 * 用于管理后台任务
 */
object WorkManagerHelper {
    
    private const val REMINDER_CHECK_WORK_NAME = "reminder_check_work"
    
    /**
     * 启动提醒检查任务
     * 每30分钟检查一次到期的提醒
     */
    fun startReminderCheck(context: Context) {
        val constraints = Constraints.Builder()
            .setRequiredNetworkType(NetworkType.CONNECTED)
            .build()
        
        val reminderCheckWork = PeriodicWorkRequestBuilder<ReminderCheckWorker>(
            30, TimeUnit.MINUTES,
            15, TimeUnit.MINUTES // 允许15分钟的灵活执行窗口
        )
            .setConstraints(constraints)
            .build()
        
        WorkManager.getInstance(context).enqueueUniquePeriodicWork(
            REMINDER_CHECK_WORK_NAME,
            ExistingPeriodicWorkPolicy.KEEP, // 如果已存在，保持现有任务
            reminderCheckWork
        )
    }
    
    /**
     * 停止提醒检查任务
     */
    fun stopReminderCheck(context: Context) {
        WorkManager.getInstance(context).cancelUniqueWork(REMINDER_CHECK_WORK_NAME)
    }
    
    /**
     * 立即执行一次提醒检查（用于测试）
     */
    fun runReminderCheckNow(context: Context) {
        val constraints = Constraints.Builder()
            .setRequiredNetworkType(NetworkType.CONNECTED)
            .build()
        
        val reminderCheckWork = PeriodicWorkRequestBuilder<ReminderCheckWorker>(
            0, TimeUnit.MINUTES
        )
            .setConstraints(constraints)
            .build()
        
        WorkManager.getInstance(context).enqueue(reminderCheckWork)
    }
}

