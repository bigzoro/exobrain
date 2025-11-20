package com.exobrain.app.data.sync

import android.content.Context
import android.net.ConnectivityManager
import android.net.NetworkCapabilities
import com.exobrain.app.data.local.database.ExobrainDatabase
import com.exobrain.app.data.repository.NoteRepository
import com.exobrain.app.data.repository.ReminderRepository
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.flowOn
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/**
 * 数据同步管理器
 * 负责在后台同步离线数据
 */
class SyncManager(
    private val context: Context,
    private val database: ExobrainDatabase
) {
    private val noteRepository = NoteRepository(database = database)
    private val reminderRepository = ReminderRepository(database = database)
    private val scope = CoroutineScope(Dispatchers.IO)
    
    /**
     * 检查网络连接
     */
    private fun isNetworkAvailable(): Boolean {
        val connectivityManager = context.getSystemService(Context.CONNECTIVITY_SERVICE) as ConnectivityManager
        val network = connectivityManager.activeNetwork ?: return false
        val capabilities = connectivityManager.getNetworkCapabilities(network) ?: return false
        return capabilities.hasCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET) &&
               capabilities.hasCapability(NetworkCapabilities.NET_CAPABILITY_VALIDATED)
    }
    
    /**
     * 获取待同步数量
     */
    suspend fun getPendingCount(): Int {
        return withContext(Dispatchers.IO) {
            val notesCount = noteRepository.getPendingNotesCount()
            val remindersCount = reminderRepository.getPendingRemindersCount()
            notesCount + remindersCount
        }
    }
    
    /**
     * 更新同步状态
     */
    private suspend fun updateSyncStatus() {
        val isOnline = isNetworkAvailable()
        val pendingCount = getPendingCount()
        
        SyncStatusManager.updateStatus(
            pendingCount = pendingCount,
            isOnline = isOnline
        )
    }
    
    /**
     * 同步所有待同步的数据
     */
    fun syncAll() {
        if (!isNetworkAvailable()) {
            SyncStatusManager.setOnline(false)
            return
        }
        
        SyncStatusManager.setOnline(true)
        
        scope.launch {
            try {
                SyncStatusManager.setSyncing(true)
                
                // 同步笔记
                noteRepository.syncPendingNotes()
                
                // 同步提醒
                reminderRepository.syncPendingReminders()
                
                SyncStatusManager.setLastSyncTime(System.currentTimeMillis())
                
            } catch (e: Exception) {
                // 同步失败，记录日志
                android.util.Log.e("SyncManager", "Sync failed", e)
                SyncStatusManager.setFailedCount(SyncStatusManager.status.value.failedCount + 1)
            } finally {
                SyncStatusManager.setSyncing(false)
                updateSyncStatus()
            }
        }
    }
    
    /**
     * 定期同步（每5分钟）
     */
    fun startPeriodicSync() {
        scope.launch {
            // 初始更新状态
            updateSyncStatus()
            
            while (true) {
                kotlinx.coroutines.delay(5 * 60 * 1000) // 5分钟
                updateSyncStatus()
                syncAll()
            }
        }
    }
    
    /**
     * 手动刷新同步状态
     */
    fun refreshStatus() {
        scope.launch {
            updateSyncStatus()
        }
    }
}

