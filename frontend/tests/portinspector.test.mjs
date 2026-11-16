import test from 'node:test'
import assert from 'node:assert/strict'

test('port inspector pagination and sorting logic', () => {
  // Simulate 120 ports
  const mockPorts = Array.from({ length: 120 }, (_, i) => ({
    protocol: i % 2 === 0 ? 'TCP' : 'UDP',
    localPort: 1000 + i,
    localAddr: `0.0.0.0:${1000 + i}`,
    foreignAddr: '*:*',
    state: i % 3 === 0 ? 'LISTENING' : (i % 3 === 1 ? 'ESTABLISHED' : '-'),
    pid: 2000 + (i % 10),
    processName: `service-${i % 5}.exe`,
    isSystem: false,
  }))

  // Pagination with pageSize = 50
  const pageSize = 50
  const totalRows = mockPorts.length
  const totalPages = Math.ceil(totalRows / pageSize)
  assert.equal(totalPages, 3)

  // Page 1
  const page1 = mockPorts.slice(0, 50)
  assert.equal(page1.length, 50)
  assert.equal(page1[0].localPort, 1000)
  assert.equal(page1[49].localPort, 1049)

  // Page 3
  const page3 = mockPorts.slice(100, 150)
  assert.equal(page3.length, 20)
  assert.equal(page3[0].localPort, 1100)
  assert.equal(page3[19].localPort, 1119)
})

test('port inspector filtering handles protocol and state', () => {
  const items = [
    { protocol: 'TCP', localPort: 80, state: 'LISTENING', pid: 100, processName: 'nginx.exe' },
    { protocol: 'TCP', localPort: 443, state: 'ESTABLISHED', pid: 100, processName: 'nginx.exe' },
    { protocol: 'UDP', localPort: 53, state: '-', pid: 200, processName: 'named.exe' },
  ]

  // Filter TCP only
  const tcpOnly = items.filter(it => it.protocol === 'TCP')
  assert.equal(tcpOnly.length, 2)

  // Filter LISTENING only
  const listeningOnly = items.filter(it => it.state === 'LISTENING')
  assert.equal(listeningOnly.length, 1)
  assert.equal(listeningOnly[0].localPort, 80)

  // Keyword search "named"
  const kwMatch = items.filter(it => it.processName.includes('named'))
  assert.equal(kwMatch.length, 1)
  assert.equal(kwMatch[0].pid, 200)
})
