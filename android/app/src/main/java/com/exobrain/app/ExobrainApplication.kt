package com.exobrain.app

import android.app.Application
import coil.ImageLoader
import coil.ImageLoaderFactory
import com.exobrain.app.data.ExobrainImageLoaderFactory
import com.exobrain.app.push.PushNotificationManager
import com.exobrain.app.work.WorkManagerHelper

class ExobrainApplication : Application(), ImageLoaderFactory {
    private val imageLoaderFactory = ExobrainImageLoaderFactory(this)
    
    override fun onCreate() {
        super.onCreate()

        // 初始化推送通知管理器
        PushNotificationManager.initialize(this)
        
        // 启动提醒检查后台任务
        WorkManagerHelper.startReminderCheck(this)
    }
    
    override fun newImageLoader(): ImageLoader {
        return imageLoaderFactory.newImageLoader()
    }
}
