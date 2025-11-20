package com.exobrain.app.data.model

import com.google.gson.annotations.SerializedName

// ========== 推送通知相关 ==========

data class RegisterPushDeviceRequest(
    @SerializedName("platform") val platform: String = "android",
    @SerializedName("token") val token: String,
    @SerializedName("device_id") val deviceId: String? = null,
    @SerializedName("app_version") val appVersion: String? = null
)

data class UnregisterPushDeviceRequest(
    @SerializedName("token") val token: String
)

data class PushDevice(
    @SerializedName("id") val id: Long,
    @SerializedName("user_id") val userId: Long,
    @SerializedName("platform") val platform: String,
    @SerializedName("token") val token: String,
    @SerializedName("device_id") val deviceId: String?,
    @SerializedName("app_version") val appVersion: String?,
    @SerializedName("created_at") val createdAt: String?,
    @SerializedName("updated_at") val updatedAt: String?
)

data class PushNotification(
    @SerializedName("id") val id: Long,
    @SerializedName("user_id") val userId: Long,
    @SerializedName("device_id") val deviceId: Long?,
    @SerializedName("title") val title: String,
    @SerializedName("body") val body: String,
    @SerializedName("data") val data: Map<String, Any>?,
    @SerializedName("priority") val priority: String,
    @SerializedName("sent_at") val sentAt: String?,
    @SerializedName("created_at") val createdAt: String?
)

