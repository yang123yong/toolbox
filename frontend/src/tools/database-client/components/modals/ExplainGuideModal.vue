<!-- EXPLAIN 执行结果深度解读指南：支持独立浮动窗(可拖拽并排对照)、右侧抽屉、居中模态三种模式 -->
<script setup>
import { onUnmounted, reactive, ref } from 'vue'
import IconBase from '@/components/IconBase.vue'

const visible = ref(false)
const activeTab = ref('quick') // 'quick' | 'type' | 'extra' | 'cases'

// 视图模式: 'floating' (独立浮窗，默认最适合边看结果边看指南) | 'drawer' (右侧侧边栏) | 'modal' (居中模态)
const displayMode = ref('floating')

// 浮动窗口位置与拖拽状态
const windowPos = reactive({
  x: Math.max(60, window.innerWidth - 720),
  y: 80,
})

const isDragging = ref(false)
const dragOffset = reactive({ x: 0, y: 0 })

function startDrag(e) {
  if (displayMode.value !== 'floating') return
  // 点击窗口控制按钮时不触发拖拽
  if (e.target.closest('button')) return
  isDragging.value = true
  dragOffset.x = e.clientX - windowPos.x
  dragOffset.y = e.clientY - windowPos.y
  window.addEventListener('mousemove', onDrag)
  window.addEventListener('mouseup', stopDrag)
}

function onDrag(e) {
  if (!isDragging.value) return
  const maxX = Math.max(100, window.innerWidth - 250)
  const maxY = Math.max(100, window.innerHeight - 100)
  windowPos.x = Math.min(Math.max(10, e.clientX - dragOffset.x), maxX)
  windowPos.y = Math.min(Math.max(10, e.clientY - dragOffset.y), maxY)
}

function stopDrag() {
  isDragging.value = false
  window.removeEventListener('mousemove', onDrag)
  window.removeEventListener('mouseup', stopDrag)
}

onUnmounted(() => {
  stopDrag()
})

function open(mode) {
  if (mode) displayMode.value = mode
  visible.value = true
}

function close() {
  visible.value = false
}

function toggleMode(targetMode) {
  displayMode.value = targetMode
}

defineExpose({
  open,
  close,
})
</script>

