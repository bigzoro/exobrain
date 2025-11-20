package com.exobrain.app.ui.screen.map

import android.Manifest
import android.content.Context
import android.location.LocationManager
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.model.RouteStep
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.StyledCard
import com.exobrain.app.ui.component.StyledOutlinedTextField
import com.exobrain.app.ui.component.StyledPrimaryButton
import com.exobrain.app.ui.viewmodel.MapViewModel
import com.exobrain.app.ui.viewmodel.MapUiState
import com.google.accompanist.permissions.ExperimentalPermissionsApi
import com.google.accompanist.permissions.rememberMultiplePermissionsState

@OptIn(ExperimentalPermissionsApi::class)
@Composable
fun RoutePlanningPanel(
    mapViewModel: MapViewModel
) {
    val context = LocalContext.current
    val uiState by mapViewModel.uiState.collectAsState()
    val route by mapViewModel.route.collectAsState()
    
    var originLat by remember { mutableStateOf("") }
    var originLon by remember { mutableStateOf("") }
    var destLat by remember { mutableStateOf("") }
    var destLon by remember { mutableStateOf("") }
    var mode by remember { mutableStateOf("driving") }
    
    val locationPermissionsState = rememberMultiplePermissionsState(
        permissions = listOf(
            Manifest.permission.ACCESS_FINE_LOCATION,
            Manifest.permission.ACCESS_COARSE_LOCATION
        )
    )
    
    val isFormValid = originLat.toDoubleOrNull() != null 
            && originLon.toDoubleOrNull() != null 
            && destLat.toDoubleOrNull() != null 
            && destLon.toDoubleOrNull() != null
    
    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp)
    ) {
        StyledCard(
            modifier = Modifier.fillMaxWidth()
        ) {
            Column(
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                Text(
                    text = "路线规划",
                    style = MaterialTheme.typography.titleMedium
                )
                
                Text(
                    text = "起点",
                    style = MaterialTheme.typography.titleSmall
                )
                
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    StyledOutlinedTextField(
                        value = originLat,
                        onValueChange = { originLat = it },
                        modifier = Modifier.weight(1f),
                        placeholder = { Text("纬度，例如：39.908823") },
                        label = { Text("起点纬度") },
                        singleLine = true
                    )
                    StyledOutlinedTextField(
                        value = originLon,
                        onValueChange = { originLon = it },
                        modifier = Modifier.weight(1f),
                        placeholder = { Text("经度，例如：116.397470") },
                        label = { Text("起点经度") },
                        singleLine = true
                    )
                }
                
                Text(
                    text = "终点",
                    style = MaterialTheme.typography.titleSmall
                )
                
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    StyledOutlinedTextField(
                        value = destLat,
                        onValueChange = { destLat = it },
                        modifier = Modifier.weight(1f),
                        placeholder = { Text("纬度，例如：39.904211") },
                        label = { Text("终点纬度") },
                        singleLine = true
                    )
                    StyledOutlinedTextField(
                        value = destLon,
                        onValueChange = { destLon = it },
                        modifier = Modifier.weight(1f),
                        placeholder = { Text("经度，例如：116.407526") },
                        label = { Text("终点经度") },
                        singleLine = true
                    )
                }
                
                var modeExpanded by remember { mutableStateOf(false) }
                ExposedDropdownMenuBox(
                    expanded = modeExpanded,
                    onExpandedChange = { modeExpanded = !modeExpanded },
                    modifier = Modifier.fillMaxWidth()
                ) {
                    OutlinedTextField(
                        value = when (mode) {
                            "driving" -> "驾车"
                            "walking" -> "步行"
                            "transit" -> "公交"
                            "riding" -> "骑行"
                            else -> mode
                        },
                        onValueChange = {},
                        readOnly = true,
                        label = { Text("出行方式") },
                        trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(expanded = modeExpanded) },
                        modifier = Modifier.menuAnchor().fillMaxWidth(),
                        shape = androidx.compose.foundation.shape.RoundedCornerShape(12.dp),
                        colors = androidx.compose.material3.OutlinedTextFieldDefaults.colors(
                            focusedBorderColor = MaterialTheme.colorScheme.primary,
                            unfocusedBorderColor = MaterialTheme.colorScheme.onSurfaceVariant.copy(alpha = 0.5f)
                        )
                    )
                    ExposedDropdownMenu(
                        expanded = modeExpanded,
                        onDismissRequest = { modeExpanded = false }
                    ) {
                        listOf("driving", "walking", "transit", "riding").forEach { m ->
                            DropdownMenuItem(
                                text = {
                                    Text(
                                        when (m) {
                                            "driving" -> "驾车"
                                            "walking" -> "步行"
                                            "transit" -> "公交"
                                            "riding" -> "骑行"
                                            else -> m
                                        }
                                    )
                                },
                                onClick = {
                                    mode = m
                                    modeExpanded = false
                                }
                            )
                        }
                    }
                }
                
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    StyledPrimaryButton(
                        onClick = {
                            val olat = originLat.toDoubleOrNull()
                            val olon = originLon.toDoubleOrNull()
                            val dlat = destLat.toDoubleOrNull()
                            val dlon = destLon.toDoubleOrNull()
                            if (olat != null && olon != null && dlat != null && dlon != null) {
                                mapViewModel.routePlanning(olat, olon, dlat, dlon, mode)
                            }
                        },
                        enabled = isFormValid && uiState !is MapUiState.Loading,
                        modifier = Modifier.weight(1f)
                    ) {
                        if (uiState is MapUiState.Loading) {
                            CircularProgressIndicator(
                                modifier = Modifier.size(16.dp),
                                strokeWidth = 2.dp
                            )
                            Spacer(modifier = Modifier.width(8.dp))
                        }
                        Text("规划路线")
                    }
                    
                    if (locationPermissionsState.allPermissionsGranted) {
                        TextButton(
                            onClick = {
                                val location = getCurrentLocation(context)
                                if (location != null) {
                                    originLat = location.first.toString()
                                    originLon = location.second.toString()
                                }
                            }
                        ) {
                            Icon(Icons.Default.LocationOn, contentDescription = null)
                            Spacer(modifier = Modifier.width(4.dp))
                            Text("使用当前位置作为起点")
                        }
                    }
                }
            }
        }
        
        // 路线结果
        when (uiState) {
            is MapUiState.Loading -> {
                Box(
                    modifier = Modifier
                        .fillMaxWidth()
                        .weight(1f),
                    contentAlignment = Alignment.Center
                ) {
                    CircularProgressIndicator()
                }
            }
            is MapUiState.Error -> {
                Card(
                    modifier = Modifier.fillMaxWidth(),
                    colors = CardDefaults.cardColors(
                        containerColor = MaterialTheme.colorScheme.errorContainer
                    )
                ) {
                    Text(
                        text = (uiState as MapUiState.Error).message,
                        modifier = Modifier.padding(16.dp),
                        color = MaterialTheme.colorScheme.onErrorContainer
                    )
                }
            }
            is MapUiState.Success -> {
                route?.let { routeData ->
                    Column(
                        modifier = Modifier
                            .weight(1f)
                            .verticalScroll(rememberScrollState()),
                        verticalArrangement = Arrangement.spacedBy(12.dp)
                    ) {
                        StyledCard(
                            modifier = Modifier.fillMaxWidth()
                        ) {
                            Column(
                                verticalArrangement = Arrangement.spacedBy(12.dp)
                            ) {
                                Text(
                                    text = "路线信息",
                                    style = MaterialTheme.typography.titleMedium
                                )
                                
                                Row(
                                    modifier = Modifier.fillMaxWidth(),
                                    horizontalArrangement = Arrangement.SpaceBetween
                                ) {
                                    Column {
                                        Text(
                                            text = "距离",
                                            style = MaterialTheme.typography.bodySmall,
                                            color = MaterialTheme.colorScheme.onSurfaceVariant
                                        )
                                        Text(
                                            text = formatDistance(routeData.distance),
                                            style = MaterialTheme.typography.titleMedium
                                        )
                                    }
                                    Column {
                                        Text(
                                            text = "预计时间",
                                            style = MaterialTheme.typography.bodySmall,
                                            color = MaterialTheme.colorScheme.onSurfaceVariant
                                        )
                                        Text(
                                            text = formatDuration(routeData.duration),
                                            style = MaterialTheme.typography.titleMedium
                                        )
                                    }
                                    Column {
                                        Text(
                                            text = "出行方式",
                                            style = MaterialTheme.typography.bodySmall,
                                            color = MaterialTheme.colorScheme.onSurfaceVariant
                                        )
                                        Text(
                                            text = "步行", // RouteResult 不包含 mode 字段，使用默认值或从其他地方获取
                                            style = MaterialTheme.typography.titleMedium
                                        )
                                    }
                                }
                            }
                        }
                        
                        routeData.steps?.let { steps ->
                            if (steps.isNotEmpty()) {
                                StyledCard(
                                    modifier = Modifier.fillMaxWidth()
                                ) {
                                    Column(
                                        verticalArrangement = Arrangement.spacedBy(12.dp)
                                    ) {
                                        Text(
                                            text = "路线步骤",
                                            style = MaterialTheme.typography.titleMedium
                                        )
                                        
                                        steps.forEachIndexed { index, step ->
                                            RouteStepItem(
                                                stepNumber = index + 1,
                                                step = step
                                            )
                                            if (index < steps.size - 1) {
                                                Divider()
                                            }
                                        }
                                    }
                                }
                            }
                        }
                    }
                }
            }
            else -> {}
        }
    }
}

