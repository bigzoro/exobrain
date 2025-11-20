package com.exobrain.app.ui.design

import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.runtime.Composable
import androidx.compose.ui.unit.dp

/**
 * 统一的UI设计系统
 * 定义了应用中的标准间距、尺寸和布局规范
 */
object DesignSystem {
    // ========== 间距规范 ==========
    object Spacing {
        /** 最小间距 - 用于紧密相关的元素 */
        val XS = 4.dp
        
        /** 小间距 - 用于相关元素 */
        val SM = 8.dp
        
        /** 标准间距 - 用于普通元素 */
        val MD = 16.dp
        
        /** 大间距 - 用于分隔不同区块 */
        val LG = 24.dp
        
        /** 超大间距 - 用于分隔主要区块 */
        val XL = 32.dp
    }
    
    // ========== 内容边距规范 ==========
    object ContentPadding {
        /** 屏幕水平边距 - 标准内容 */
        val horizontal = 16.dp
        
        /** 屏幕水平边距 - 紧凑内容 */
        val horizontalCompact = 12.dp
        
        /** 屏幕顶部边距 - 紧贴TopAppBar */
        val top = 8.dp
        
        /** 屏幕顶部边距 - 标准间距 */
        val topStandard = 16.dp
        
        /** 屏幕底部边距 - 标准间距（考虑底部导航栏） */
        fun bottom(extraBottomPadding: androidx.compose.ui.unit.Dp = 0.dp): androidx.compose.ui.unit.Dp {
            // 底部导航栏高度64dp + 额外间距
            return 64.dp + 8.dp + extraBottomPadding
        }
        
        /** 标准内容边距 - 适用于LazyColumn等列表 */
        fun standard(extraBottom: androidx.compose.ui.unit.Dp = 0.dp) = PaddingValues(
            top = top,
            start = horizontal,
            end = horizontal,
            bottom = bottom(extraBottom)
        )
        
        /** 紧凑内容边距 */
        fun compact(extraBottom: androidx.compose.ui.unit.Dp = 0.dp) = PaddingValues(
            top = top,
            start = horizontalCompact,
            end = horizontalCompact,
            bottom = bottom(extraBottom)
        )
    }
    
    // ========== 列表间距规范 ==========
    object ListSpacing {
        /** 列表项之间的标准间距 */
        val item = 8.dp
        
        /** 列表项之间的宽松间距 */
        val itemLoose = 12.dp
        
        /** 列表项之间的紧凑间距 */
        val itemCompact = 4.dp
        
        /** 列表区块之间的间距 */
        val section = 20.dp
    }
    
    // ========== 卡片规范 ==========
    object Card {
        /** 卡片圆角 */
        val cornerRadius = 16.dp
        
        /** 卡片圆角 - 小卡片 */
        val cornerRadiusSmall = 12.dp
        
        /** 卡片默认阴影 */
        val elevation = 2.dp
        
        /** 卡片按下时的阴影 */
        val elevationPressed = 4.dp
        
        /** 卡片内边距 */
        val padding = 16.dp
        
        /** 卡片内边距 - 紧凑 */
        val paddingCompact = 12.dp
    }
    
    // ========== 按钮规范 ==========
    object Button {
        /** 按钮高度 - 标准 */
        val height = 48.dp
        
        /** 按钮高度 - 小 */
        val heightSmall = 40.dp
        
        /** 按钮圆角 */
        val cornerRadius = 12.dp
        
        /** 按钮水平内边距 */
        val paddingHorizontal = 24.dp
        
        /** 按钮垂直内边距 */
        val paddingVertical = 12.dp
    }
    
    // ========== TopAppBar规范 ==========
    object TopAppBar {
        /** TopAppBar高度 */
        val height = 64.dp
        
        /** TopAppBar下方间距 */
        val spacingBelow = 8.dp
    }
    
    // ========== BottomNavigationBar规范 ==========
    object BottomNavBar {
        /** 底部导航栏高度 */
        val height = 64.dp
        
        /** 底部导航栏上方间距 */
        val spacingAbove = 8.dp
        
        /** 底部导航栏内部padding */
        val paddingVertical = 12.dp
        val paddingHorizontal = 8.dp
    }
    
    // ========== 图标尺寸规范 ==========
    object IconSize {
        /** 小图标 */
        val small = 16.dp
        
        /** 标准图标 */
        val medium = 24.dp
        
        /** 大图标 */
        val large = 32.dp
        
        /** 超大图标 */
        val xlarge = 48.dp
    }
}

