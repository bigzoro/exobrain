package com.exobrain.app.ui.component

import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.exobrain.app.ui.design.DesignSystem

/**
 * 统一的 TopAppBar 样式配置
 */
object StyledTopAppBarDefaults {
    val topAppBarColors: TopAppBarColors
        @Composable
        get() = TopAppBarDefaults.topAppBarColors(
            containerColor = MaterialTheme.colorScheme.surface
        )
}

/**
 * 统一的 FloatingActionButton 样式
 * 超大圆角 24dp（根据设计规范），增强视觉效果
 */
@Composable
fun StyledFloatingActionButton(
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    containerColor: androidx.compose.ui.graphics.Color = MaterialTheme.colorScheme.primary,
    contentColor: androidx.compose.ui.graphics.Color = MaterialTheme.colorScheme.onPrimary,
    elevation: androidx.compose.material3.FloatingActionButtonElevation = FloatingActionButtonDefaults.elevation(
        defaultElevation = 6.dp,
        pressedElevation = 8.dp,
        hoveredElevation = 8.dp,
        focusedElevation = 8.dp
    ),
    content: @Composable () -> Unit
) {
    FloatingActionButton(
        onClick = onClick,
        modifier = modifier.size(56.dp),
        containerColor = containerColor,
        contentColor = contentColor,
        shape = RoundedCornerShape(DesignSystem.Card.cornerRadius),
        elevation = elevation
    ) {
        content()
    }
}

