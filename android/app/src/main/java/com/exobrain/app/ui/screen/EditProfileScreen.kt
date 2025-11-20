package com.exobrain.app.ui.screen

import androidx.compose.foundation.layout.*
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material.icons.filled.Save
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.exobrain.app.ui.component.StyledCard
import com.exobrain.app.ui.component.StyledOutlinedTextField
import com.exobrain.app.ui.component.StyledTopAppBarDefaults
import com.exobrain.app.ui.component.rememberShowSuccess
import com.exobrain.app.ui.component.rememberShowError
import com.exobrain.app.ui.component.rememberSnackbarHostState
import com.exobrain.app.ui.component.SnackbarHostComponent

@Composable
fun EditProfileScreen(
    onNavigateBack: () -> Unit,
    userViewModel: com.exobrain.app.ui.viewmodel.UserViewModel = remember { 
        com.exobrain.app.ui.viewmodel.UserViewModel() 
    }
) {
    val currentUser by userViewModel.user.collectAsState()
    val uiState by userViewModel.uiState.collectAsState()
    
    var username by remember { mutableStateOf(currentUser?.username ?: "") }
    var email by remember { mutableStateOf(currentUser?.email ?: "") }
    
    val snackbarHostState = rememberSnackbarHostState()
    val showSuccess = rememberShowSuccess(snackbarHostState)
    val showError = rememberShowError(snackbarHostState)
    
    // 当用户数据加载后更新表单
    LaunchedEffect(currentUser) {
        currentUser?.let {
            username = it.username
            email = it.email ?: ""
        }
    }
    
    // 加载用户资料
    LaunchedEffect(Unit) {
        if (currentUser == null) {
            userViewModel.loadUserProfile()
        }
    }
    
    // 处理保存结果
    LaunchedEffect(uiState) {
        when (val state = uiState) {
            is com.exobrain.app.ui.viewmodel.UserUiState.Success -> {
                showSuccess("资料已保存")
                onNavigateBack()
            }
            is com.exobrain.app.ui.viewmodel.UserUiState.Error -> {
                showError(state.message)
            }
            else -> { /* Loading or other states */ }
        }
    }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("编辑资料") },
                navigationIcon = {
                    IconButton(onClick = onNavigateBack) {
                        Icon(Icons.Default.ArrowBack, contentDescription = "返回")
                    }
                },
                colors = StyledTopAppBarDefaults.topAppBarColors
            )
        },
        snackbarHost = {
            SnackbarHostComponent(snackbarHostState = snackbarHostState)
        }
    ) { paddingValues ->
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(paddingValues)
                .padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            StyledCard(modifier = Modifier.fillMaxWidth()) {
                Column(
                    verticalArrangement = Arrangement.spacedBy(16.dp)
                ) {
                    StyledOutlinedTextField(
                        value = username,
                        onValueChange = { username = it },
                        label = { Text("用户名") },
                        singleLine = true,
                        modifier = Modifier.fillMaxWidth()
                    )
                    
                    StyledOutlinedTextField(
                        value = email,
                        onValueChange = { email = it },
                        label = { Text("邮箱") },
                        singleLine = true,
                        modifier = Modifier.fillMaxWidth()
                    )
                }
            }
            
            Spacer(modifier = Modifier.weight(1f))
            
            Button(
                onClick = {
                    if (username.isBlank()) {
                        showError("用户名不能为空")
                        return@Button
                    }
                    if (email.isBlank() || !android.util.Patterns.EMAIL_ADDRESS.matcher(email).matches()) {
                        showError("请输入有效的邮箱地址")
                        return@Button
                    }
                    
                    userViewModel.updateUserProfile(
                        username = username.takeIf { it.isNotBlank() },
                        email = email.takeIf { it.isNotBlank() }
                    )
                },
                modifier = Modifier.fillMaxWidth(),
                enabled = uiState !is com.exobrain.app.ui.viewmodel.UserUiState.Loading 
                        && username.isNotBlank() && email.isNotBlank()
            ) {
                if (uiState is com.exobrain.app.ui.viewmodel.UserUiState.Loading) {
                    CircularProgressIndicator(
                        modifier = Modifier.size(20.dp),
                        color = MaterialTheme.colorScheme.onPrimary
                    )
                } else {
                    Icon(Icons.Default.Save, contentDescription = com.exobrain.app.ui.component.AccessibilityHelper.SAVE)
                }
                Spacer(modifier = Modifier.width(8.dp))
                Text(if (uiState is com.exobrain.app.ui.viewmodel.UserUiState.Loading) "保存中..." else "保存")
            }
        }
    }
}

