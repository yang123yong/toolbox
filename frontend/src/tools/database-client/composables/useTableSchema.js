// useTableSchema.js: 数据库客户端 - 表结构与 DDL 查询
export function useTableSchema({ silentRun, showToast }) {
  async function fetchTableSchema(tab) {
    tab.loading = true
    try {
      const res = await silentRun({
        action: 'get-table-schema',
        connId: tab.connId,
        database: tab.database,
        table: tab.table,
      })
      if (res) {
        tab.schema = res
      }
    } catch (err) {
      showToast(`获取表结构失败: ${err?.message || err}`, 'error')
    } finally {
      tab.loading = false
    }
  }

  return { fetchTableSchema }
}
