package com.exobrain.app.ui.component

import androidx.compose.animation.*
import androidx.compose.animation.core.tween
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier

/**
 * 列表项进入动画
 * 淡入 + 从下方滑入（延迟递增）
 */
@OptIn(ExperimentalAnimationApi::class)
fun <T> slideInVerticallyWithFade(
    item: T,
    delayMillis: Int = 0
): EnterTransition {
    return slideInVertically(
        initialOffsetY = { it / 2 },
        animationSpec = tween(
            durationMillis = 300,
            delayMillis = delayMillis
        )
    ) + fadeIn(
        animationSpec = tween(
            durationMillis = 300,
            delayMillis = delayMillis
        )
    )
}

/**
 * 列表项退出动画
 * 淡出 + 缩小（200ms）
 */
@OptIn(ExperimentalAnimationApi::class)
fun <T> slideOutVerticallyWithFade(
    item: T
): ExitTransition {
    return slideOutVertically(
        targetOffsetY = { it / 2 },
        animationSpec = tween(200)
    ) + fadeOut(animationSpec = tween(200)) + scaleOut(
        targetScale = 0.8f,
        animationSpec = tween(200)
    )
}

