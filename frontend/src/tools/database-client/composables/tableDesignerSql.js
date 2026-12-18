// 表设计器 DDL 生成：字段定义格式化与 CREATE / ALTER TABLE 差量 SQL 生成
export function formatDesignColSql(col) {
  const safeName = '`' + col.name.replace(/`/g, '``') + '`'
  let typeDef = col.type.toUpperCase()
  const noLenTypes = ['TEXT', 'MEDIUMTEXT', 'LONGTEXT', 'TINYTEXT', 'BLOB', 'LONGBLOB', 'JSON', 'DATE', 'DATETIME', 'TIMESTAMP', 'TIME', 'YEAR', 'BOOLEAN']
  if (col.length && !noLenTypes.includes(typeDef)) {
    typeDef += `(${col.length})`
  }
  let res = `${safeName} ${typeDef}`
  if (!col.isNullable) {
    res += ' NOT NULL'
  } else {
    res += ' NULL'
  }
  if (col.isAutoInc) {
    res += ' AUTO_INCREMENT'
  }
  if (col.defaultVal !== '' && col.defaultVal !== undefined && col.defaultVal !== null) {
    const defUpper = String(col.defaultVal).trim().toUpperCase()
    if (defUpper === 'NULL' || defUpper === 'CURRENT_TIMESTAMP' || defUpper === 'CURRENT_TIMESTAMP()' || defUpper === 'NOW()') {
      res += ` DEFAULT ${col.defaultVal}`
    } else {
      res += ` DEFAULT '${String(col.defaultVal).replace(/'/g, "''")}'`
    }
  }
  if (col.comment) {
    res += ` COMMENT '${String(col.comment).replace(/'/g, "''")}'`
  }
  return res
}

export function generateDesignSql(tab) {
  const sqlList = []
  const dbSafe = '`' + tab.database.replace(/`/g, '``') + '`'
  const newTblName = (tab.table || '').trim()
  const newTblSafe = '`' + newTblName.replace(/`/g, '``') + '`'

  if (!newTblName) {
    throw new Error('表名不能为空')
  }
  if (!tab.columns.length) {
    throw new Error('表至少需包含一个字段')
  }

  // 检查字段名重复
  const colNames = tab.columns.map(c => c.name.trim().toLowerCase())
  const colNameSet = new Set(colNames)
  if (colNameSet.size !== colNames.length) {
    throw new Error('字段名不能重复，请检查字段列表')
  }

  if (tab.isNew) {
    // ======================== 新建表 ========================
    const lines = []
    // 1. 字段定义
    for (const col of tab.columns) {
      lines.push('  ' + formatDesignColSql(col))
    }
    // 2. 主键
    const pkCols = tab.columns.filter(c => c.isPrimaryKey).map(c => '`' + c.name.replace(/`/g, '``') + '`')
    if (pkCols.length > 0) {
      lines.push(`  PRIMARY KEY (${pkCols.join(', ')})`)
    }
    // 3. 其它索引
    const nonPkIdxs = tab.indexes.filter(i => i.type !== 'PRIMARY' && i.name !== 'PRIMARY')
    const newIdxNames = nonPkIdxs.map(i => (i.name || '').trim().toLowerCase())
    if (new Set(newIdxNames).size !== newIdxNames.length) {
      throw new Error('索引名称不能重复，请检查索引列表')
    }
    for (const idx of nonPkIdxs) {
      if (!idx.name || !idx.name.trim()) {
        throw new Error('索引列表中存在未填写名称的索引')
      }
      if (!idx.columns || !idx.columns.length) {
        throw new Error(`索引「${idx.name}」未勾选任何包含字段，请至少勾选一个字段`)
      }
      const idxColsSafe = idx.columns.map(c => '`' + c.replace(/`/g, '``') + '`').join(', ')
      const idxNameSafe = '`' + idx.name.trim().replace(/`/g, '``') + '`'
      const idxTypeStr = idx.type === 'UNIQUE' ? 'UNIQUE KEY ' : (idx.type === 'FULLTEXT' ? 'FULLTEXT KEY ' : 'KEY ')
      lines.push(`  ${idxTypeStr}${idxNameSafe} (${idxColsSafe})`)
    }

    let createSql = `CREATE TABLE ${dbSafe}.${newTblSafe} (\n${lines.join(',\n')}\n)`
    createSql += ` ENGINE=${tab.options.engine || 'InnoDB'}`
    if (tab.options.charset) {
      createSql += ` DEFAULT CHARSET=${tab.options.charset}`
    }
    if (tab.options.collation) {
      createSql += ` COLLATE=${tab.options.collation}`
    }
    if (tab.options.comment) {
      createSql += ` COMMENT='${String(tab.options.comment).replace(/'/g, "''")}'`
    }
    createSql += ';'
    sqlList.push(createSql)
    return sqlList
  }

  // ======================== 修改已有表 ========================
  const oldTblName = tab.originalTableName.trim()
  const oldTblSafe = '`' + oldTblName.replace(/`/g, '``') + '`'
  let targetTblSafe = oldTblSafe

  // 1. 重命名表
  if (newTblName !== oldTblName) {
    sqlList.push(`RENAME TABLE ${dbSafe}.${oldTblSafe} TO ${dbSafe}.${newTblSafe};`)
    targetTblSafe = newTblSafe
  }

  const originCols = tab._originSnapshot?.columns || []
  const originColMap = new Map()
  for (const oc of originCols) {
    originColMap.set(oc.name.toLowerCase(), oc)
  }

  const currentColMap = new Map()
  for (const cc of tab.columns) {
    currentColMap.set(cc.name.toLowerCase(), cc)
  }

  // 2. 字段删除 (原先存在但现在不存在)
  for (const oc of originCols) {
    const isRenamed = tab.columns.some(cc => cc._originName === oc.name && cc.name.toLowerCase() !== oc.name.toLowerCase())
    if (!currentColMap.has(oc.name.toLowerCase()) && !isRenamed) {
      sqlList.push(`ALTER TABLE ${dbSafe}.${targetTblSafe} DROP COLUMN \`${oc.name.replace(/`/g, '``')}\`;`)
    }
  }

  // 3. 字段新增与修改
  for (let i = 0; i < tab.columns.length; i++) {
    const col = tab.columns[i]
    const prevCol = i > 0 ? tab.columns[i - 1] : null
    const afterClause = prevCol ? ` AFTER \`${prevCol.name.replace(/`/g, '``')}\`` : ' FIRST'

    if (!col._originName) {
      // 新增列
      sqlList.push(`ALTER TABLE ${dbSafe}.${targetTblSafe} ADD COLUMN ${formatDesignColSql(col)}${afterClause};`)
    } else {
      const oc = originCols.find(o => o.name === col._originName)
      if (oc) {
        const nameChanged = col.name !== oc.name
        const defChanged = formatDesignColSql(col) !== formatDesignColSql(oc)
        if (nameChanged) {
          sqlList.push(`ALTER TABLE ${dbSafe}.${targetTblSafe} CHANGE COLUMN \`${oc.name.replace(/`/g, '``')}\` ${formatDesignColSql(col)};`)
        } else if (defChanged) {
          sqlList.push(`ALTER TABLE ${dbSafe}.${targetTblSafe} MODIFY COLUMN ${formatDesignColSql(col)};`)
        }
      }
    }
  }

  // 4. 主键比对
  const oldPkCols = originCols.filter(c => c.isPrimaryKey).map(c => c.name).sort().join(',')
  const newPkCols = tab.columns.filter(c => c.isPrimaryKey).map(c => c.name).sort().join(',')
  if (oldPkCols !== newPkCols) {
    const newPkColsArr = tab.columns.filter(c => c.isPrimaryKey).map(c => '`' + c.name.replace(/`/g, '``') + '`')
    if (oldPkCols) {
      sqlList.push(`ALTER TABLE ${dbSafe}.${targetTblSafe} DROP PRIMARY KEY;`)
    }
    if (newPkColsArr.length > 0) {
      sqlList.push(`ALTER TABLE ${dbSafe}.${targetTblSafe} ADD PRIMARY KEY (${newPkColsArr.join(', ')});`)
    }
  }

  // 5. 索引比对 (忽略 PRIMARY)
  const originIdxs = (tab._originSnapshot?.indexes || []).filter(i => i.type !== 'PRIMARY' && i.name !== 'PRIMARY')
  const currentIdxs = tab.indexes.filter(i => i.type !== 'PRIMARY' && i.name !== 'PRIMARY')

  const curIdxNames = currentIdxs.map(i => (i.name || '').trim().toLowerCase())
  if (new Set(curIdxNames).size !== curIdxNames.length) {
    throw new Error('索引名称不能重复，请检查索引列表')
  }

  for (const oi of originIdxs) {
    const stillExists = currentIdxs.some(ci => ci._originName === oi.name || ci.name.toLowerCase() === oi.name.toLowerCase())
    if (!stillExists) {
      sqlList.push(`ALTER TABLE ${dbSafe}.${targetTblSafe} DROP INDEX \`${oi.name.replace(/`/g, '``')}\`;`)
    }
  }

  for (const ci of currentIdxs) {
    if (!ci.name || !ci.name.trim()) {
      throw new Error('索引列表中存在未填写名称的索引')
    }
    if (!ci.columns || !ci.columns.length) {
      throw new Error(`索引「${ci.name}」未勾选任何包含字段，请至少勾选一个字段`)
    }
    const idxColsSafe = ci.columns.map(c => '`' + c.replace(/`/g, '``') + '`').join(', ')
    const idxNameSafe = '`' + ci.name.trim().replace(/`/g, '``') + '`'
    const idxTypeStr = ci.type === 'UNIQUE' ? 'UNIQUE KEY ' : (ci.type === 'FULLTEXT' ? 'FULLTEXT KEY ' : 'KEY ')

    if (!ci._originName) {
      sqlList.push(`ALTER TABLE ${dbSafe}.${targetTblSafe} ADD ${idxTypeStr}${idxNameSafe} (${idxColsSafe});`)
    } else {
      const oi = originIdxs.find(o => o.name === ci._originName)
      if (oi) {
        const oldDef = `${oi.name}|${oi.type}|${(oi.columns||[]).join(',')}`
        const newDef = `${ci.name}|${ci.type}|${(ci.columns||[]).join(',')}`
        if (oldDef !== newDef) {
          sqlList.push(`ALTER TABLE ${dbSafe}.${targetTblSafe} DROP INDEX \`${oi.name.replace(/`/g, '``')}\`;`)
          sqlList.push(`ALTER TABLE ${dbSafe}.${targetTblSafe} ADD ${idxTypeStr}${idxNameSafe} (${idxColsSafe});`)
        }
      }
    }
  }

  // 6. 表选项比对
  const oldOpts = tab._originSnapshot?.options || {}
  const optAlters = []
  if (tab.options.comment !== oldOpts.comment) {
    optAlters.push(`COMMENT = '${String(tab.options.comment || '').replace(/'/g, "''")}'`)
  }
  if (tab.options.engine && tab.options.engine !== oldOpts.engine) {
    optAlters.push(`ENGINE = ${tab.options.engine}`)
  }
  if (optAlters.length > 0) {
    sqlList.push(`ALTER TABLE ${dbSafe}.${targetTblSafe} ${optAlters.join(', ')};`)
  }

  return sqlList
}
