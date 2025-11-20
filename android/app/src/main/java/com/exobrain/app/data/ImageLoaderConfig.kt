package com.exobrain.app.data

import android.app.Application
import coil.ImageLoader
import coil.ImageLoaderFactory
import coil.disk.DiskCache
import coil.memory.MemoryCache
import okhttp3.OkHttpClient
import java.io.File

/**
 * Coil图片加载器配置
 * 优化图片缓存策略
 */
class ExobrainImageLoaderFactory(private val application: Application) : ImageLoaderFactory {
    override fun newImageLoader(): ImageLoader {
        return ImageLoader.Builder(application)
            .memoryCache {
                MemoryCache.Builder(application)
                    .maxSizePercent(0.25) // 使用25%的内存作为图片缓存
                    .build()
            }
            .diskCache {
                DiskCache.Builder()
                    .directory(File(application.cacheDir, "image_cache"))
                    .maxSizeBytes(50 * 1024 * 1024) // 50MB磁盘缓存
                    .build()
            }
            .okHttpClient {
                OkHttpClient.Builder()
                    .cache(okhttp3.Cache(
                        File(application.cacheDir, "http_cache"),
                        10 * 1024 * 1024 // 10MB HTTP缓存
                    ))
                    .build()
            }
            .respectCacheHeaders(false) // 不遵循HTTP缓存头，使用自定义策略
            .build()
    }
}

