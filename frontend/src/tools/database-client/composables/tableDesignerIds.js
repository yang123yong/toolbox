// 表设计器自增 ID 生成器（列与索引共用，跨标签页保持唯一）
let designColAutoId = 1
let designIdxAutoId = 1

export function nextDesignColId() {
  return designColAutoId++
}

export function nextDesignIdxId() {
  return designIdxAutoId++
}
