package com.exobrain.app.data.network

/**
 * 统一的API响应格式
 */
data class ApiResponse<T>(
    val ok: Boolean = true,
    val data: T? = null,
    val err: String? = null
)

