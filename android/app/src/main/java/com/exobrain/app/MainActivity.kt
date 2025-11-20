package com.exobrain.app

import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.view.ViewTreeObserver
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.core.view.WindowCompat
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalView
import androidx.navigation.compose.rememberNavController
import kotlinx.coroutines.flow.launchIn
import kotlinx.coroutines.flow.onEach
import com.exobrain.app.data.local.AuthTokenManager
import com.exobrain.app.data.local.ThemePreferenceManager
import com.exobrain.app.data.local.database.ExobrainDatabase
import com.exobrain.app.data.sync.SyncManager
import com.exobrain.app.push.PushNotificationManager
import com.exobrain.app.ui.navigation.MainNavigation
import com.exobrain.app.ui.navigation.Screen
import com.exobrain.app.ui.theme.ExobrainTheme
import com.exobrain.app.util.AuthEventBus
import com.exobrain.app.util.AuthEvent
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.flow.launchIn
import kotlinx.coroutines.flow.onEach

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        val startTime = System.currentTimeMillis()
        android.util.Log.d("MainActivity", "onCreate started")
        
        super.onCreate(savedInstanceState)
        android.util.Log.d("MainActivity", "super.onCreate() took ${System.currentTimeMillis() - startTime}ms")
        
        val authStart = System.currentTimeMillis()
        // 初始化AuthTokenManager（轻量级操作，可以立即执行）
        AuthTokenManager.getInstance(applicationContext)
        android.util.Log.d("MainActivity", "AuthTokenManager init took ${System.currentTimeMillis() - authStart}ms")
        
        // 立即在后台线程初始化数据库，确保在UI渲染前完成
        // 使用 runBlocking 确保数据库初始化完成后再渲染UI
        val databaseInitJob = CoroutineScope(Dispatchers.IO).launch {
            val dbStart = System.currentTimeMillis()
            // 初始化数据库（提前初始化，避免后续调用时阻塞）
            val database = ExobrainDatabase.getDatabase(applicationContext)
            android.util.Log.d("MainActivity", "Database init took ${System.currentTimeMillis() - dbStart}ms")
            
            // 启动同步管理器
            val syncStart = System.currentTimeMillis()
            val syncManager = SyncManager(applicationContext, database)
            syncManager.startPeriodicSync()
            android.util.Log.d("MainActivity", "SyncManager init took ${System.currentTimeMillis() - syncStart}ms")
        }
        
        // 初始化推送通知（如果已登录）- 已在后台线程
        if (AuthTokenManager.getInstance().isLoggedIn()) {
            CoroutineScope(Dispatchers.IO).launch {
                try {
                    PushNotificationManager.registerDevice()
                } catch (e: Exception) {
                    android.util.Log.e("MainActivity", "Failed to register push device", e)
                }
            }
        }
        
        // 确保窗口可见，避免黑屏
        // 立即设置窗口属性，确保窗口正确初始化
        window.setBackgroundDrawableResource(android.R.color.transparent)
        WindowCompat.setDecorFitsSystemWindows(window, false)
        
        // 确保窗口获得焦点，触发首次渲染
        window.decorView.post {
            window.decorView.requestFocus()
        }
        
        val setContentStart = System.currentTimeMillis()
        android.util.Log.d("MainActivity", "About to call setContent, elapsed: ${System.currentTimeMillis() - startTime}ms")
        
        setContent {
            val setContentTime = System.currentTimeMillis() - setContentStart
            android.util.Log.d("MainActivity", "setContent lambda started, took ${setContentTime}ms")
            
            // 简化：直接使用系统主题，避免 I/O 操作
            val themeStart = System.currentTimeMillis()
            val systemDarkTheme = isSystemInDarkTheme()
            android.util.Log.d("MainActivity", "Theme check took ${System.currentTimeMillis() - themeStart}ms")
            
            val exobrainThemeStart = System.currentTimeMillis()
            ExobrainTheme(darkTheme = systemDarkTheme) {
                android.util.Log.d("MainActivity", "ExobrainTheme composition started, took ${System.currentTimeMillis() - exobrainThemeStart}ms")
                
                val surfaceStart = System.currentTimeMillis()
                Surface(
                    modifier = Modifier.fillMaxSize(),
                    color = MaterialTheme.colorScheme.background
                ) {
                    android.util.Log.d("MainActivity", "Surface composition started, took ${System.currentTimeMillis() - surfaceStart}ms")
                    
                    // 强制触发首次渲染后的屏幕刷新
                    val view = LocalView.current
                    DisposableEffect(Unit) {
                        android.util.Log.d("MainActivity", "DisposableEffect: First composition completed")
                        // 使用多个延迟刷新，确保在不同时机都能触发
                        val handler = Handler(Looper.getMainLooper())
                        
                        // 立即刷新
                        view.post {
                            view.invalidate()
                            view.requestLayout()
                            (view.context as? ComponentActivity)?.window?.let { window ->
                                window.decorView.invalidate()
                                window.decorView.requestLayout()
                                window.decorView.postInvalidate()
                            }
                        }
                        
                        // 延迟刷新
                        handler.postDelayed({
                            view.invalidate()
                            view.requestLayout()
                            (view.context as? ComponentActivity)?.window?.let { window ->
                                window.decorView.invalidate()
                                window.decorView.requestLayout()
                                window.decorView.postInvalidate()
                            }
                        }, 16) // 一帧的时间
                        
                        handler.postDelayed({
                            view.invalidate()
                            view.requestLayout()
                            (view.context as? ComponentActivity)?.window?.let { window ->
                                window.decorView.invalidate()
                                window.decorView.requestLayout()
                                window.decorView.postInvalidate()
                            }
                        }, 50)
                        
                        onDispose { }
                    }
                    
                    // 确保至少有一个可见的内容，强制触发渲染
                    Box(modifier = Modifier.fillMaxSize()) {
                        val navStart = System.currentTimeMillis()
                    val navController = rememberNavController()
                    val startDestination = if (AuthTokenManager.getInstance().isLoggedIn()) {
                        Screen.Dashboard.route
                    } else {
                        Screen.Login.route
                    }
                    android.util.Log.d("MainActivity", "Navigation setup took ${System.currentTimeMillis() - navStart}ms")
                    
                    // 监听认证事件
                    LaunchedEffect(Unit) {
                        AuthEventBus.authEvents
                            .onEach { event ->
                                when (event) {
                                    is AuthEvent.Unauthorized -> {
                                        // 401未授权，跳转到登录页
                                        navController.navigate(Screen.Login.route) {
                                            popUpTo(0) { inclusive = true }
                                        }
                                    }
                                    is AuthEvent.Logout -> {
                                        // 登出，跳转到登录页
                                        navController.navigate(Screen.Login.route) {
                                            popUpTo(0) { inclusive = true }
                                        }
                                    }
                                }
                            }
                            .launchIn(this)
                    }
                    
                    val mainNavStart = System.currentTimeMillis()
                    MainNavigation(
                        navController = navController,
                        startDestination = startDestination
                    )
                        android.util.Log.d("MainActivity", "MainNavigation composition took ${System.currentTimeMillis() - mainNavStart}ms")
                        android.util.Log.d("MainActivity", "Total setContent took ${System.currentTimeMillis() - setContentStart}ms")
                    }
                }
            }
        }
        
        android.util.Log.d("MainActivity", "onCreate completed, total time: ${System.currentTimeMillis() - startTime}ms")
        
        // 强制刷新窗口，确保 UI 立即显示
        // 使用多个延迟刷新，确保在不同时机都能触发刷新
        val handler = Handler(Looper.getMainLooper())
        window.decorView.post {
            window.decorView.invalidate()
            window.decorView.requestLayout()
        }
        handler.postDelayed({
            window.decorView.invalidate()
            window.decorView.requestLayout()
        }, 50)
        handler.postDelayed({
            window.decorView.invalidate()
            window.decorView.requestLayout()
        }, 100)
    }
    
    override fun onStart() {
        super.onStart()
        // 在 onStart 中强制刷新，确保窗口可见
        val handler = Handler(Looper.getMainLooper())
        
        // 立即刷新
        window.decorView.post {
            window.decorView.invalidate()
            window.decorView.requestLayout()
            window.decorView.postInvalidate()
        }
        
        // 延迟刷新，确保在不同时机都能触发
        handler.postDelayed({
            window.decorView.invalidate()
            window.decorView.requestLayout()
            window.decorView.postInvalidate()
        }, 16) // 一帧时间
        
        handler.postDelayed({
            window.decorView.invalidate()
            window.decorView.requestLayout()
            window.decorView.postInvalidate()
        }, 50)
        
        handler.postDelayed({
            window.decorView.invalidate()
            window.decorView.requestLayout()
            window.decorView.postInvalidate()
        }, 100)
        
        // 监听首次布局完成
        val viewTreeObserver = window.decorView.viewTreeObserver
        viewTreeObserver.addOnGlobalLayoutListener(object : ViewTreeObserver.OnGlobalLayoutListener {
            override fun onGlobalLayout() {
                window.decorView.viewTreeObserver.removeOnGlobalLayoutListener(this)
                // 首次布局完成后强制刷新
                handler.postDelayed({
                    window.decorView.invalidate()
                    window.decorView.requestLayout()
                    window.decorView.postInvalidate()
                }, 16)
            }
        })
    }
    
    override fun onResume() {
        super.onResume()
        // 确保窗口在恢复时可见
        window.decorView.post {
            window.decorView.invalidate()
            window.decorView.requestLayout()
            window.decorView.postInvalidate()
        }
    }
    
    override fun onWindowFocusChanged(hasFocus: Boolean) {
        super.onWindowFocusChanged(hasFocus)
        if (hasFocus) {
            // 窗口获得焦点时强制刷新
            val handler = Handler(Looper.getMainLooper())
            window.decorView.post {
                window.decorView.invalidate()
                window.decorView.requestLayout()
                window.decorView.postInvalidate()
            }
            // 延迟刷新，确保在不同时机都能触发
            handler.postDelayed({
                window.decorView.invalidate()
                window.decorView.requestLayout()
                window.decorView.postInvalidate()
            }, 16)
            handler.postDelayed({
                window.decorView.invalidate()
                window.decorView.requestLayout()
                window.decorView.postInvalidate()
            }, 50)
        }
    }
    
    override fun onAttachedToWindow() {
        super.onAttachedToWindow()
        // 窗口附加时强制刷新
        val handler = Handler(Looper.getMainLooper())
        window.decorView.post {
            window.decorView.invalidate()
            window.decorView.requestLayout()
            window.decorView.postInvalidate()
        }
        handler.postDelayed({
            window.decorView.invalidate()
            window.decorView.requestLayout()
            window.decorView.postInvalidate()
        }, 16)
        handler.postDelayed({
            window.decorView.invalidate()
            window.decorView.requestLayout()
            window.decorView.postInvalidate()
        }, 50)
    }
}

