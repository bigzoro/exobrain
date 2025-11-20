package com.exobrain.app.ui.component

import androidx.compose.animation.*
import androidx.compose.animation.core.*
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.detectDragGestures
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.draw.scale
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import androidx.compose.ui.graphics.vector.ImageVector
import kotlin.math.roundToInt

/**
 * 全局快速创建浮动操作按钮（扩展FAB）
 * 类似Web端的FloatingActionButton，支持扩展菜单
 */
data class QuickAction(
    val label: String,
    val icon: ImageVector,
    val onClick: () -> Unit
)

@Composable
fun GlobalFloatingActionButton(
    actions: List<QuickAction>,
    modifier: Modifier = Modifier,
    bottomNavHeightDp: Float = 64f // 底部导航栏高度（dp）
) {
    var expanded by remember { mutableStateOf(false) }
    var offsetX by remember { mutableStateOf(0f) }
    var offsetY by remember { mutableStateOf(0f) }
    var parentSize by remember { mutableStateOf(Offset.Zero) }
    val density = LocalDensity.current
    
    // 转换为像素值
    val bottomNavHeightPx = with(density) { bottomNavHeightDp.dp.toPx() }
    val defaultPaddingPx = with(density) { 16.dp.toPx() }
    val buttonSizePx = with(density) { 56.dp.toPx() } // FAB标准大小
    
    // 默认位置：右侧16dp，底部（导航栏上方）16dp
    val defaultOffsetY = with(density) { (defaultPaddingPx + bottomNavHeightPx) }
    LaunchedEffect(Unit) {
        // 初始化默认位置在右下角（导航栏上方）
        if (offsetY == 0f) {
            offsetY = defaultOffsetY
        }
    }
    
    Box(
        modifier = modifier
            .fillMaxSize()
            .onGloballyPositioned { coordinates ->
                parentSize = Offset(coordinates.size.width.toFloat(), coordinates.size.height.toFloat())
            }
    ) {
        // 遮罩层
        AnimatedVisibility(
            visible = expanded,
            enter = fadeIn(),
            exit = fadeOut()
        ) {
            Box(
                modifier = Modifier
                    .fillMaxSize()
                    .background(Color.Black.copy(alpha = 0.3f))
                    .clickable { expanded = false }
            )
        }
        
        // 菜单项（从下往上排列）
        Column(
            modifier = Modifier
                .align(Alignment.BottomEnd)
                .offset {
                    IntOffset(
                        x = offsetX.roundToInt(),
                        y = -((offsetY.roundToInt() + with(density) { 80.dp.toPx() }.roundToInt()))
                    )
                },
            verticalArrangement = Arrangement.spacedBy(12.dp),
            horizontalAlignment = Alignment.End
        ) {
            actions.reversed().forEachIndexed { index, action ->
                QuickActionItem(
                    action = action,
                    visible = expanded,
                    delay = (actions.size - 1 - index) * 50,
                    onClick = {
                        action.onClick()
                        expanded = false
                    }
                )
            }
        }
        
        // 主按钮（可拖动）
        FloatingActionButton(
            onClick = { expanded = !expanded },
            modifier = Modifier
                .align(Alignment.BottomEnd)
                .offset {
                    IntOffset(
                        x = offsetX.roundToInt(),
                        y = -offsetY.roundToInt()
                    )
                }
                .pointerInput(Unit) {
                    detectDragGestures(
                        onDragEnd = {
                            // 拖动结束时，将按钮吸附到最近的边缘
                            if (parentSize.x > 0f) {
                                val centerX = parentSize.x / 2f
                                // 当前按钮中心的X坐标
                                val currentCenterX = parentSize.x + offsetX - defaultPaddingPx - buttonSizePx / 2f
                                
                                // 水平方向：吸附到左侧或右侧
                                val targetX = if (currentCenterX > centerX) {
                                    0f // 吸附到右侧
                                } else {
                                    -(parentSize.x - defaultPaddingPx - buttonSizePx) // 吸附到左侧
                                }
                                
                                offsetX = targetX
                            }
                            
                            // 垂直方向：保持在底部（导航栏上方），不吸附
                            // offsetY保持不变
                        }
                    ) { change, dragAmount ->
                        change.consume()
                        
                        if (parentSize.x > 0f && parentSize.y > 0f) {
                            // 限制拖动范围
                            val minX = -(parentSize.x - defaultPaddingPx - buttonSizePx)
                            val maxX = 0f
                            val minY = defaultPaddingPx + bottomNavHeightPx // 最小Y：导航栏上方16dp
                            val maxY = parentSize.y - defaultPaddingPx - buttonSizePx // 最大Y：屏幕顶部
                            
                            offsetX = (offsetX + dragAmount.x).coerceIn(minX, maxX)
                            offsetY = (offsetY - dragAmount.y).coerceIn(minY, maxY)
                        }
                    }
                }
                .scale(if (expanded) 0.9f else 1f),
            containerColor = MaterialTheme.colorScheme.primaryContainer,
            contentColor = MaterialTheme.colorScheme.onPrimaryContainer,
            shape = RoundedCornerShape(24.dp)
        ) {
            Icon(
                imageVector = if (expanded) Icons.Default.Close else Icons.Default.Add,
                contentDescription = if (expanded) "关闭菜单" else "快速创建",
                modifier = Modifier.rotate(
                    if (expanded) 45f else 0f
                )
            )
        }
    }
}

@Composable
private fun QuickActionItem(
    action: QuickAction,
    visible: Boolean,
    delay: Int,
    onClick: () -> Unit
) {
    val scale by animateFloatAsState(
        targetValue = if (visible) 1f else 0f,
        animationSpec = spring(
            dampingRatio = Spring.DampingRatioMediumBouncy,
            stiffness = Spring.StiffnessLow
        ),
        label = "scale"
    )
    
    val alpha by animateFloatAsState(
        targetValue = if (visible) 1f else 0f,
        animationSpec = tween(
            durationMillis = 200 + delay,
            easing = FastOutSlowInEasing
        ),
        label = "alpha"
    )
    
    Row(
        modifier = Modifier
            .scale(scale)
            .alpha(alpha)
            .clip(RoundedCornerShape(24.dp))
            .background(MaterialTheme.colorScheme.surface)
            .clickable(onClick = onClick)
            .padding(horizontal = 16.dp, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp)
    ) {
        Text(
            text = action.label,
            style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.onSurface
        )
        Icon(
            imageVector = action.icon,
            contentDescription = action.label,
            tint = MaterialTheme.colorScheme.primary
        )
    }
}

