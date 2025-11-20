package com.exobrain.app.ui.theme

import android.app.Activity
import android.os.Build
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Typography
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.dynamicDarkColorScheme
import androidx.compose.material3.dynamicLightColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.SideEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.toArgb
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.sp
import androidx.core.view.WindowCompat
import com.exobrain.app.data.local.ThemePreferenceManager

// 优化的深色主题颜色方案
private val DarkColorScheme = darkColorScheme(
    primary = Color(0xFF6AA1FF), // 蓝色 - 科技感
    onPrimary = Color(0xFFFFFFFF),
    primaryContainer = Color(0xFF1E3A5F),
    onPrimaryContainer = Color(0xFFD0E4FF),
    
    secondary = Color(0xFF47D18C), // 绿色 - 活力感
    onSecondary = Color(0xFFFFFFFF),
    secondaryContainer = Color(0xFF1B5E3A),
    onSecondaryContainer = Color(0xFFC8F5DC),
    
    tertiary = Color(0xFFFFC857), // 黄色 - 温暖感
    onTertiary = Color(0xFF1A1A00),
    tertiaryContainer = Color(0xFF5E4A00),
    onTertiaryContainer = Color(0xFFFFE088),
    
    error = Color(0xFFFF6B6B), // 红色 - 警示
    onError = Color(0xFFFFFFFF),
    errorContainer = Color(0xFF5F1F1F),
    onErrorContainer = Color(0xFFFFDAD6),
    
    background = Color(0xFF0C111B), // 深色模式Background
    onBackground = Color(0xFFE8EDF7), // 深色模式文字
    
    surface = Color(0xFF121724), // 深色模式Surface
    onSurface = Color(0xFFE8EDF7), // 深色模式文字
    surfaceVariant = Color(0xFF1A2130), // 深色模式SurfaceVariant
    onSurfaceVariant = Color(0xFF9AA4B2), // 深色模式次要文字
    
    outline = Color(0xFF3A4552),
    outlineVariant = Color(0xFF2A3542),
    
    scrim = Color(0xFF000000),
    inverseSurface = Color(0xFFE8EDF7),
    inverseOnSurface = Color(0xFF1A2130),
    inversePrimary = Color(0xFF4A7ACC)
)

// 优化的浅色主题颜色方案
private val LightColorScheme = lightColorScheme(
    primary = Color(0xFF6AA1FF), // 蓝色 - 科技感
    onPrimary = Color(0xFFFFFFFF),
    primaryContainer = Color(0xFFD0E4FF),
    onPrimaryContainer = Color(0xFF001F36),
    
    secondary = Color(0xFF47D18C), // 绿色 - 活力感
    onSecondary = Color(0xFFFFFFFF),
    secondaryContainer = Color(0xFFC8F5DC),
    onSecondaryContainer = Color(0xFF002110),
    
    tertiary = Color(0xFFFFC857), // 黄色 - 温暖感
    onTertiary = Color(0xFFFFFFFF),
    tertiaryContainer = Color(0xFFFFE088),
    onTertiaryContainer = Color(0xFF1A1500),
    
    error = Color(0xFFFF6B6B), // 红色 - 警示
    onError = Color(0xFFFFFFFF),
    errorContainer = Color(0xFFFFDAD6),
    onErrorContainer = Color(0xFF410002),
    
    background = Color(0xFFFAFBFC), // 浅色模式Background
    onBackground = Color(0xFF1A1A1A), // 浅色模式文字
    
    surface = Color(0xFFFFFFFF), // 浅色模式Surface
    onSurface = Color(0xFF1A1A1A), // 浅色模式文字
    surfaceVariant = Color(0xFFF5F7FA), // 浅色模式SurfaceVariant
    onSurfaceVariant = Color(0xFF666666), // 浅色模式次要文字
    
    outline = Color(0xFFB0B8C4),
    outlineVariant = Color(0xFFE0E4E8),
    
    scrim = Color(0xFF000000),
    inverseSurface = Color(0xFF2F3136),
    inverseOnSurface = Color(0xFFF5F7FA),
    inversePrimary = Color(0xFF9BC0FF)
)

