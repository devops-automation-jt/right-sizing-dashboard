<template>
  <div>
    <el-form inline>
      <el-form-item label="Deployment">
        <el-input
          v-model="deploymentName"
          placeholder="请输入应用名，如 my-web-app"
          clearable
          @keyup.enter="handleQuery"
        />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :loading="loading" @click="handleQuery">
          查询推荐
        </el-button>
      </el-form-item>
    </el-form>

    <el-card v-if="result" class="result-card">
      <h3>{{ result.deployment_name }} 资源推荐结果</h3>
      <el-descriptions :column="2" border>
        <el-descriptions-item label="当前 CPU">
          {{ result.current_config.cpu_request }}
        </el-descriptions-item>
        <el-descriptions-item label="推荐 CPU">
          {{ result.recommended_config.cpu_request }}
        </el-descriptions-item>
        <el-descriptions-item label="当前内存">
          {{ result.current_config.memory_request }}
        </el-descriptions-item>
        <el-descriptions-item label="推荐内存">
          {{ result.recommended_config.memory_request }}
        </el-descriptions-item>
        <el-descriptions-item label="CPU P95 用量">
          {{ result.metrics_analysis.cpu_p95_usage }}
        </el-descriptions-item>
        <el-descriptions-item label="内存 P95 用量">
          {{ result.metrics_analysis.memory_p95_usage }}
        </el-descriptions-item>
        <el-descriptions-item label="安全冗余">
          {{ result.metrics_analysis.safe_buffer }}
        </el-descriptions-item>
        <el-descriptions-item label="预计节省">
          {{ result.estimated_savings }}
        </el-descriptions-item>
      </el-descriptions>
      <p class="time">评估时间：{{ result.evaluate_time }}</p>
    </el-card>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import request from '../axios/request.js'

const deploymentName = ref('')
const result = ref(null)
const loading = ref(false)

async function handleQuery() {
  if (!deploymentName.value) {
    ElMessage.warning('请输入 Deployment 名称')
    return
  }
  9
  result.value = null
  try {
    const res = await request.get('/recommendation', {
      params: { deployment_name: deploymentName.value }
    })
    result.value = res.data
  } catch (err) {
    ElMessage.error(err.message || '推荐查询失败')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.result-card {
  margin-top: 16px;
}
.time {
  margin-top: 12px;
  color: #888;
}
</style>
