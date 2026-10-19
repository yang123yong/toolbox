// 解析 Windows ipconfig 输出为结构化网络适配器与字段列表
export function parseIPConfig(text) {
    if (!text) {
        return []
    }

    const blocks = []
    let current = null
    let lastField = null

    for (const rawLine of String(text).split('\n')) {
        const line = rawLine.replace(/\s+$/, '')
        if (!line.trim()) {
            continue
        }

        const trimmed = line.trim()
        if (!/^\s/.test(line)) {
            const name = trimmed.endsWith(':') ? trimmed.slice(0, -1).trim() : trimmed
            current = {name, fields: []}
            blocks.push(current)
            lastField = null
            continue
        }

        const separator = trimmed.indexOf(':')
        if (separator <= 0) {
            if (lastField && trimmed) {
                lastField.value = lastField.value ? `${lastField.value} ${trimmed}` : trimmed
            }
            continue
        }

        const label = trimmed.slice(0, separator).replace(/[\s.]+$/, '')
        const field = {label, value: trimmed.slice(separator + 1).trim()}
        if (!current) {
            current = {name: '', fields: []}
            blocks.push(current)
        }
        current.fields.push(field)
        lastField = field
    }

    return blocks.filter((block) => block.fields.length > 0)
}
