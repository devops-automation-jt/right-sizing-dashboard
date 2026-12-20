<template>
  <div class="page">
    <h2>RightSizing 资源优化看板</h2>
    <el-tabs v-model="activeTab">
      <el-tab-pane label="优化记录" name="records">
        <RecordList />
      </el-tab-pane>
      <el-tab-pane label="资源推荐" name="recommend">
        <RecommendPanel />
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import RecordList from './views/RecordList.vue'
import RecommendPanel from './views/RecommendPanel.vue'

const activeTab = ref('records')
</script>

<style scoped>
.page {
  padding: 24px;
}
</style>
