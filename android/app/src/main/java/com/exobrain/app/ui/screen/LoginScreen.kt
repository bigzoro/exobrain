package com.exobrain.app.ui.screen

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.local.AuthTokenManager
import com.exobrain.app.data.repository.AuthRepository
import com.exobrain.app.ui.component.StyledCard
import com.exobrain.app.ui.component.StyledOutlinedTextField
import com.exobrain.app.ui.component.StyledPrimaryButton
import com.exobrain.app.ui.viewmodel.AuthViewModel

@Composable
fun LoginScreen(
    onLoginSuccess: () -> Unit,
    authViewModel: AuthViewModel? = null
) {
    val context = androidx.compose.ui.platform.LocalContext.current
    val viewModel = authViewModel ?: remember {
        val authTokenManager = AuthTokenManager.getInstance(context)
        val authRepository = AuthRepository(authTokenManager = authTokenManager)
        AuthViewModel(authRepository)
    }
    var username by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var email by remember { mutableStateOf("") }
    var isRegister by remember { mutableStateOf(false) }
    var errorMessage by remember { mutableStateOf<String?>(null) }
    
    val uiState by viewModel.uiState.collectAsState()
    val currentState = uiState // Fix smart cast issue
    
    LaunchedEffect(uiState) {
        when (currentState) {
            is com.exobrain.app.ui.viewmodel.AuthUiState.Authenticated -> {
                onLoginSuccess()
            }
            is com.exobrain.app.ui.viewmodel.AuthUiState.Error -> {
                errorMessage = currentState.message
            }
            else -> {}
        }
    }
    
    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(24.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center
    ) {
        // Logo和标题区域
        Column(
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(12.dp),
            modifier = Modifier.padding(bottom = 48.dp)
        ) {
            Text(
                text = "Exobrain",
                style = MaterialTheme.typography.displaySmall,
                color = MaterialTheme.colorScheme.primary,
                fontWeight = FontWeight.Bold
            )
            Text(
                text = "个人AI外脑",
                style = MaterialTheme.typography.bodyLarge,
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )
        }
        
        if (errorMessage != null) {
            Card(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(bottom = 16.dp),
                shape = RoundedCornerShape(12.dp),
                colors = CardDefaults.cardColors(
                    containerColor = MaterialTheme.colorScheme.errorContainer,
                    contentColor = MaterialTheme.colorScheme.onErrorContainer
                )
            ) {
                Text(
                    text = errorMessage!!,
                    color = MaterialTheme.colorScheme.onErrorContainer,
                    modifier = Modifier.padding(16.dp),
                    style = MaterialTheme.typography.bodyMedium
                )
            }
        }
        
        // 输入框区域
        Column(
            modifier = Modifier.fillMaxWidth(),
            verticalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            StyledOutlinedTextField(
                value = username,
                onValueChange = { username = it },
                label = { Text("用户名") },
                modifier = Modifier.fillMaxWidth(),
                singleLine = true
            )
            
            if (isRegister) {
                StyledOutlinedTextField(
                    value = email,
                    onValueChange = { email = it },
                    label = { Text("邮箱") },
                    modifier = Modifier.fillMaxWidth(),
                    singleLine = true
                )
            }
            
            StyledOutlinedTextField(
                value = password,
                onValueChange = { password = it },
                label = { Text("密码") },
                modifier = Modifier.fillMaxWidth(),
                singleLine = true,
                visualTransformation = PasswordVisualTransformation()
            )
        }
        
        Spacer(modifier = Modifier.height(32.dp))
        
        StyledPrimaryButton(
            onClick = {
                errorMessage = null
                if (isRegister) {
                    if (email.isBlank()) {
                        errorMessage = "请输入邮箱"
                        return@StyledPrimaryButton
                    }
                    viewModel.register(username, email, password)
                } else {
                    viewModel.login(username, password)
                }
            },
            modifier = Modifier.fillMaxWidth(),
            enabled = username.isNotBlank() && password.isNotBlank() && 
                     (!isRegister || email.isNotBlank())
        ) {
            if (uiState is com.exobrain.app.ui.viewmodel.AuthUiState.Loading) {
                CircularProgressIndicator(
                    modifier = Modifier.size(20.dp),
                    color = MaterialTheme.colorScheme.onPrimary
                )
            } else {
                Text(if (isRegister) "注册" else "登录")
            }
        }
        
        Spacer(modifier = Modifier.height(24.dp))
        
        TextButton(
            onClick = {
                isRegister = !isRegister
                errorMessage = null
            },
            modifier = Modifier.fillMaxWidth()
        ) {
            Text(
                text = if (isRegister) "已有账号？去登录" else "没有账号？去注册",
                color = MaterialTheme.colorScheme.primary
            )
        }
    }
}

