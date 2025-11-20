package com.exobrain.app.ui.screen

import androidx.compose.foundation.layout.*
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.exobrain.app.ui.component.StyledTopAppBarDefaults
import com.exobrain.app.ui.screen.map.GeocodePanel
import com.exobrain.app.ui.screen.map.PlaceSearchPanel
import com.exobrain.app.ui.screen.map.RoutePlanningPanel
import com.exobrain.app.ui.screen.map.NearbySearchPanel
import com.exobrain.app.ui.viewmodel.MapViewModel

@Composable
fun MapScreen(
    onNavigateBack: () -> Unit,
    mapViewModel: MapViewModel = remember { MapViewModel() }
) {
    var selectedTab by remember { mutableStateOf(0) }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("地图服务") },
                navigationIcon = {
                    IconButton(onClick = onNavigateBack) {
                        Icon(Icons.Default.ArrowBack, contentDescription = "返回")
                    }
                },
                colors = StyledTopAppBarDefaults.topAppBarColors
            )
        }
    ) { padding ->
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(padding)
        ) {
            // Tab选择
            TabRow(selectedTabIndex = selectedTab) {
                Tab(
                    selected = selectedTab == 0,
                    onClick = { selectedTab = 0 },
                    text = { Text("地理编码") }
                )
                Tab(
                    selected = selectedTab == 1,
                    onClick = { selectedTab = 1 },
                    text = { Text("地点搜索") }
                )
                Tab(
                    selected = selectedTab == 2,
                    onClick = { selectedTab = 2 },
                    text = { Text("路线规划") }
                )
                Tab(
                    selected = selectedTab == 3,
                    onClick = { selectedTab = 3 },
                    text = { Text("周边搜索") }
                )
            }
            
            // 内容区域
            when (selectedTab) {
                0 -> GeocodePanel(mapViewModel = mapViewModel)
                1 -> PlaceSearchPanel(mapViewModel = mapViewModel)
                2 -> RoutePlanningPanel(mapViewModel = mapViewModel)
                3 -> NearbySearchPanel(mapViewModel = mapViewModel)
            }
        }
    }
}

