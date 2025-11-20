package com.exobrain.app.data.model

import com.google.gson.annotations.SerializedName

/**
 * 更新用户资料请求
 */
data class UpdateUserProfileRequest(
    @SerializedName("username") val username: String? = null,
    @SerializedName("email") val email: String? = null
)

