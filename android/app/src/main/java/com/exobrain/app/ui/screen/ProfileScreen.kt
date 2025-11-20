package com.exobrain.app.ui.screen

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.exobrain.app.ui.component.StyledCard
import com.exobrain.app.ui.component.StyledPrimaryButton

/**
 * 我的页面（个人中心）
 */
@Composable
fun ProfileScreen(
    onNavigateToSettings: () -> Unit = {},
    onNavigateToAnalytics: () -> Unit = {},
    onNavigateToHabits: () -> Unit = {},
    onNavigateToReview: () -> Unit = {},
    onNavigateToKnowledgeCenter: () -> Unit = {},
    onNavigateToGraph: () -> Unit = {},
    onNavigateToPeople: () -> Unit = {},
    onNavigateToPromises: () -> Unit = {},
    onNavigateToTimeline: () -> Unit = {},
    onNavigateToImageRecognize: () -> Unit = {},
    onNavigateToEditProfile: () -> Unit = {},
    onNavigateToAbout: () -> Unit = {},
    onLogout: () -> Unit = {},
    userViewModel: com.exobrain.app.ui.viewmodel.UserViewModel = remember { 
        com.exobrain.app.ui.viewmodel.UserViewModel() 
    }
) {
    val user by userViewModel.user.collectAsState()
    val uiState by userViewModel.uiState.collectAsState()
    
    LaunchedEffect(Unit) {
        userViewModel.loadUserProfile()
    }
    LazyColumn(
        modifier = Modifier.fillMaxSize(),
        contentPadding = PaddingValues(16.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp)
    ) {
        // 用户信息卡片
        item {
            ProfileHeaderCard(
                username = user?.username ?: "用户",
                email = user?.email ?: "user@example.com",
                onEditClick = onNavigateToEditProfile
            )
        }

        // 核心功能
        item {
            SectionTitle("核心功能")
        }
        item {
            ProfileMenuItem(
                icon = Icons.Default.BarChart,
                title = "数据分析",
                onClick = onNavigateToAnalytics
            )
        }
        item {
            ProfileMenuItem(
                icon = Icons.Default.Analytics,
                title = "使用习惯",
                onClick = onNavigateToHabits
            )
        }
        item {
            ProfileMenuItem(
                icon = Icons.Default.School,
                title = "智能复习",
                onClick = onNavigateToReview
            )
        }
        item {
            ProfileMenuItem(
                icon = Icons.Default.MenuBook,
                title = "知识中心",
                onClick = onNavigateToKnowledgeCenter
            )
        }
        item {
            ProfileMenuItem(
                icon = Icons.Default.AccountTree,
                title = "知识图谱",
                onClick = onNavigateToGraph
            )
        }

        // 其他功能
        item {
            SectionTitle("其他功能")
        }
        item {
            ProfileMenuItem(
                icon = Icons.Default.Person,
                title = "联系人",
                onClick = onNavigateToPeople
            )
        }
        item {
            ProfileMenuItem(
                icon = Icons.Default.EventNote,
                title = "承诺总览",
                onClick = onNavigateToPromises
            )
        }
        item {
            ProfileMenuItem(
                icon = Icons.Default.DateRange,
                title = "时间线",
                onClick = onNavigateToTimeline
            )
        }
        item {
            ProfileMenuItem(
                icon = Icons.Default.CameraAlt,
                title = "图片识别",
                onClick = onNavigateToImageRecognize
            )
        }

        // 设置
        item {
            SectionTitle("设置")
        }
        item {
            ProfileMenuItem(
                icon = Icons.Default.Settings,
                title = "设置",
                onClick = onNavigateToSettings
            )
        }
        item {
            ProfileMenuItem(
                icon = Icons.Default.Info,
                title = "关于",
                onClick = onNavigateToAbout
            )
        }

        // 退出登录
        item {
            Spacer(modifier = Modifier.height(8.dp))
            Button(
                onClick = onLogout,
                modifier = Modifier.fillMaxWidth(),
                colors = ButtonDefaults.buttonColors(
                    containerColor = MaterialTheme.colorScheme.error
                ),
                shape = RoundedCornerShape(12.dp)
            ) {
                Icon(
                    imageVector = Icons.Default.ExitToApp,
                    contentDescription = com.exobrain.app.ui.component.AccessibilityHelper.LOGOUT,
                    modifier = Modifier.size(20.dp)
                )
                Spacer(modifier = Modifier.width(8.dp))
                Text("退出登录")
            }
        }
    }
}

@Composable
private fun ProfileHeaderCard(
    username: String,
    email: String,
    onEditClick: () -> Unit
) {
    StyledCard(
        modifier = Modifier.fillMaxWidth()
    ) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            // 头像
            Surface(
                modifier = Modifier.size(64.dp),
                shape = CircleShape,
                color = MaterialTheme.colorScheme.primary
            ) {
                Box(
                    modifier = Modifier.fillMaxSize(),
                    contentAlignment = Alignment.Center
                ) {
                    Text(
                        text = username.take(1).uppercase(),
                        fontSize = 24.sp,
                        fontWeight = FontWeight.Bold,
                        color = MaterialTheme.colorScheme.onPrimary
                    )
                }
            }

            // 用户信息
            Column(
                modifier = Modifier.weight(1f),
                verticalArrangement = Arrangement.spacedBy(4.dp)
            ) {
                Text(
                    text = username,
                    fontSize = 20.sp,
                    fontWeight = FontWeight.Bold,
                    color = MaterialTheme.colorScheme.onSurface
                )
                Text(
                    text = email,
                    fontSize = 14.sp,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }

            // 编辑按钮
            IconButton(onClick = onEditClick) {
                Icon(
                    imageVector = Icons.Default.Edit,
                    contentDescription = "编辑资料",
                    tint = MaterialTheme.colorScheme.primary
                )
            }
        }
    }
}

@Composable
private fun SectionTitle(title: String) {
    Text(
        text = title,
        fontSize = 14.sp,
        fontWeight = FontWeight.Bold,
        color = MaterialTheme.colorScheme.onSurfaceVariant,
        modifier = Modifier.padding(horizontal = 4.dp, vertical = 8.dp)
    )
}

@Composable
private fun ProfileMenuItem(
    icon: androidx.compose.ui.graphics.vector.ImageVector,
    title: String,
    onClick: () -> Unit
) {
    StyledCard(
        onClick = onClick,
        modifier = Modifier.fillMaxWidth()
    ) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            Icon(
                imageVector = icon,
                contentDescription = title,
                tint = MaterialTheme.colorScheme.primary,
                modifier = Modifier.size(24.dp)
            )
            Text(
                text = title,
                fontSize = 16.sp,
                modifier = Modifier.weight(1f)
            )
            Icon(
                imageVector = Icons.Default.ChevronRight,
                contentDescription = com.exobrain.app.ui.component.AccessibilityHelper.MORE,
                tint = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.size(20.dp)
            )
        }
    }
}