<template>
  <div v-if="visible">
    <!-- 1. 传统居中模态模式 (全屏遮罩) -->
    <div
      v-if="displayMode === 'modal'"
      class="db-modal-mask"
      @click.self="close"
    >
      <div class="db-modal-card large explain-guide-modal-card">
        <!-- 头部 -->
        <div class="modal-header">
          <div class="explain-guide-modal-title">
            <span class="guide-title-icon">
              <IconBase name="sparkle" :size="18" />
            </span>
            <div class="guide-title-text">
              <h4>EXPLAIN 执行计划深度解读指南</h4>
              <span class="guide-title-sub">对照当前查询结果，快速排查索引失效与性能瓶颈</span>
            </div>
          </div>
          <div class="guide-window-controls">
            <button
              class="window-ctrl-btn"
              title="切换为独立浮窗 (不遮挡背景，可拖拽并排查看)"
              @click="toggleMode('floating')"
            >
              🗗 独立浮窗
            </button>
            <button
              class="window-ctrl-btn"
              title="停靠在屏幕右侧抽屉"
              @click="toggleMode('drawer')"
            >
              ⫸ 侧边栏
            </button>
            <button class="modal-close" title="关闭" @click="close">✕</button>
          </div>
        </div>

        <!-- 导航与正文 -->
        <div class="explain-guide-nav">
          <button class="guide-nav-item" :class="{ active: activeTab === 'quick' }" @click="activeTab = 'quick'">
            <IconBase name="search" :size="13" />
            <span>核心速查 (4步走)</span>
          </button>
          <button class="guide-nav-item" :class="{ active: activeTab === 'type' }" @click="activeTab = 'type'">
            <IconBase name="lightning" :size="13" />
            <span>type 访问类型梯队</span>
          </button>
          <button class="guide-nav-item" :class="{ active: activeTab === 'extra' }" @click="activeTab = 'extra'">
            <IconBase name="alert" :size="13" />
            <span>Extra 关键信息与避坑</span>
          </button>
          <button class="guide-nav-item" :class="{ active: activeTab === 'cases' }" @click="activeTab = 'cases'">
            <IconBase name="star" :size="13" />
            <span>典型优化实战案例</span>
          </button>
        </div>

        <!-- 内容区域模板引用 -->
        <div class="modal-body explain-guide-body scrollable">
          <template v-if="activeTab === 'quick'">
            <div class="guide-pane-content">
              <div class="guide-banner-card">
                <div class="guide-banner-title">
                  <b>快速诊断口诀：</b>一看 <code>type</code> 是否全表，二查 <code>key</code> 是否命中，三视 <code>rows</code> 扫描行数，四避 <code>Extra</code> 临时排序。
                </div>
              </div>
              <div class="guide-step-grid">
                <div class="guide-step-card">
                  <div class="step-num-badge">1</div>
                  <div class="step-content">
                    <div class="step-title">看 <code>type</code>（访问方式）</div>
                    <div class="step-desc">
                      <span class="highlight-good">system &gt; const &gt; eq_ref &gt; ref &gt; range</span> 属于高效访问；若出现 <span class="highlight-danger">ALL</span> 或 <span class="highlight-warning">index</span> 需警惕全表扫描。
                    </div>
                  </div>
                </div>
                <div class="guide-step-card">
                  <div class="step-num-badge">2</div>
                  <div class="step-content">
                    <div class="step-title">看 <code>key</code> 与 <code>possible_keys</code></div>
                    <div class="step-desc">
                      <code>key</code> 是实际使用的索引。为 <code>NULL</code> 代表<strong>未走索引</strong>；若有候选却选了 NULL 说明优化器认为全表扫描代价更小。
                    </div>
                  </div>
                </div>
                <div class="guide-step-card">
                  <div class="step-num-badge">3</div>
                  <div class="step-content">
                    <div class="step-title">看 <code>rows</code> 与 <code>filtered</code></div>
                    <div class="step-desc">
                      <code>rows</code> 是预估扫描行数。若扫描数极大而 <code>filtered</code> 极低，说明大量行在内存过滤被白白丢弃。
                    </div>
                  </div>
                </div>
                <div class="guide-step-card">
                  <div class="step-num-badge">4</div>
                  <div class="step-content">
                    <div class="step-title">看 <code>Extra</code> 附加信息</div>
                    <div class="step-desc">
                      <span class="highlight-good">Using index</span> 代表走覆盖索引无需回表；若出现 <span class="highlight-danger">Using filesort</span> 或 <span class="highlight-danger">Using temporary</span> 则有额外排序/临时表开销。
                    </div>
                  </div>
                </div>
              </div>
              <div class="guide-sub-header">EXPLAIN 标准字段速查表</div>
              <table class="guide-table">
                <thead>
                  <tr>
                    <th style="width: 110px;">列名</th>
                    <th>作用说明</th>
                    <th style="width: 140px;">关注重点</th>
                  </tr>
                </thead>
                <tbody>
                  <tr><td><code>id</code></td><td>SELECT 查询序列号。id 越大越先执行；相同自上而下。</td><td>定位执行先后</td></tr>
                  <tr><td><code>select_type</code></td><td>查询类型：SIMPLE、PRIMARY、SUBQUERY、UNION 等。</td><td>避免深层嵌套子查询</td></tr>
                  <tr><td><code>table</code></td><td>当前行正在访问的数据表名或临时表别名。</td><td>确认瓶颈位于哪张表</td></tr>
                  <tr><td><code>type</code></td><td>访问类型，衡量 SQL 效率的<strong>关键指标</strong>。</td><td>建议达到 <code>range</code> 以上</td></tr>
                  <tr><td><code>possible_keys</code></td><td>MySQL 能够使用的候选索引列表。</td><td>检查是否命中预想索引</td></tr>
                  <tr><td><code>key</code></td><td>实际选用的索引名称。</td><td>为 NULL 代表全表扫描</td></tr>
                  <tr><td><code>key_len</code></td><td>使用的索引字节长度，反映复合索引命中字段数。</td><td>越短说明用到的前缀越少</td></tr>
                  <tr><td><code>ref</code></td><td>显示与索引比较的列或常量（如 const）。</td><td>常数为 const / 关联字段</td></tr>
                  <tr><td><code>rows</code></td><td>估计必须检查的行数。</td><td>数值越小磁盘 I/O 越低</td></tr>
                  <tr><td><code>filtered</code></td><td>满足条件的记录比例（0% ~ 100%）。</td><td>百分比越大越好</td></tr>
                  <tr><td><code>Extra</code></td><td>附加执行信息（排序、临时表、覆盖索引等）。</td><td>排除 filesort / temporary</td></tr>
                </tbody>
              </table>
            </div>
          </template>

          <template v-else-if="activeTab === 'type'">
            <div class="guide-pane-content">
              <div class="guide-type-ladder">
                <div class="ladder-item tier-system">
                  <div class="ladder-header"><span class="ladder-badge tier-best">system / const</span><span class="ladder-title">常数级访问（最快）</span></div>
                  <div class="ladder-body">主键或唯一索引与常量精确单行匹配（如 <code>WHERE id = 1</code>），直接代入常量。</div>
                </div>
                <div class="ladder-item tier-eqref">
                  <div class="ladder-header"><span class="ladder-badge tier-best">eq_ref</span><span class="ladder-title">唯一性索引多表连接（极佳）</span></div>
                  <div class="ladder-body">JOIN 关联时驱动表的一行精确对应被驱动表主键/非空唯一索引（如 <code>ON a.uid = b.id</code>）。</div>
                </div>
                <div class="ladder-item tier-ref">
                  <div class="ladder-header"><span class="ladder-badge tier-good">ref</span><span class="ladder-title">非唯一索引等值扫描（良好）</span></div>
                  <div class="ladder-body">使用普通二级索引或联合索引最左前缀等值查询（如 <code>WHERE status = 1</code>）。</div>
                </div>
                <div class="ladder-item tier-range">
                  <div class="ladder-header"><span class="ladder-badge tier-good">range</span><span class="ladder-title">索引范围扫描（良好）</span></div>
                  <div class="ladder-body">按索引检索给定范围的行（如 <code>BETWEEN</code>、<code>&gt;</code>、<code>&lt;</code>、<code>IN (...)</code>）。</div>
                </div>
                <div class="ladder-item tier-index">
                  <div class="ladder-header"><span class="ladder-badge tier-warning">index</span><span class="ladder-title">全索引树扫描（需警惕）</span></div>
                  <div class="ladder-body">遍历整棵二级索引树。虽然走覆盖索引无需回表，但仍需扫完全部节点。</div>
                </div>
                <div class="ladder-item tier-all">
                  <div class="ladder-header"><span class="ladder-badge tier-danger">ALL</span><span class="ladder-title">全表扫描（性能风险 / 必须优化）</span></div>
                  <div class="ladder-body">从头到尾遍历整张表，数据量大时耗时暴增，高并发极易卡死，强烈建议建立索引！</div>
                </div>
              </div>
            </div>
          </template>

          <template v-else-if="activeTab === 'extra'">
            <div class="guide-pane-content">
              <div class="extra-card-list">
                <div class="extra-item card-good">
                  <div class="extra-tag-wrap"><span class="extra-badge good">Using index</span><span class="extra-level good">🟢 极大性能提升</span></div>
                  <div class="extra-desc"><strong>覆盖索引</strong>：查询的所有列均在二级索引树中，<strong>完全无需回表查主表</strong>。</div>
                </div>
                <div class="extra-item card-good">
                  <div class="extra-tag-wrap"><span class="extra-badge good">Using index condition</span><span class="extra-level good">🟢 引擎层下推</span></div>
                  <div class="extra-desc"><strong>索引下推（ICP）</strong>：在引擎层先利用索引包含的其他列过滤，减少回表次数。</div>
                </div>
                <div class="extra-item card-warning">
                  <div class="extra-tag-wrap"><span class="extra-badge warning">Using where</span><span class="extra-level warning">🟡 正常表现</span></div>
                  <div class="extra-desc">存储引擎拉取数据后，在 Server 层对结果再进行一次条件过滤。</div>
                </div>
                <div class="extra-item card-danger">
                  <div class="extra-tag-wrap"><span class="extra-badge danger">Using filesort</span><span class="extra-level danger">🔴 额外外部排序</span></div>
                  <div class="extra-desc">MySQL 无法直接利用索引顺序输出结果，必须在内存或临时文件中再次排序运算。</div>
                  <div class="extra-solution">💡 <b>优化秘诀：</b>建立联合索引，例如 <code>WHERE</code> 等值列在前，<code>ORDER BY</code> 排序字段在后：<code>(status, create_time)</code>。</div>
                </div>
                <div class="extra-item card-danger">
                  <div class="extra-tag-wrap"><span class="extra-badge danger">Using temporary</span><span class="extra-level danger">🔴 临时表开销</span></div>
                  <div class="extra-desc">创建了内部临时表（常见于 GROUP BY 或 DISTINCT 字段无可用索引）。</div>
                  <div class="extra-solution">💡 <b>优化秘诀：</b>确保 GROUP BY 或 ORDER BY 的列拥有可用索引。</div>
                </div>
              </div>
            </div>
          </template>

          <template v-else-if="activeTab === 'cases'">
            <div class="guide-pane-content">
              <div class="case-card">
                <div class="case-header"><span class="case-badge danger">案例 1</span><span class="case-title">隐式类型转换导致全表扫描（索引失效）</span></div>
                <div class="case-body">
                  <div class="case-problem"><code>SELECT * FROM users WHERE phone = 13800000000;</code>（phone 为 VARCHAR）</div>
                  <div class="case-solution"><b>解决：</b>数字与字符串比较触发隐式函数使索引失效，加上单引号 <code>phone = '13800000000'</code> 即可恢复走 <code>ref</code> 索引。</div>
                </div>
              </div>
              <div class="case-card">
                <div class="case-header"><span class="case-badge warning">案例 2</span><span class="case-title">ORDER BY 未能利用索引触发 filesort</span></div>
                <div class="case-body">
                  <div class="case-problem"><code>SELECT id, order_no, create_time FROM orders WHERE user_id = 101 ORDER BY create_time DESC;</code></div>
                  <div class="case-solution"><b>解决：</b>创建联合索引 <code>(user_id, create_time)</code>，直接利用索引物理顺序输出，消除 filesort。</div>
                </div>
              </div>
              <div class="case-card">
                <div class="case-header"><span class="case-badge good">案例 3</span><span class="case-title">利用覆盖索引改写深度分页</span></div>
                <div class="case-body">
                  <div class="case-solution"><b>改写：</b><code>SELECT l.* FROM logs l JOIN (SELECT id FROM logs ORDER BY id LIMIT 1000000, 20) t ON l.id = t.id;</code><br>先走索引只查主键，避免百万级无用数据回表。</div>
                </div>
              </div>
            </div>
          </template>
        </div>

        <div class="modal-footer explain-guide-footer">
          <span class="guide-footer-tip">💡 提示：可以在 SQL 控制台直接对照本指南调整 WHERE、JOIN 或 ORDER BY 语句后重新点击「执行 EXPLAIN」验证。</span>
          <button class="tb-btn primary" @click="close">关闭</button>
        </div>
      </div>
    </div>

    <!-- 2. 独立可拖拽浮动窗模式 (不产生遮罩、支持自由拖动、并排对照) -->
    <div
      v-else-if="displayMode === 'floating'"
      class="explain-floating-window"
      :style="{ left: `${windowPos.x}px`, top: `${windowPos.y}px` }"
    >
      <div class="explain-guide-modal-card in-floating">
        <div class="modal-header draggable-header" @mousedown="startDrag">
          <div class="explain-guide-modal-title">
            <span class="guide-title-icon">💡</span>
            <div class="guide-title-text">
              <h4>EXPLAIN 解读指南 (独立浮窗)</h4>
              <span class="guide-title-sub">按住标题栏拖动，与下方查询结果并排对照</span>
            </div>
          </div>
          <div class="guide-window-controls">
            <button
              class="window-ctrl-btn"
              title="停靠在屏幕右侧抽屉"
              @click="toggleMode('drawer')"
            >
              ⫸ 侧栏
            </button>
            <button
              class="window-ctrl-btn"
              title="全屏居中沉浸查看"
              @click="toggleMode('modal')"
            >
              ⛶ 居中
            </button>
            <button class="modal-close" title="关闭" @click="close">✕</button>
          </div>
        </div>

        <!-- 导航 -->
        <div class="explain-guide-nav">
          <button class="guide-nav-item" :class="{ active: activeTab === 'quick' }" @click="activeTab = 'quick'">
            <IconBase name="search" :size="13" />
            <span>核心速查 (4步)</span>
          </button>
          <button class="guide-nav-item" :class="{ active: activeTab === 'type' }" @click="activeTab = 'type'">
            <IconBase name="lightning" :size="13" />
            <span>type 梯队</span>
          </button>
          <button class="guide-nav-item" :class="{ active: activeTab === 'extra' }" @click="activeTab = 'extra'">
            <IconBase name="alert" :size="13" />
            <span>Extra 避坑</span>
          </button>
          <button class="guide-nav-item" :class="{ active: activeTab === 'cases' }" @click="activeTab = 'cases'">
            <IconBase name="star" :size="13" />
            <span>优化案例</span>
          </button>
        </div>

        <!-- 正文 -->
        <div class="modal-body explain-guide-body scrollable">
          <template v-if="activeTab === 'quick'">
            <div class="guide-pane-content">
              <div class="guide-banner-card">
                <b>快速口诀：</b>一看 <code>type</code> 是否全表，二查 <code>key</code> 是否命中，三视 <code>rows</code> 扫描行数，四避 <code>Extra</code> 临时排序。
              </div>
              <div class="guide-step-grid compact">
                <div class="guide-step-card">
                  <div class="step-num-badge">1</div>
                  <div class="step-content">
                    <div class="step-title">看 <code>type</code> 访问方式</div>
                    <div class="step-desc"><span class="highlight-good">const &gt; ref &gt; range</span> 优良；警惕 <span class="highlight-danger">ALL</span> 全表扫描。</div>
                  </div>
                </div>
                <div class="guide-step-card">
                  <div class="step-num-badge">2</div>
                  <div class="step-content">
                    <div class="step-title">看 <code>key</code> 命中索引</div>
                    <div class="step-desc">为 <code>NULL</code> 代表<strong>没有使用索引</strong>。</div>
                  </div>
                </div>
                <div class="guide-step-card">
                  <div class="step-num-badge">3</div>
                  <div class="step-content">
                    <div class="step-title">看 <code>rows</code> 预估扫描行数</div>
                    <div class="step-desc">数值越小越好；<code>filtered</code> 越高越有效。</div>
                  </div>
                </div>
                <div class="guide-step-card">
                  <div class="step-num-badge">4</div>
                  <div class="step-content">
                    <div class="step-title">看 <code>Extra</code> 附加信息</div>
                    <div class="step-desc"><span class="highlight-good">Using index</span> 极佳；避开 <span class="highlight-danger">filesort / temporary</span>。</div>
                  </div>
                </div>
              </div>
              <div class="guide-sub-header">EXPLAIN 字段速查</div>
              <table class="guide-table">
                <thead><tr><th>列名</th><th>作用</th><th>关注重点</th></tr></thead>
                <tbody>
                  <tr><td><code>type</code></td><td>访问/关联类型</td><td>尽量达到 <code>range</code> 以上，避免 ALL</td></tr>
                  <tr><td><code>key</code></td><td>实际使用的索引名</td><td>NULL 说明全表扫描未走索引</td></tr>
                  <tr><td><code>rows</code></td><td>预估检查行数</td><td>数值越小磁盘 I/O 越少</td></tr>
                  <tr><td><code>Extra</code></td><td>排序与临时表等细节</td><td>警惕 Using filesort / temporary</td></tr>
                </tbody>
              </table>
            </div>
          </template>

          <template v-else-if="activeTab === 'type'">
            <div class="guide-pane-content">
              <div class="guide-type-ladder">
                <div class="ladder-item tier-system">
                  <div class="ladder-header"><span class="ladder-badge tier-best">system / const</span><span class="ladder-title">主键/唯一索引等值（最快）</span></div>
                  <div class="ladder-body">例如 <code>WHERE id = 1</code>，直接以常数读取单行。</div>
                </div>
                <div class="ladder-item tier-eqref">
                  <div class="ladder-header"><span class="ladder-badge tier-best">eq_ref</span><span class="ladder-title">唯一性索引多表连接（极佳）</span></div>
                  <div class="ladder-body">JOIN 关联列为被驱动表的主键或唯一索引（例如 <code>ON a.uid = b.id</code>）。</div>
                </div>
                <div class="ladder-item tier-ref">
                  <div class="ladder-header"><span class="ladder-badge tier-good">ref</span><span class="ladder-title">非唯一普通索引等值（良好）</span></div>
                  <div class="ladder-body">匹配普通索引（例如 <code>WHERE status = 1</code>）。</div>
                </div>
                <div class="ladder-item tier-range">
                  <div class="ladder-header"><span class="ladder-badge tier-good">range</span><span class="ladder-title">索引范围扫描（良好）</span></div>
                  <div class="ladder-body">使用索引检索范围（<code>&gt;</code>、<code>&lt;</code>、<code>BETWEEN</code>、<code>IN</code>）。</div>
                </div>
                <div class="ladder-item tier-index">
                  <div class="ladder-header"><span class="ladder-badge tier-warning">index</span><span class="ladder-title">全索引扫描（警惕）</span></div>
                  <div class="ladder-body">遍历整棵索引树，虽免回表但仍需全扫。</div>
                </div>
                <div class="ladder-item tier-all">
                  <div class="ladder-header"><span class="ladder-badge tier-danger">ALL</span><span class="ladder-title">全表扫描（🚨 必须优化）</span></div>
                  <div class="ladder-body">磁盘扫描整张表，数据量大时必成瓶颈，必须为 WHERE/JOIN 条件建索引！</div>
                </div>
              </div>
            </div>
          </template>

          <template v-else-if="activeTab === 'extra'">
            <div class="guide-pane-content">
              <div class="extra-card-list">
                <div class="extra-item card-good">
                  <div class="extra-tag-wrap"><span class="extra-badge good">Using index</span><span class="extra-level good">🟢 覆盖索引（无需回表）</span></div>
                  <div class="extra-desc">所需列全部包含在索引树内，极大降低 I/O 开销。</div>
                </div>
                <div class="extra-item card-danger">
                  <div class="extra-tag-wrap"><span class="extra-badge danger">Using filesort</span><span class="extra-level danger">🔴 额外外部排序</span></div>
                  <div class="extra-desc">需在内存或临时文件再次排序。💡 建立联合索引 <code>(where字段, order_by字段)</code> 可彻底消除。</div>
                </div>
                <div class="extra-item card-danger">
                  <div class="extra-tag-wrap"><span class="extra-badge danger">Using temporary</span><span class="extra-level danger">🔴 内部临时表开销</span></div>
                  <div class="extra-desc">常见于 GROUP BY 字段无索引，需创建中间表计算。💡 给 GROUP BY 关联列建索引消除。</div>
                </div>
              </div>
            </div>
          </template>

          <template v-else-if="activeTab === 'cases'">
            <div class="guide-pane-content">
              <div class="case-card">
                <div class="case-header"><span class="case-badge danger">案例 1</span><span class="case-title">隐式转换导致索引失效</span></div>
                <div class="case-body">
                  <code>phone = 138...</code> 使得 VARCHAR 索引失效。加上单引号 <code>phone = '138...'</code> 即刻恢复索引。
                </div>
              </div>
              <div class="case-card">
                <div class="case-header"><span class="case-badge warning">案例 2</span><span class="case-title">联合索引消除 Using filesort</span></div>
                <div class="case-body">
                  <code>WHERE user_id = 101 ORDER BY create_time DESC</code>：建复合索引 <code>(user_id, create_time)</code> 消除 filesort 排序。
                </div>
              </div>
            </div>
          </template>
        </div>

        <div class="modal-footer explain-guide-footer">
          <span class="guide-footer-tip">✨ 浮窗可按住顶部任意拖动</span>
          <button class="tb-btn small" @click="close">关闭</button>
        </div>
      </div>
    </div>

    <!-- 3. 右侧侧边栏抽屉模式 -->
    <div
      v-else-if="displayMode === 'drawer'"
      class="explain-drawer-window"
    >
      <div class="explain-guide-modal-card in-drawer">
        <div class="modal-header">
          <div class="explain-guide-modal-title">
            <span class="guide-title-icon">💡</span>
            <div class="guide-title-text">
              <h4>EXPLAIN 深度解读 (右侧栏)</h4>
              <span class="guide-title-sub">对照左侧结果边看边调</span>
            </div>
          </div>
          <div class="guide-window-controls">
            <button class="window-ctrl-btn" title="切回独立浮窗" @click="toggleMode('floating')">🗗 浮窗</button>
            <button class="window-ctrl-btn" title="居中模态" @click="toggleMode('modal')">⛶ 居中</button>
            <button class="modal-close" title="收起" @click="close">✕</button>
          </div>
        </div>

        <div class="explain-guide-nav">
          <button class="guide-nav-item" :class="{ active: activeTab === 'quick' }" @click="activeTab = 'quick'">
            <IconBase name="search" :size="12" />
            <span>速查</span>
          </button>
          <button class="guide-nav-item" :class="{ active: activeTab === 'type' }" @click="activeTab = 'type'">
            <IconBase name="lightning" :size="12" />
            <span>type</span>
          </button>
          <button class="guide-nav-item" :class="{ active: activeTab === 'extra' }" @click="activeTab = 'extra'">
            <IconBase name="alert" :size="12" />
            <span>Extra</span>
          </button>
          <button class="guide-nav-item" :class="{ active: activeTab === 'cases' }" @click="activeTab = 'cases'">
            <IconBase name="star" :size="12" />
            <span>案例</span>
          </button>
        </div>

        <div class="modal-body explain-guide-body scrollable">
          <template v-if="activeTab === 'quick'">
            <div class="guide-pane-content">
              <div class="guide-banner-card"><b>口诀：</b>一看 type，二查 key，三视 rows，四避 Extra。</div>
              <table class="guide-table">
                <thead><tr><th>列名</th><th>重点</th></tr></thead>
                <tbody>
                  <tr><td><code>type</code></td><td><code>const &gt; ref &gt; range</code> 较好；警惕 <code>ALL</code> 全表扫描</td></tr>
                  <tr><td><code>key</code></td><td>为 <code>NULL</code> 代表未走索引</td></tr>
                  <tr><td><code>rows</code></td><td>预估扫描行数，越少越好</td></tr>
                  <tr><td><code>Extra</code></td><td><code>Using index</code> 极佳；排除 <code>filesort / temporary</code></td></tr>
                </tbody>
              </table>
            </div>
          </template>
          <template v-else-if="activeTab === 'type'">
            <div class="guide-pane-content">
              <div class="guide-type-ladder">
                <div class="ladder-item tier-system"><span class="ladder-badge tier-best">const</span> 主键/唯一索引等值</div>
                <div class="ladder-item tier-eqref"><span class="ladder-badge tier-best">eq_ref</span> JOIN 唯一关联</div>
                <div class="ladder-item tier-ref"><span class="ladder-badge tier-good">ref</span> 普通索引等值</div>
                <div class="ladder-item tier-range"><span class="ladder-badge tier-good">range</span> 范围扫描</div>
                <div class="ladder-item tier-index"><span class="ladder-badge tier-warning">index</span> 遍历索引树</div>
                <div class="ladder-item tier-all"><span class="ladder-badge tier-danger">ALL</span> 🚨 全表扫描（必须优化）</div>
              </div>
            </div>
          </template>
          <template v-else-if="activeTab === 'extra'">
            <div class="guide-pane-content">
              <div class="extra-item card-good"><b>Using index：</b>覆盖索引无需回表。</div>
              <div class="extra-item card-danger"><b>Using filesort：</b>额外外部排序，需建立复合索引消除。</div>
              <div class="extra-item card-danger"><b>Using temporary：</b>内部临时表，需给 GROUP BY 字段建索引。</div>
            </div>
          </template>
          <template v-else-if="activeTab === 'cases'">
            <div class="guide-pane-content">
              <div class="case-card"><b>隐式转换：</b>字符串列勿传数字，避免索引失效。</div>
              <div class="case-card"><b>联合索引：</b><code>(where列, order列)</code> 消除 filesort。</div>
            </div>
          </template>
        </div>

        <div class="modal-footer explain-guide-footer">
          <button class="tb-btn small primary ml-auto" @click="close">收起</button>
        </div>
      </div>
    </div>
  </div>
</template>
