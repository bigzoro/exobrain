// frontend/vite.config.js
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import path from 'path'
import { fileURLToPath } from 'url'

const __dirname = path.dirname(fileURLToPath(import.meta.url))

export default defineConfig({
    css: {
        preprocessorOptions: {
            scss: {
                // 抑制 Sass 弃用警告
                silenceDeprecations: ['legacy-js-api']
            }
        }
    },
    resolve: {
        alias: {
            // 将可选依赖重定向到虚拟模块（开发模式）
            'firebase/app': path.resolve(__dirname, 'src/utils/optional-deps.js'),
            'firebase/messaging': path.resolve(__dirname, 'src/utils/optional-deps.js'),
            '@capacitor/core': path.resolve(__dirname, 'src/utils/optional-deps.js'),
            '@capacitor/app': path.resolve(__dirname, 'src/utils/optional-deps.js'),
            '@capacitor/camera': path.resolve(__dirname, 'src/utils/optional-deps.js'),
            '@capacitor/filesystem': path.resolve(__dirname, 'src/utils/optional-deps.js'),
            '@capacitor/local-notifications': path.resolve(__dirname, 'src/utils/optional-deps.js'),
            '@capacitor/share': path.resolve(__dirname, 'src/utils/optional-deps.js'),
            '@capacitor/clipboard': path.resolve(__dirname, 'src/utils/optional-deps.js')
        }
    },
    plugins: [
        vue()
    ],
    // 优化依赖，排除可选依赖以避免构建时解析
    optimizeDeps: {
        exclude: [
            '@capacitor/core',
            '@capacitor/app',
            '@capacitor/camera',
            '@capacitor/filesystem',
            '@capacitor/local-notifications',
            '@capacitor/share',
            '@capacitor/clipboard',
            'firebase/app',
            'firebase/messaging'
        ]
    },
    build: {
        rollupOptions: {
            external: (id) => {
                // 将可选依赖标记为外部依赖，避免构建时解析
                const optionalDeps = [
                    '@capacitor/core',
                    '@capacitor/app',
                    '@capacitor/camera',
                    '@capacitor/filesystem',
                    '@capacitor/local-notifications',
                    '@capacitor/share',
                    '@capacitor/clipboard',
                    'firebase/app',
                    'firebase/messaging'
                ]
                return optionalDeps.some(dep => id === dep || id.startsWith(dep + '/'))
            }
        }
    },
    server: {
        host: '0.0.0.0', // 监听所有网络接口，允许局域网访问
        port: 5174, // 你当前前端端口
        strictPort: false, // 如果端口被占用，自动尝试下一个可用端口
        proxy: {
            // 将 /api 转发到后端
            '/api': {
                target: 'http://localhost:7070',
                changeOrigin: true,
                // 这里不改前缀，保持 /api 原样转发
                // 如果你的后端不是以 /api 起始，则在此做 rewrite
                // rewrite: (p) => p.replace(/^\/api/, '')
            },
        },
    },
})
