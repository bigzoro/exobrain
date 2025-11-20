package com.exobrain.app.ui.navigation

import androidx.compose.foundation.layout.*
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.navigation.NavDestination.Companion.hierarchy
import androidx.navigation.NavGraph.Companion.findStartDestination
import androidx.navigation.NavHostController
import androidx.navigation.compose.currentBackStackEntryAsState
import com.exobrain.app.ui.component.BottomNavigationBar
import com.exobrain.app.ui.component.BottomNavItems
import com.exobrain.app.ui.component.GlobalFloatingActionButton
import com.exobrain.app.ui.component.QuickAction

/**
 * 主导航容器，包含底部导航栏
 * 只在主要页面（底部导航栏的5个页面）显示底部导航栏
 */
@Composable
fun MainNavigation(
    navController: NavHostController,
    startDestination: String = Screen.Login.route
) {
    val navBackStackEntry by navController.currentBackStackEntryAsState()
    val currentRoute = navBackStackEntry?.destination?.route
    
    // 判断当前路由是否是底部导航栏的路由
    val isBottomNavRoute = currentRoute in listOf(
        Screen.Dashboard.route,
        Screen.Notes.route,
        Screen.Reminders.route,
        Screen.Chat.route,
        Screen.Profile.route
    )
    
    // 用于底部导航栏的选中路由，如果不在底部导航栏路由中，默认选中首页
    val selectedRoute = if (isBottomNavRoute) currentRoute!! else Screen.Dashboard.route
    
    // 全局快速创建菜单（只在主页面显示）
    val quickActions = remember {
        listOf(
            QuickAction(
                label = "新建笔记",
                icon = Icons.Default.Add,
                onClick = { navController.navigate(Screen.Notes.route) }
            ),
            QuickAction(
                label = "新建提醒",
                icon = Icons.Default.AccessAlarm,
                onClick = { navController.navigate(Screen.Reminders.route) }
            ),
            QuickAction(
                label = "AI对话",
                icon = Icons.Default.ChatBubble,
                onClick = { navController.navigate(Screen.Chat.route) }
            ),
            QuickAction(
                label = "拍照识别",
                icon = Icons.Default.PhotoCamera,
                onClick = { navController.navigate(Screen.ImageRecognize.route) }
            )
        )
    }
    
    Scaffold(
        bottomBar = {
            if (isBottomNavRoute) {
                BottomNavigationBar(
                    items = BottomNavItems.allItems,
                    selectedRoute = selectedRoute,
                    onItemClick = { targetRoute ->
                        // 如果点击的是当前路由，不执行导航
                        val current = currentRoute ?: ""
                        if (current != targetRoute) {
                            // 对于底部导航栏页面切换，使用简化的导航逻辑
                            // 找到第一个底部导航栏页面作为起始点
                            val bottomNavStartRoute = Screen.Dashboard.route
                            
                            navController.navigate(targetRoute) {
                                // 弹出到第一个底部导航栏页面之前，清除中间的页面
                                // 但保留 Dashboard 本身（inclusive = false）
                                popUpTo(bottomNavStartRoute) {
                                    saveState = true
                                    inclusive = false
                                }
                                // 避免同一目的地的多个副本
                                launchSingleTop = true
                                // 恢复之前保存的状态
                                restoreState = true
                            }
                        }
                    }
                )
            }
        }
    ) { paddingValues ->
        Box(modifier = Modifier.fillMaxSize()) {
            NavGraph(
                navController = navController,
                startDestination = startDestination,
                modifier = Modifier.padding(paddingValues)
            )
            
            // 全局快速创建菜单（只在主页面显示）
            if (isBottomNavRoute) {
                GlobalFloatingActionButton(
                    actions = quickActions,
                    modifier = Modifier.fillMaxSize(),
                    bottomNavHeightDp = 64f // 底部导航栏高度64dp
                )
            }
        }
    }
}

