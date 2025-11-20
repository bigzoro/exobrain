package com.exobrain.app.ui.screen.map

import android.Manifest
import android.content.Context
import android.location.LocationManager
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.model.Place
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
fun PlaceSearchPanel(
    mapViewModel: MapViewModel
) {
    val context = LocalContext.current
    val uiState by mapViewModel.uiState.collectAsState()
    val places by mapViewModel.places.collectAsState()
    
    var keyword by remember { mutableStateOf("") }
    var lat by remember { mutableStateOf("") }
    var lon by remember { mutableStateOf("") }
    var radius by remember { mutableStateOf("1000") }
    
    val locationPermissionsState = rememberMultiplePermissionsState(
        permissions = listOf(
            Manifest.permission.ACCESS_FINE_LOCATION,
            Manifest.permission.ACCESS_COARSE_LOCATION
        )
    )
    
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
                    text = "地点搜索",
                    style = MaterialTheme.typography.titleMedium
                )
                
                StyledOutlinedTextField(
                    value = keyword,
                    onValueChange = { keyword = it },
                    modifier = Modifier.fillMaxWidth(),
                    placeholder = { Text("例如：餐厅、银行、医院") },
                    label = { Text("搜索关键词") },
                    singleLine = true
                )
                
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    StyledOutlinedTextField(
                        value = lat,
                        onValueChange = { lat = it },
                        modifier = Modifier.weight(1f),
                        placeholder = { Text("纬度（可选）") },
                        label = { Text("纬度") },
                        singleLine = true
                    )
                    StyledOutlinedTextField(
                        value = lon,
                        onValueChange = { lon = it },
                        modifier = Modifier.weight(1f),
                        placeholder = { Text("经度（可选）") },
                        label = { Text("经度") },
                        singleLine = true
                    )
                }
                
                StyledOutlinedTextField(
                    value = radius,
                    onValueChange = { radius = it },
                    modifier = Modifier.fillMaxWidth(),
                    placeholder = { Text("默认：1000") },
                    label = { Text("搜索半径（米）") },
                    singleLine = true
                )
                
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    StyledPrimaryButton(
                        onClick = {
                            if (keyword.isNotBlank()) {
                                mapViewModel.searchPlace(
                                    keyword = keyword,
                                    lat = lat.toDoubleOrNull(),
                                    lon = lon.toDoubleOrNull(),
                                    radius = radius.toIntOrNull()
                                )
                            }
                        },
                        enabled = keyword.isNotBlank() && uiState !is MapUiState.Loading,
                        modifier = Modifier.weight(1f)
                    ) {
                        if (uiState is MapUiState.Loading) {
                            CircularProgressIndicator(
                                modifier = Modifier.size(16.dp),
                                strokeWidth = 2.dp
                            )
                            Spacer(modifier = Modifier.width(8.dp))
                        }
                        Text("搜索")
                    }
                    
                    if (locationPermissionsState.allPermissionsGranted) {
                        TextButton(
                            onClick = {
                                val location = getCurrentLocation(context)
                                if (location != null) {
                                    lat = location.first.toString()
                                    lon = location.second.toString()
                                }
                            }
                        ) {
                            Icon(Icons.Default.LocationOn, contentDescription = null)
                            Spacer(modifier = Modifier.width(4.dp))
                            Text("使用当前位置")
                        }
                    }
                }
            }
        }
        
        // 搜索结果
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
                if (places.isEmpty()) {
                    EmptyState(
                        message = "未找到相关地点",
                        modifier = Modifier.weight(1f)
                    )
                } else {
                    Column(
                        modifier = Modifier.weight(1f),
                        verticalArrangement = Arrangement.spacedBy(8.dp)
                    ) {
                        Text(
                            text = "搜索结果（${places.size} 个）",
                            style = MaterialTheme.typography.titleMedium
                        )
                        
                        LazyColumn(
                            verticalArrangement = Arrangement.spacedBy(8.dp)
                        ) {
                            items(places, key = { it.id ?: "${it.lat}:${it.lon}" }) { place ->
                                PlaceItem(place = place)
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
private fun PlaceItem(place: Place) {
    StyledCard(
        modifier = Modifier.fillMaxWidth()
    ) {
        Column(
            verticalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    text = place.name,
                    style = MaterialTheme.typography.titleSmall
                )
                if (place.distance != null) {
                    Text(
                        text = formatDistance(place.distance),
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.primary
                    )
                }
            }
            
            if (place.address != null) {
                Text(
                    text = "地址：${place.address}",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
            
            if (place.type != null) {
                Text(
                    text = "类型：${place.type}",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
            
            // Place 模型不包含 phone 字段，已移除
            
            Text(
                text = "坐标：${String.format("%.6f", place.lat)}, ${String.format("%.6f", place.lon)}",
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )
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

