import test from 'node:test'
import assert from 'node:assert/strict'
import { parseIPConfig } from '../src/tools/net-ip/composables/useIpconfigParser.js'

test('parseIPConfig 解析 Windows 英文 ipconfig 输出并保留续行', () => {
  const output = [
    'Windows IP Configuration',
    '',
    '',
    'Ethernet adapter Ethernet0:',
    '',
    '   Connection-specific DNS Suffix  . : example.local',
    '   Description . . . . . . . . . . . : Realtek PCIe',
    '                                       GbE Family Controller',
    '   IPv4 Address. . . . . . . . . . . : 192.168.1.10',
    '   Subnet Mask . . . . . . . . . . . : 255.255.255.0',
    '   Default Gateway . . . . . . . . . : 192.168.1.1',
  ].join('\r\n')

  const blocks = parseIPConfig(output)
  assert.equal(blocks.length, 1)
  assert.equal(blocks[0].name, 'Ethernet adapter Ethernet0')
  assert.deepEqual(blocks[0].fields, [
    { label: 'Connection-specific DNS Suffix', value: 'example.local' },
    { label: 'Description', value: 'Realtek PCIe GbE Family Controller' },
    { label: 'IPv4 Address', value: '192.168.1.10' },
    { label: 'Subnet Mask', value: '255.255.255.0' },
    { label: 'Default Gateway', value: '192.168.1.1' },
  ])
})

test('parseIPConfig 解析中文输出并保留空值字段', () => {
  const output = [
    'Windows IP 配置',
    '',
    '无线局域网适配器 WLAN:',
    '',
    '   连接特定的 DNS 后缀 . . . . . . . : ',
    '   IPv4 地址 . . . . . . . . . . . . : 10.0.0.5',
    '   默认网关. . . . . . . . . . . . . : 10.0.0.1',
  ].join('\n')

  const blocks = parseIPConfig(output)
  assert.equal(blocks.length, 1)
  assert.equal(blocks[0].name, '无线局域网适配器 WLAN')
  assert.deepEqual(blocks[0].fields, [
    { label: '连接特定的 DNS 后缀', value: '' },
    { label: 'IPv4 地址', value: '10.0.0.5' },
    { label: '默认网关', value: '10.0.0.1' },
  ])
})

test('parseIPConfig 处理空输入、无字段块与孤立字段', () => {
  assert.deepEqual(parseIPConfig(''), [])
  assert.deepEqual(parseIPConfig(null), [])
  assert.deepEqual(parseIPConfig(undefined), [])

  assert.deepEqual(parseIPConfig('Windows IP Configuration\n\nOnly Header:\n'), [])

  const orphan = parseIPConfig('   IPv4 Address . . . : 172.16.0.2\n   Default Gateway . . . : 172.16.0.1')
  assert.equal(orphan.length, 1)
  assert.equal(orphan[0].name, '')
  assert.deepEqual(orphan[0].fields, [
    { label: 'IPv4 Address', value: '172.16.0.2' },
    { label: 'Default Gateway', value: '172.16.0.1' },
  ])

  // 没有可追加字段的续行会被忽略
  const continuationWithoutField = parseIPConfig('Adapter A:\n   continuation without field\n   IPv4 Address . . . : 1.2.3.4')
  assert.equal(continuationWithoutField.length, 1)
  assert.deepEqual(continuationWithoutField[0].fields, [{ label: 'IPv4 Address', value: '1.2.3.4' }])
})
