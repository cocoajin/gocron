import { onMounted, onUnmounted, ref } from 'vue'

export function usePagedList (fetch, filters = {}) {
  const rows = ref([])
  const total = ref(0)
  const page = ref(1)
  const pageSize = ref(20)
  const loading = ref(false)
  let latest = 0

  // 同时切换筛选与页码时只展示最后一次请求的结果。
  async function load (nextPage = page.value, size = pageSize.value) {
    const request = ++latest
    loading.value = true
    try {
      await fetch({ ...filters, page: nextPage, page_size: size }, result => {
        if (request !== latest) return
        const last = Math.max(1, Math.ceil(result.total / size))
        if (nextPage > last) {
          // 删除最后一条记录后回到仍有数据的末页。
          load(last, size)
          return
        }
        rows.value = result.data || []
        total.value = result.total
        page.value = nextPage
        pageSize.value = size
      })
    } finally {
      if (request === latest) loading.value = false
    }
  }

  const refresh = () => load()
  const search = () => load(1)
  onMounted(refresh)
  onUnmounted(() => { latest++ })
  return { rows, loading, page, pageSize, total, load, refresh, search }
}

// 窄屏时将次要字段合并到主列，保留操作入口。
export function useCompactTable () {
  const media = window.matchMedia('(max-width: 700px)')
  const compact = ref(media.matches)
  const update = () => { compact.value = media.matches }
  onMounted(() => media.addEventListener('change', update))
  onUnmounted(() => media.removeEventListener('change', update))
  return compact
}