@Composable
private fun RouteStepItem(stepNumber: Int, step: RouteStep) {
    Row(
        modifier = Modifier.fillMaxWidth(),
        horizontalArrangement = Arrangement.spacedBy(12.dp),
        verticalAlignment = Alignment.Top
    ) {
        Surface(
            shape = MaterialTheme.shapes.small,
            color = MaterialTheme.colorScheme.primary,
            modifier = Modifier.size(24.dp)
        ) {
            Box(
                contentAlignment = Alignment.Center,
                modifier = Modifier.fillMaxSize()
            ) {
                Text(
                    text = stepNumber.toString(),
                    style = MaterialTheme.typography.labelSmall,
                    color = MaterialTheme.colorScheme.onPrimary
                )
            }
        }
        
        Column(
            modifier = Modifier.weight(1f),
            verticalArrangement = Arrangement.spacedBy(4.dp)
        ) {
            Text(
                text = step.instruction,
                style = MaterialTheme.typography.bodyMedium
            )
            if (step.distance != null || step.duration != null) {
                Row(
                    horizontalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    if (step.distance != null) {
                        Text(
                            text = formatDistance(step.distance),
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant
                        )
                    }
                    if (step.duration != null) {
                        Text(
                            text = "· ${formatDuration(step.duration)}",
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant
                        )
                    }
                }
            }
        }
    }
}

