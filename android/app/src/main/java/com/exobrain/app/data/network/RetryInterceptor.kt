package com.exobrain.app.data.network

import okhttp3.Interceptor
import okhttp3.Request
import okhttp3.Response
import java.io.IOException
import java.net.SocketTimeoutException

/**
 * 请求重试拦截器
 * 自动重试失败的请求（网络错误、超时等）
 */
class RetryInterceptor(
    private val maxRetries: Int = 3,
    private val retryDelayMs: Long = 1000
) : Interceptor {
    
    override fun intercept(chain: Interceptor.Chain): Response {
        val request = chain.request()
        var lastResponse: Response? = null
        var lastException: IOException? = null
        
        repeat(maxRetries + 1) { attempt ->
            try {
                val response = chain.proceed(request)
                
                // 如果成功或错误码不需要重试，直接返回
                if (response.isSuccessful || !shouldRetry(response.code, attempt)) {
                    return response
                }
                
                // 关闭响应体以释放资源
                response.close()
                lastResponse = response
            } catch (e: SocketTimeoutException) {
                // 超时异常，需要重试
                lastException = IOException("连接超时", e)
                if (attempt < maxRetries) {
                    Thread.sleep(retryDelayMs * (attempt + 1)) // 递增延迟
                }
            } catch (e: IOException) {
                // 网络IO异常，需要重试
                lastException = e
                if (attempt < maxRetries) {
                    Thread.sleep(retryDelayMs * (attempt + 1)) // 递增延迟
                }
            }
        }
        
        // 如果所有重试都失败，返回最后一次的响应或抛出异常
        return lastResponse ?: throw lastException ?: IOException("请求失败")
    }
    
    /**
     * 判断是否应该重试
     */
    private fun shouldRetry(statusCode: Int, attempt: Int): Boolean {
        if (attempt >= maxRetries) {
            return false
        }
        
        // 对于以下状态码进行重试：
        // 408: 请求超时
        // 429: 请求过多
        // 500: 服务器内部错误
        // 502: 网关错误
        // 503: 服务不可用
        // 504: 网关超时
        return when (statusCode) {
            408, 429, 500, 502, 503, 504 -> true
            else -> false
        }
    }
}

