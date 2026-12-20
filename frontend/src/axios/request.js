import axios from 'axios'

// 统一 axios 实例：baseURL 带 /api，配合 vite proxy 转发到后端 8080
const request = axios.create({
  baseURL: '/api',
  timeout: 10000
})

// 响应拦截：后端统一返回 { code, msg, data }
// 成功：HTTP 200，直接拆出 body；失败：HTTP 4xx/5xx，axios 进 error 分支，这里把后端 msg 提取出来
request.interceptors.response.use(
  (response) => response.data,
  (error) => {
    const msg = error.response?.data?.msg || '网络请求失败，请稍后重试'
    return Promise.reject(new Error(msg))
  }
)

export default request
