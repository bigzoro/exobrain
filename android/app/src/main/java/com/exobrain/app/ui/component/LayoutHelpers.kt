package com.exobrain.app.ui.component

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.Dp
import com.exobrain.app.ui.design.DesignSystem

/**
 * 统一的布局辅助组件
 * 提供标准的屏幕布局和间距处理
 */

/**
 * 标准屏幕内容布局
 * 处理TopAppBar和BottomNavigationBar的间距
 */
@Composable
fun StandardScreenContent(
    modifier: Modifier = Modifier,
    contentPadding: PaddingValues = DesignSystem.ContentPadding.standard(),
    content: @Composable ColumnScope.() -> Unit
) {
    Column(
        modifier = modifier
            .fillMaxSize()
            .padding(contentPadding),
        verticalArrangement = Arrangement.spacedBy(DesignSystem.Spacing.MD)
    ) {
        content()
    }
}

/**
 * 标准列表内容布局
 * 用于LazyColumn等列表组件
 */
@Composable
fun StandardListContent(
    modifier: Modifier = Modifier,
    itemSpacing: Dp = DesignSystem.ListSpacing.item,
    contentPadding: PaddingValues = DesignSystem.ContentPadding.standard(),
    content: LazyListScope.() -> Unit
) {
    LazyColumn(
        modifier = modifier.fillMaxSize(),
        contentPadding = contentPadding,
        verticalArrangement = Arrangement.spacedBy(itemSpacing),
        content = content
    )
}

