// 业务逻辑组合式函数：负责表级/库级右键交互逻辑、重命名/复制/清空/删除操作触发与全局快捷键分发
// 按职责拆分为右键菜单、表管理、数据库管理与键盘快捷键四个子模块，对外返回字段保持不变。
import { createTableContextMenus } from './tableContextMenus.js'
import { createTableManagement } from './tableManagement.js'
import { createDatabaseManagement } from './databaseManagement.js'
import { createTableKeyboard } from './tableKeyboard.js'

export function useTableActions(deps) {
  const menus = createTableContextMenus(deps)
  const { closeContextMenu, closeRowContextMenu, ...publicMenus } = menus

  const tableManagement = createTableManagement({
    ...deps,
    contextMenu: menus.contextMenu,
    closeContextMenu,
  })

  const databaseManagement = createDatabaseManagement({
    ...deps,
    dbContextMenu: menus.dbContextMenu,
    closeDbContextMenu: menus.closeDbContextMenu,
  })

  const keyboard = createTableKeyboard({
    ...deps,
    contextMenu: menus.contextMenu,
    rowContextMenu: menus.rowContextMenu,
    dbContextMenu: menus.dbContextMenu,
    closeContextMenu,
    closeRowContextMenu,
    ...tableManagement,
    ...databaseManagement,
  })

  return {
    ...publicMenus,
    ...tableManagement,
    ...databaseManagement,
    ...keyboard,
  }
}
