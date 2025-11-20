package com.exobrain.app.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.exobrain.app.data.model.*
import com.exobrain.app.data.repository.MapRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

sealed class MapUiState {
    object Idle : MapUiState()
    object Loading : MapUiState()
    data class Error(val message: String) : MapUiState()
    object Success : MapUiState()
}

class MapViewModel(
    private val repository: MapRepository = MapRepository()
) : ViewModel() {
    private val _uiState = MutableStateFlow<MapUiState>(MapUiState.Idle)
    val uiState: StateFlow<MapUiState> = _uiState.asStateFlow()
    
    // 逆地理编码
    private val _reverseGeocodeResult = MutableStateFlow<GeocodeResult?>(null)
    val reverseGeocodeResult: StateFlow<GeocodeResult?> = _reverseGeocodeResult.asStateFlow()
    
    // 地理编码
    private val _forwardGeocodeResult = MutableStateFlow<ForwardGeocodeResult?>(null)
    val forwardGeocodeResult: StateFlow<ForwardGeocodeResult?> = _forwardGeocodeResult.asStateFlow()
    
    // 地点搜索
    private val _places = MutableStateFlow<List<Place>>(emptyList())
    val places: StateFlow<List<Place>> = _places.asStateFlow()
    
    // 路线规划
    private val _route = MutableStateFlow<RouteResult?>(null)
    val route: StateFlow<RouteResult?> = _route.asStateFlow()
    
    fun geocode(lat: Double, lon: Double) {
        viewModelScope.launch {
            _uiState.value = MapUiState.Loading
            repository.geocode(lat, lon)
                .onSuccess { result ->
                    _reverseGeocodeResult.value = result
                    _uiState.value = MapUiState.Success
                }
                .onFailure { e ->
                    _uiState.value = MapUiState.Error(e.message ?: "逆地理编码失败")
                }
        }
    }
    
    fun forwardGeocode(address: String) {
        viewModelScope.launch {
            _uiState.value = MapUiState.Loading
            repository.forwardGeocode(address)
                .onSuccess { result ->
                    _forwardGeocodeResult.value = result
                    _uiState.value = MapUiState.Success
                }
                .onFailure { e ->
                    _uiState.value = MapUiState.Error(e.message ?: "地理编码失败")
                }
        }
    }
    
    fun searchPlace(keyword: String, lat: Double? = null, lon: Double? = null, radius: Int? = null) {
        viewModelScope.launch {
            _uiState.value = MapUiState.Loading
            repository.searchPlace(keyword, lat, lon, radius)
                .onSuccess { places ->
                    _places.value = places
                    _uiState.value = MapUiState.Success
                }
                .onFailure { e ->
                    _uiState.value = MapUiState.Error(e.message ?: "地点搜索失败")
                }
        }
    }
    
    fun routePlanning(
        originLat: Double,
        originLon: Double,
        destLat: Double,
        destLon: Double,
        mode: String = "driving"
    ) {
        viewModelScope.launch {
            _uiState.value = MapUiState.Loading
            repository.routePlanning(originLat, originLon, destLat, destLon, mode)
                .onSuccess { route ->
                    _route.value = route
                    _uiState.value = MapUiState.Success
                }
                .onFailure { e ->
                    _uiState.value = MapUiState.Error(e.message ?: "路线规划失败")
                }
        }
    }
    
    fun nearbySearch(lat: Double, lon: Double, keyword: String? = null, radius: Int? = null) {
        viewModelScope.launch {
            _uiState.value = MapUiState.Loading
            repository.nearbySearch(lat, lon, keyword, radius)
                .onSuccess { places ->
                    _places.value = places
                    _uiState.value = MapUiState.Success
                }
                .onFailure { e ->
                    _uiState.value = MapUiState.Error(e.message ?: "周边搜索失败")
                }
        }
    }
    
    fun clearResults() {
        _reverseGeocodeResult.value = null
        _forwardGeocodeResult.value = null
        _places.value = emptyList()
        _route.value = null
        _uiState.value = MapUiState.Idle
    }
}

