package com.exobrain.app.ui.component

import androidx.compose.foundation.layout.*
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material.icons.filled.PlayArrow
import androidx.compose.material.icons.filled.Stop
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import android.Manifest
import android.content.pm.PackageManager
import android.location.Location
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.core.content.ContextCompat
import com.google.android.gms.location.FusedLocationProviderClient
import com.google.android.gms.location.LocationCallback
import com.google.android.gms.location.LocationRequest
import com.google.android.gms.location.LocationResult
import com.google.android.gms.location.LocationServices as GmsLocationServices
import com.google.android.gms.location.Priority

@Composable
fun LocationServices(
    modifier: Modifier = Modifier
) {
    val context = LocalContext.current
    var currentLocation by remember { mutableStateOf<Location?>(null) }
    var isWatching by remember { mutableStateOf(false) }
    var locationError by remember { mutableStateOf<String?>(null) }
    var address by remember { mutableStateOf<String?>(null) }
    
    val fusedLocationClient = remember { GmsLocationServices.getFusedLocationProviderClient(context) }
    var locationCallback by remember { mutableStateOf<LocationCallback?>(null) }
    
    // 定义位置更新函数
    val startLocationUpdates: (FusedLocationProviderClient, (Location) -> Unit) -> Unit = remember {
        { client, onLocationUpdate ->
            val locationRequest = LocationRequest.Builder(
                Priority.PRIORITY_HIGH_ACCURACY,
                10000L // 10秒更新一次
            ).build()
            
            val callback = object : LocationCallback() {
                override fun onLocationResult(result: LocationResult) {
                    result.lastLocation?.let { location ->
                        onLocationUpdate(location)
                    }
                }
            }
            
            locationCallback = callback
            
            if (ContextCompat.checkSelfPermission(
                    context,
                    Manifest.permission.ACCESS_FINE_LOCATION
                ) == PackageManager.PERMISSION_GRANTED ||
                ContextCompat.checkSelfPermission(
                    context,
                    Manifest.permission.ACCESS_COARSE_LOCATION
                ) == PackageManager.PERMISSION_GRANTED
            ) {
                client.requestLocationUpdates(
                    locationRequest,
                    callback,
                    android.os.Looper.getMainLooper()
                )
            }
        }
    }
    
    // 定义停止位置更新函数
    val stopLocationUpdates: () -> Unit = remember {
        {
            locationCallback?.let {
                fusedLocationClient.removeLocationUpdates(it)
                locationCallback = null
            }
            isWatching = false
        }
    }
    
    // 请求位置权限
    val requestPermissionLauncher = rememberLauncherForActivityResult(
        contract = ActivityResultContracts.RequestMultiplePermissions()
    ) { permissions ->
        val hasFineLocation = permissions[Manifest.permission.ACCESS_FINE_LOCATION] ?: false
        val hasCoarseLocation = permissions[Manifest.permission.ACCESS_COARSE_LOCATION] ?: false
        
        if (hasFineLocation || hasCoarseLocation) {
            startLocationUpdates(fusedLocationClient) { location ->
                currentLocation = location
                locationError = null
            }
            isWatching = true
        } else {
            locationError = "需要位置权限才能使用此功能"
        }
    }
    
    // 切换位置监听
    fun toggleLocation() {
        if (isWatching) {
            stopLocationUpdates()
        } else {
            val hasFineLocation = ContextCompat.checkSelfPermission(
                context,
                Manifest.permission.ACCESS_FINE_LOCATION
            ) == PackageManager.PERMISSION_GRANTED
            
            val hasCoarseLocation = ContextCompat.checkSelfPermission(
                context,
                Manifest.permission.ACCESS_COARSE_LOCATION
            ) == PackageManager.PERMISSION_GRANTED
            
            if (hasFineLocation || hasCoarseLocation) {
                startLocationUpdates(fusedLocationClient) { location ->
                    currentLocation = location
                    locationError = null
                }
                isWatching = true
            } else {
                requestPermissionLauncher.launch(
                    arrayOf(
                        Manifest.permission.ACCESS_FINE_LOCATION,
                        Manifest.permission.ACCESS_COARSE_LOCATION
                    )
                )
            }
        }
    }
    
    DisposableEffect(Unit) {
        onDispose {
            stopLocationUpdates()
        }
    }
    
    StyledCard(modifier = modifier.fillMaxWidth()) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Row(
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    Icon(
                        Icons.Default.LocationOn,
                        contentDescription = null,
                        tint = MaterialTheme.colorScheme.primary,
                        modifier = Modifier.size(20.dp)
                    )
                    Text(
                        text = "位置服务",
                        style = MaterialTheme.typography.titleMedium
                    )
                }
                Button(
                    onClick = { toggleLocation() },
                    colors = ButtonDefaults.buttonColors(
                        containerColor = if (isWatching) {
                            MaterialTheme.colorScheme.error
                        } else {
                            MaterialTheme.colorScheme.primary
                        }
                    )
                ) {
                    Icon(
                        if (isWatching) Icons.Default.Stop else Icons.Default.PlayArrow,
                        contentDescription = null,
                        modifier = Modifier.size(16.dp)
                    )
                    Spacer(modifier = Modifier.width(4.dp))
                    Text(if (isWatching) "停止" else "开始")
                }
            }
            
            if (locationError != null) {
                Text(
                    text = locationError!!,
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.error
                )
            } else if (currentLocation != null) {
                Column(
                    verticalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    if (address != null) {
                        Text(
                            text = "地址：$address",
                            style = MaterialTheme.typography.bodyMedium
                        )
                    }
                    Text(
                        text = "纬度：${String.format("%.6f", currentLocation!!.latitude)}",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                    Text(
                        text = "经度：${String.format("%.6f", currentLocation!!.longitude)}",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                    if (currentLocation!!.hasAccuracy()) {
                        Text(
                            text = "精度：${currentLocation!!.accuracy.toInt()} 米",
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant
                        )
                    }
                }
            } else if (isWatching) {
                Text(
                    text = "正在获取位置...",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            } else {
                Text(
                    text = "点击开始按钮开始位置监听",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
        }
    }
}