private fun formatDistance(meters: Double): String {
    return if (meters < 1000) {
        "${meters.toInt()} 米"
    } else {
        "${String.format("%.1f", meters / 1000)} 公里"
    }
}

private fun formatDuration(seconds: Int): String {
    return if (seconds < 60) {
        "${seconds} 秒"
    } else {
        val minutes = seconds / 60
        if (minutes < 60) {
            "${minutes} 分钟"
        } else {
            val hours = minutes / 60
            val mins = minutes % 60
            if (mins > 0) {
                "${hours} 小时 ${mins} 分钟"
            } else {
                "${hours} 小时"
            }
        }
    }
}

private fun formatMode(mode: String): String {
    return when (mode) {
        "driving" -> "驾车"
        "walking" -> "步行"
        "transit" -> "公交"
        "riding" -> "骑行"
        else -> mode
    }
}

private fun getCurrentLocation(context: Context): Pair<Double, Double>? {
    try {
        val locationManager = context.getSystemService(Context.LOCATION_SERVICE) as LocationManager
        val location = locationManager.getLastKnownLocation(LocationManager.GPS_PROVIDER)
            ?: locationManager.getLastKnownLocation(LocationManager.NETWORK_PROVIDER)
        return location?.let { Pair(it.latitude, it.longitude) }
    } catch (e: Exception) {
        return null
    }
}

