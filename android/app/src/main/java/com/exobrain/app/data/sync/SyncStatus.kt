package com.exobrain.app.data.sync

import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow

/**
 * 同步状态数据类
 */
data class SyncStatus(
    val isSyncing: Boolean = false,
    val pendingCount: Int = 0,
    val failedCount: Int = 0,
    val lastSyncTime: Long? = null,
    val isOnline: Boolean = true
)

/**
 * 同步状态管理器
 * 用于在UI层观察同步状态
 */
object SyncStatusManager {
    private val _status = MutableStateFlow(SyncStatus())
    val status: StateFlow<SyncStatus> = _status.asStateFlow()
    
    fun updateStatus(
        isSyncing: Boolean = _status.value.isSyncing,
        pendingCount: Int = _status.value.pendingCount,
        failedCount: Int = _status.value.failedCount,
        lastSyncTime: Long? = _status.value.lastSyncTime,
        isOnline: Boolean = _status.value.isOnline
    ) {
        _status.value = SyncStatus(
            isSyncing = isSyncing,
            pendingCount = pendingCount,
            failedCount = failedCount,
            lastSyncTime = lastSyncTime,
            isOnline = isOnline
        )
    }
    
    fun setSyncing(isSyncing: Boolean) {
        _status.value = _status.value.copy(isSyncing = isSyncing)
    }
    
    fun setPendingCount(count: Int) {
        _status.value = _status.value.copy(pendingCount = count)
    }
    
    fun setFailedCount(count: Int) {
        _status.value = _status.value.copy(failedCount = count)
    }
    
    fun setOnline(isOnline: Boolean) {
        _status.value = _status.value.copy(isOnline = isOnline)
    }
    
    fun setLastSyncTime(time: Long) {
        _status.value = _status.value.copy(lastSyncTime = time)
    }
}
