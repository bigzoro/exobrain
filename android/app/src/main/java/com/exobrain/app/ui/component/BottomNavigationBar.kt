package com.exobrain.app.ui.component

import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.*
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.scale
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import com.exobrain.app.ui.design.DesignSystem
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/**
 * 底部导航栏项数据类
 */
data class BottomNavItem(
    val route: String,
    val title: String,
    val icon: ImageVector,
    val selectedIcon: ImageVector? = null
)

/**
 * 底部导航栏组件
 * 参考现代应用设计（微信、Telegram等）
 */
@Composable
fun BottomNavigationBar(
    items: List<BottomNavItem>,
    selectedRoute: String,
    onItemClick: (String) -> Unit,
    modifier: Modifier = Modifier
) {
    Surface(
        modifier = modifier
            .fillMaxWidth()
            .height(DesignSystem.BottomNavBar.height),
        color = MaterialTheme.colorScheme.surface,
        shadowElevation = 8.dp,
        tonalElevation = 0.dp
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(
                    horizontal = DesignSystem.BottomNavBar.paddingHorizontal,
                    vertical = DesignSystem.BottomNavBar.paddingVertical
                ),
            horizontalArrangement = Arrangement.SpaceEvenly,
            verticalAlignment = Alignment.CenterVertically
        ) {
            items.forEach { item ->
                BottomNavItem(
                    item = item,
                    isSelected = selectedRoute == item.route,
                    onClick = { onItemClick(item.route) }
                )
            }
        }
    }
}

/**
 * 底部导航栏单个项目
 */
@Composable
private fun RowScope.BottomNavItem(
    item: BottomNavItem,
    isSelected: Boolean,
    onClick: () -> Unit
) {
    // 选中时的缩放动画
    val scale by animateFloatAsState(
        targetValue = if (isSelected) 1.1f else 1.0f,
        animationSpec = tween(durationMillis = 200),
        label = "scale_animation"
    )

    Column(
        modifier = Modifier
            .weight(1f)
            .clickable(
                interactionSource = remember { MutableInteractionSource() },
                indication = null,
                onClick = onClick
            )
            .padding(vertical = 4.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(4.dp)
    ) {
        // 图标容器
        Box(
            modifier = Modifier
                .size(DesignSystem.IconSize.xlarge + DesignSystem.Spacing.XS),
            contentAlignment = Alignment.Center
        ) {
            // 选中指示器（底部圆角条）
            if (isSelected) {
                Box(
                    modifier = Modifier
                        .fillMaxWidth()
                        .height(3.dp)
                        .align(Alignment.BottomCenter)
                        .background(
                            color = MaterialTheme.colorScheme.primary,
                            shape = RoundedCornerShape(topStart = 2.dp, topEnd = 2.dp)
                        )
                )
            }

            // 图标
            Icon(
                imageVector = if (isSelected && item.selectedIcon != null) {
                    item.selectedIcon
                } else {
                    item.icon
                },
                contentDescription = item.title,
                modifier = Modifier
                    .size(DesignSystem.IconSize.medium)
                    .scale(scale),
                tint = if (isSelected) {
                    MaterialTheme.colorScheme.primary
                } else {
                    MaterialTheme.colorScheme.onSurfaceVariant
                }
            )
        }

        // 文字标签
        Text(
            text = item.title,
            fontSize = 12.sp,
            fontWeight = if (isSelected) FontWeight.Bold else FontWeight.Normal,
            color = if (isSelected) {
                MaterialTheme.colorScheme.primary
            } else {
                MaterialTheme.colorScheme.onSurfaceVariant
            },
            modifier = Modifier.scale(scale)
        )
    }
}

/**
 * 预定义的底部导航栏项目
 */
object BottomNavItems {
    val Home = BottomNavItem(
        route = "dashboard",
        title = "首页",
        icon = Icons.Default.Home,
        selectedIcon = Icons.Default.Home
    )

    val Notes = BottomNavItem(
        route = "notes",
        title = "笔记",
        icon = Icons.Default.Description,
        selectedIcon = Icons.Default.Description
    )

    val Reminders = BottomNavItem(
        route = "reminders",
        title = "提醒",
        icon = Icons.Default.Notifications,
        selectedIcon = Icons.Default.NotificationsActive
    )

    val Chat = BottomNavItem(
        route = "chat",
        title = "聊天",
        icon = Icons.Default.Chat,
        selectedIcon = Icons.Default.ChatBubble
    )

    val Profile = BottomNavItem(
        route = "profile",
        title = "我的",
        icon = Icons.Default.Person,
        selectedIcon = Icons.Default.Person
    )

    val allItems = listOf(Home, Chat, Notes, Reminders, Profile)
}