// 优化的排版系统
private val ExobrainTypography = Typography(
    displayLarge = TextStyle(
        fontFamily = FontFamily.Default,
        fontWeight = FontWeight.Bold,
        fontSize = 57.sp,
        lineHeight = 64.sp,
        letterSpacing = (-0.25).sp
    ),
    displayMedium = TextStyle(
        fontFamily = FontFamily.Default,
        fontWeight = FontWeight.Bold,
        fontSize = 45.sp,
        lineHeight = 52.sp,
        letterSpacing = 0.sp
    ),
    displaySmall = TextStyle(
        fontFamily = FontFamily.Default,
        fontWeight = FontWeight.Bold,
        fontSize = 36.sp,
        lineHeight = 44.sp,
        letterSpacing = 0.sp
    ),
    headlineLarge = TextStyle(
        fontFamily = FontFamily.Default,
        fontWeight = FontWeight.Bold,
        fontSize = 32.sp,
        lineHeight = 40.sp,
        letterSpacing = 0.sp
    ),
    headlineMedium = TextStyle(
        fontFamily = FontFamily.Default,
        fontWeight = FontWeight.Bold,
        fontSize = 28.sp,
        lineHeight = 36.sp,
        letterSpacing = 0.sp
    ),
    headlineSmall = TextStyle(
        fontFamily = FontFamily.Default,
        fontWeight = FontWeight.SemiBold,
        fontSize = 24.sp,
        lineHeight = 32.sp,
        letterSpacing = 0.sp
    ),
    titleLarge = TextStyle(
        fontFamily = FontFamily.Default,
        fontWeight = FontWeight.SemiBold,
        fontSize = 22.sp,
        lineHeight = 28.sp,
        letterSpacing = 0.sp
    ),
    titleMedium = TextStyle(
        fontFamily = FontFamily.Default,
        fontWeight = FontWeight.SemiBold,
        fontSize = 16.sp,
        lineHeight = 24.sp,
        letterSpacing = 0.15.sp
    ),
    titleSmall = TextStyle(
        fontFamily = FontFamily.Default,
        fontWeight = FontWeight.Medium,
        fontSize = 14.sp,
        lineHeight = 20.sp,
        letterSpacing = 0.1.sp
    ),
    bodyLarge = TextStyle(
        fontFamily = FontFamily.Default,
        fontWeight = FontWeight.Normal,
        fontSize = 16.sp,
        lineHeight = 24.sp,
        letterSpacing = 0.5.sp
    ),
    bodyMedium = TextStyle(
        fontFamily = FontFamily.Default,
        fontWeight = FontWeight.Normal,
        fontSize = 14.sp,
        lineHeight = 20.sp,
        letterSpacing = 0.25.sp
    ),
    bodySmall = TextStyle(
        fontFamily = FontFamily.Default,
        fontWeight = FontWeight.Normal,
        fontSize = 12.sp,
        lineHeight = 16.sp,
        letterSpacing = 0.4.sp
    ),
    labelLarge = TextStyle(
        fontFamily = FontFamily.Default,
        fontWeight = FontWeight.Medium,
        fontSize = 14.sp,
        lineHeight = 20.sp,
        letterSpacing = 0.1.sp
    ),
    labelMedium = TextStyle(
        fontFamily = FontFamily.Default,
        fontWeight = FontWeight.Medium,
        fontSize = 12.sp,
        lineHeight = 16.sp,
        letterSpacing = 0.5.sp
    ),
    labelSmall = TextStyle(
        fontFamily = FontFamily.Default,
        fontWeight = FontWeight.Medium,
        fontSize = 11.sp,
        lineHeight = 16.sp,
        letterSpacing = 0.5.sp
    )
)

@Composable
fun ExobrainTheme(
    darkTheme: Boolean? = null,
    dynamicColor: Boolean = true,
    content: @Composable () -> Unit
) {
    val systemDarkTheme = isSystemInDarkTheme()
    
    // 简化：暂时禁用动态颜色和主题偏好检查，使用系统主题
    // 避免首次渲染时的 I/O 操作和复杂计算
    val actualDarkTheme = darkTheme ?: systemDarkTheme
    
    // 直接使用静态颜色方案，避免动态颜色计算的延迟
    val colorScheme = remember(actualDarkTheme) {
        if (actualDarkTheme) DarkColorScheme else LightColorScheme
    }
    
    // 立即设置状态栏，确保窗口正确初始化
    val view = LocalView.current
    if (!view.isInEditMode) {
        SideEffect {
            val window = (view.context as Activity).window
            window.statusBarColor = colorScheme.surface.toArgb()
            WindowCompat.getInsetsController(window, view).isAppearanceLightStatusBars = !actualDarkTheme
        }
    }

    MaterialTheme(
        colorScheme = colorScheme,
        typography = ExobrainTypography,
        content = content
    )
}

