import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// 开发阶段用 proxy 把 /api 转发到后端 8080，规避浏览器跨域
export default defineConfig({
  plugins: [vue()],
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true
      }
    }
  }
})
