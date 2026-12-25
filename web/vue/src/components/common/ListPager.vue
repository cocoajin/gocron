<template>
  <footer v-if="total > 0" class="panel-footer list-pager">
    <span class="muted count">共 {{ total.toLocaleString() }} 条</span>
    <el-select
      class="page-size"
      aria-label="每页条数"
      :model-value="size"
      @update:model-value="emit('change', 1, $event)"
    >
      <el-option v-for="n in sizes" :key="n" :value="n" :label="n + ' 条 / 页'" />
    </el-select>
    <el-pagination
      v-if="total > size"
      layout="prev, pager, next"
      :total="total"
      :current-page="page"
      :page-size="size"
      :pager-count="5"
      @update:current-page="emit('change', $event, size)"
    />
  </footer>
</template>

<script setup>
import { ElOption, ElPagination, ElSelect } from 'element-plus'
import { computed } from 'vue'
const props = defineProps({
  total: { type: Number, required: true },
  page: { type: Number, required: true },
  size: { type: Number, default: 20 }
})
const emit = defineEmits(['change'])
const sizes = computed(() => [...new Set([10, 20, 50, 100, props.size])].sort((a, b) => a - b))
</script>

<style scoped>
.list-pager { flex-wrap: wrap; gap: 12px; font-size: 13px; }
.count { margin-right: auto; }
.page-size.el-select { width: 112px; }
@media (max-width: 580px) {
  .list-pager .el-pagination {
    width: 100%;
    justify-content: center;
    --el-pagination-button-width: 27px;
    --el-pagination-font-size: 13px;
  }
  .list-pager :deep(.el-pager li) { min-width: 25px; padding: 0 3px; }
}
</style>
