<template>
  <el-table v-loading="loading" :data="records" border stripe empty-text="暂无优化记录">
    <el-table-column prop="namespace" label="命名空间" width="120" />
    <el-table-column prop="deployment_name" label="Deployment" min-width="140" />
    <el-table-column prop="old_cpu" label="原 CPU" width="100" />
    <el-table-column prop="old_memory" label="原内存" width="100" />
    <el-table-column prop="new_cpu" label="推荐 CPU" width="100" />
    <el-table-column prop="new_memory" label="推荐内存" width="100" />
    <el-table-column label="P95 CPU" width="100">
      <template #default="{ row }">
        {{ formatPercent(row.p95_cpu_usage) }}
      </template>
    </el-table-column>
    <el-table-column label="P95 内存" width="100">
      <template #default="{ row }">
        {{ formatPercent(row.p95_memory_usage) }}
      </template>
    </el-table-column>
    <el-table-column label="状态" width="100">
      <template #default="{ row }">
        <el-tooltip
          v-if="row.status === 'failed' && row.fail_reason"
          :content="row.fail_reason"
          placement="top"
        >
          <el-tag :type="statusMap[row.status]?.type">
            {{ statusMap[row.status]?.text || row.status }}
          </el-tag>
        </el-tooltip>
        <el-tag v-else :type="statusMap[row.status]?.type">
          {{ statusMap[row.status]?.text || row.status }}
        </el-tag>
      </template>
    </el-table-column>
    <el-table-column prop="created_at" label="创建时间" min-width="180" />
  </el-table>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import request from '../axios/request.js'

const records = ref([])
const loading = ref(false)

// 状态枚举映射：后端 pending/success/failed -> 前端文案 + 标签颜色
const statusMap = {
  pending: { text: '待生效', type: 'warning' },
  success: { text: '成功', type: 'success' },
  failed: { text: '失败', type: 'danger' }
}

// 后端 P95 存的是 0~1 的利用率小数，这里展示成百分比
function formatPercent(v) {
  if (v === null || v === undefined || v === '') return '-'
  return (Number(v) * 100).toFixed(1) + '%'
}

async function fetchRecords() {
  loading.value = true
  try {
    const res = await request.get('/records')
    records.value = res.data || []
  } catch (err) {
    ElMessage.error(err.message || '记录列表加载失败')
  } finally {
    loading.value = false
  }
}

// 页面加载完成后自动请求列表
onMounted(fetchRecords)
</script>
