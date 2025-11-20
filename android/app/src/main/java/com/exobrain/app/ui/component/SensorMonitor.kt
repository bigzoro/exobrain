package com.exobrain.app.ui.component

import androidx.compose.foundation.layout.*
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Sensors
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import android.hardware.Sensor
import android.hardware.SensorEvent
import android.hardware.SensorEventListener
import android.hardware.SensorManager

@Composable
fun SensorMonitor(
    modifier: Modifier = Modifier
) {
    val context = LocalContext.current
    val sensorManager = remember { 
        context.getSystemService(android.content.Context.SENSOR_SERVICE) as? SensorManager
    }
    
    var accelerometerData by remember { mutableStateOf<Triple<Float, Float, Float>?>(null) }
    var isMonitoring by remember { mutableStateOf(false) }
    
    val sensorEventListener = remember {
        object : SensorEventListener {
            override fun onSensorChanged(event: SensorEvent?) {
                event?.let {
                    when (it.sensor.type) {
                        Sensor.TYPE_ACCELEROMETER -> {
                            accelerometerData = Triple(it.values[0], it.values[1], it.values[2])
                        }
                    }
                }
            }
            
            override fun onAccuracyChanged(sensor: Sensor?, accuracy: Int) {}
        }
    }
    
    fun startMonitoring() {
        sensorManager?.let { manager ->
            val accelerometer = manager.getDefaultSensor(Sensor.TYPE_ACCELEROMETER)
            accelerometer?.let {
                manager.registerListener(
                    sensorEventListener,
                    it,
                    SensorManager.SENSOR_DELAY_NORMAL
                )
                isMonitoring = true
            }
        }
    }
    
    fun stopMonitoring() {
        sensorManager?.unregisterListener(sensorEventListener)
        isMonitoring = false
        accelerometerData = null
    }
    
    fun toggleMonitoring() {
        if (isMonitoring) {
            stopMonitoring()
        } else {
            startMonitoring()
        }
    }
    
    DisposableEffect(Unit) {
        onDispose {
            stopMonitoring()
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
                        Icons.Default.Sensors,
                        contentDescription = null,
                        tint = MaterialTheme.colorScheme.primary,
                        modifier = Modifier.size(20.dp)
                    )
                    Text(
                        text = "传感器监控",
                        style = MaterialTheme.typography.titleMedium
                    )
                }
                Switch(
                    checked = isMonitoring,
                    onCheckedChange = { toggleMonitoring() }
                )
            }
            
            if (isMonitoring) {
                if (accelerometerData != null) {
                    Column(
                        verticalArrangement = Arrangement.spacedBy(8.dp)
                    ) {
                        Text(
                            text = "加速度传感器",
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant
                        )
                        Text(
                            text = "X: ${String.format("%.2f", accelerometerData!!.first)} m/s²",
                            style = MaterialTheme.typography.bodySmall
                        )
                        Text(
                            text = "Y: ${String.format("%.2f", accelerometerData!!.second)} m/s²",
                            style = MaterialTheme.typography.bodySmall
                        )
                        Text(
                            text = "Z: ${String.format("%.2f", accelerometerData!!.third)} m/s²",
                            style = MaterialTheme.typography.bodySmall
                        )
                    }
                } else {
                    Text(
                        text = "正在读取传感器数据...",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
            } else {
                Text(
                    text = "开启开关开始监控传感器",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
        }
    }
}

