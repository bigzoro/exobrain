package com.exobrain.app.ui.screen.map

import android.Manifest
import android.content.Context
import android.location.LocationManager
import androidx.compose.foundation.layout.*
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.ErrorState
import com.exobrain.app.ui.component.LoadingState
import com.exobrain.app.ui.component.StyledCard
import com.exobrain.app.ui.component.StyledOutlinedTextField
import com.exobrain.app.ui.component.StyledPrimaryButton
import com.exobrain.app.ui.viewmodel.MapViewModel
import com.exobrain.app.ui.viewmodel.MapUiState
import com.google.accompanist.permissions.ExperimentalPermissionsApi
import com.google.accompanist.permissions.rememberMultiplePermissionsState

@OptIn(ExperimentalPermissionsApi::class)
@Composable
fun GeocodePanel(
    mapViewModel: MapViewModel
) {
    val context = LocalContext.current
    val uiState by mapViewModel.uiState.collectAsState()
    val reverseResult by mapViewModel.reverseGeocodeResult.collectAsState()
    val forwardResult by mapViewModel.forwardGeocodeResult.collectAsState()
    
    var reverseLat by remember { mutableStateOf("") }
    var reverseLon by remember { mutableStateOf("") }
    var forwardAddress by remember { mutableStateOf("") }
    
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
        // 逆地理编码（经纬度 → 地址）
        StyledCard(
            modifier = Modifier.fillMaxWidth()
        ) {
            Column(
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                Text(
                    text = "逆地理编码（经纬度 → 地址）",
                    style = MaterialTheme.typography.titleMedium
                )
                
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    StyledOutlinedTextField(
                        value = reverseLat,
                        onValueChange = { reverseLat = it },
                        modifier = Modifier.weight(1f),
                        placeholder = { Text("纬度，例如：39.908823") },
                        label = { Text("纬度") },
                        singleLine = true
                    )
                    StyledOutlinedTextField(
                        value = reverseLon,
                        onValueChange = { reverseLon = it },
                        modifier = Modifier.weight(1f),
                        placeholder = { Text("经度，例如：116.397470") },
                        label = { Text("经度") },
                        singleLine = true
                    )
                }
                
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    StyledPrimaryButton(
                        onClick = {
                            val lat = reverseLat.toDoubleOrNull()
                            val lon = reverseLon.toDoubleOrNull()
                            if (lat != null && lon != null) {
                                mapViewModel.geocode(lat, lon)
                            }
                        },
                        enabled = reverseLat.isNotBlank() && reverseLon.isNotBlank() 
                                && uiState !is MapUiState.Loading,
                        modifier = Modifier.weight(1f)
                    ) {
                        if (uiState is MapUiState.Loading) {
                            CircularProgressIndicator(
                                modifier = Modifier.size(16.dp),
                                strokeWidth = 2.dp
                            )
                            Spacer(modifier = Modifier.width(8.dp))
                        }
                        Text("查询地址")
                    }
                    
                    if (locationPermissionsState.allPermissionsGranted) {
                        TextButton(
                            onClick = {
                                val location = getCurrentLocation(context)
                                if (location != null) {
                                    reverseLat = location.first.toString()
                                    reverseLon = location.second.toString()
                                    mapViewModel.geocode(location.first, location.second)
                                }
                            }
                        ) {
                            Icon(Icons.Default.LocationOn, contentDescription = null)
                            Spacer(modifier = Modifier.width(4.dp))
                            Text("使用当前位置")
                        }
                    }
                }
                
                if (reverseResult != null) {
                    Divider()
                    Column(
                        verticalArrangement = Arrangement.spacedBy(8.dp)
                    ) {
                        Text(
                            text = "查询结果",
                            style = MaterialTheme.typography.titleSmall
                        )
                        ResultItem("完整地址", reverseResult?.address ?: "-")
                        reverseResult?.components?.let { components ->
                            ResultItem("省份", components["province"] ?: "-")
                            ResultItem("城市", components["city"] ?: "-")
                            ResultItem("区县", components["district"] ?: "-")
                            ResultItem("街道", components["street"] ?: "-")
                            ResultItem("门牌号", components["street_number"] ?: components["streetNumber"] ?: "-")
                        }
                    }
                }
            }
        }
        
        // 地理编码（地址 → 经纬度）
        StyledCard(
            modifier = Modifier.fillMaxWidth()
        ) {
            Column(
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                Text(
                    text = "地理编码（地址 → 经纬度）",
                    style = MaterialTheme.typography.titleMedium
                )
                
                StyledOutlinedTextField(
                    value = forwardAddress,
                    onValueChange = { forwardAddress = it },
                    modifier = Modifier.fillMaxWidth(),
                    placeholder = { Text("例如：北京市天安门") },
                    label = { Text("地址") },
                    singleLine = true
                )
                
                StyledPrimaryButton(
                    onClick = {
                        if (forwardAddress.isNotBlank()) {
                            mapViewModel.forwardGeocode(forwardAddress)
                        }
                    },
                    enabled = forwardAddress.isNotBlank() && uiState !is MapUiState.Loading,
                    modifier = Modifier.fillMaxWidth()
                ) {
                    if (uiState is MapUiState.Loading) {
                        CircularProgressIndicator(
                            modifier = Modifier.size(16.dp),
                            strokeWidth = 2.dp
                        )
                        Spacer(modifier = Modifier.width(8.dp))
                    }
                    Text("查询坐标")
                }
                
                forwardResult?.let { result ->
                    Divider()
                    Column(
                        verticalArrangement = Arrangement.spacedBy(8.dp)
                    ) {
                        Text(
                            text = "查询结果",
                            style = MaterialTheme.typography.titleSmall
                        )
                        ResultItem("纬度", String.format("%.6f", result.lat))
                        ResultItem("经度", String.format("%.6f", result.lon))
                        result.address?.let { address ->
                            ResultItem("地址", address)
                        }
                    }
                }
            }
        }
        
        // 错误提示
        if (uiState is MapUiState.Error) {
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
    }
}

@Composable
private fun ResultItem(label: String, value: String) {
    Row(
        modifier = Modifier.fillMaxWidth(),
        horizontalArrangement = Arrangement.SpaceBetween
    ) {
        Text(
            text = "$label：",
            style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant
        )
        Text(
            text = value,
            style = MaterialTheme.typography.bodyMedium,
            modifier = Modifier
                .weight(1f)
                .padding(start = 8.dp)
        )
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

