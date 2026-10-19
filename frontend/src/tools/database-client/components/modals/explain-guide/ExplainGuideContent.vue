<!-- EXPLAIN 执行计划解读正文组件：涵盖核心速查、type梯队、Extra避坑指南及典型优化案例 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  activeTab: {
    type: String,
    default: 'quick',
  },
})
</script>

<template>
  <div class="modal-body explain-guide-body scrollable">
    <!-- 1. 核心速查 (4步走) -->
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

    <!-- 2. type 梯队 -->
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

    <!-- 3. Extra 关键信息与避坑 -->
    <template v-else-if="activeTab === 'extra'">
      <div class="guide-pane-content">
        <div class="extra-card-list">
          <div class="extra-item card-good">
            <div class="extra-tag-wrap"><span class="extra-badge good">Using index</span><span class="extra-level good"><IconBase name="check-circle" :size="12" /> 极大性能提升</span></div>
            <div class="extra-desc"><strong>覆盖索引</strong>：查询的所有列均在二级索引树中，<strong>完全无需回表查主表</strong>。</div>
          </div>
          <div class="extra-item card-good">
            <div class="extra-tag-wrap"><span class="extra-badge good">Using index condition</span><span class="extra-level good"><IconBase name="check-circle" :size="12" /> 引擎层下推</span></div>
            <div class="extra-desc"><strong>索引下推（ICP）</strong>：在引擎层先利用索引包含的其他列过滤，减少回表次数。</div>
          </div>
          <div class="extra-item card-warning">
            <div class="extra-tag-wrap"><span class="extra-badge warning">Using where</span><span class="extra-level warning"><IconBase name="alert-circle" :size="12" /> 正常表现</span></div>
            <div class="extra-desc">存储引擎拉取数据后，在 Server 层对结果再进行一次条件过滤。</div>
          </div>
          <div class="extra-item card-danger">
            <div class="extra-tag-wrap"><span class="extra-badge danger">Using filesort</span><span class="extra-level danger"><IconBase name="alert" :size="12" /> 额外外部排序</span></div>
            <div class="extra-desc">MySQL 无法直接利用索引顺序输出结果，必须在内存或临时文件中再次排序运算。</div>
            <div class="extra-solution"><IconBase name="sparkle" :size="12" class="solution-sparkle" /> <b>优化秘诀：</b>建立联合索引，例如 <code>WHERE</code> 等值列在前，<code>ORDER BY</code> 排序字段在后：<code>(status, create_time)</code>。</div>
          </div>
          <div class="extra-item card-danger">
            <div class="extra-tag-wrap"><span class="extra-badge danger">Using temporary</span><span class="extra-level danger"><IconBase name="alert" :size="12" /> 临时表开销</span></div>
            <div class="extra-desc">创建了内部临时表（常见于 GROUP BY 或 DISTINCT 字段无可用索引）。</div>
            <div class="extra-solution"><IconBase name="sparkle" :size="12" class="solution-sparkle" /> <b>优化秘诀：</b>确保 GROUP BY 或 ORDER BY 的列拥有可用索引。</div>
          </div>
        </div>
      </div>
    </template>

    <!-- 4. 优化案例 -->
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
</template>
