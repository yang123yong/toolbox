<!-- 表结构只读查看标签页组件：负责只读展示字段清单、索引定义及建表 DDL 语句复制 -->
<template>
            <!-- 场景 2：表结构与 DDL Tab (type: 'table-schema') -->
            <div
              class="tab-pane table-schema-pane"
            >
              <div class="schema-container">
                <div class="schema-section">
                  <h4 class="section-title">字段定义 (Columns)</h4>
                  <table class="schema-table">
                    <thead>
                      <tr>
                        <th>字段名</th>
                        <th>数据类型</th>
                        <th>主键</th>
                        <th>允许 NULL</th>
                        <th>自增</th>
                        <th>默认值</th>
                        <th>注释</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="col in currentTab.schema?.columns || []" :key="col.name">
                        <td><b>{{ col.name }}</b></td>
                        <td><code>{{ col.type }}</code></td>
                        <td><span v-if="col.isPrimaryKey" class="badge-pk">PRIMARY</span></td>
                        <td>{{ col.isNullable ? 'YES' : 'NO' }}</td>
                        <td>{{ col.isAutoInc ? 'YES' : '' }}</td>
                        <td>{{ col.defaultVal || '-' }}</td>
                        <td>{{ col.comment || '-' }}</td>
                      </tr>
                    </tbody>
                  </table>
                </div>

                <div v-if="currentTab.schema?.indexes?.length" class="schema-section">
                  <h4 class="section-title">索引定义 (Indexes)</h4>
                  <table class="schema-table">
                    <thead>
                      <tr>
                        <th>索引名</th>
                        <th>包含字段</th>
                        <th>唯一索引</th>
                        <th>主键索引</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="idx in currentTab.schema.indexes" :key="idx.name">
                        <td>{{ idx.name }}</td>
                        <td><code>{{ idx.columns.join(', ') }}</code></td>
                        <td>{{ idx.isUnique ? 'YES' : 'NO' }}</td>
                        <td>{{ idx.isPrimary ? 'YES' : 'NO' }}</td>
                      </tr>
                    </tbody>
                  </table>
                </div>

                <div v-if="currentTab.schema?.ddl" class="schema-section">
                  <div class="ddl-header">
                    <h4 class="section-title">建表语句 (DDL)</h4>
                    <button class="tb-btn small" @click="copy(currentTab.schema.ddl); showToast('已复制建表 DDL', 'success')">
                      <IconBase name="copy" :size="12" />
                      <span>复制 DDL</span>
                    </button>
                  </div>
                  <pre class="ddl-block"><code>{{ currentTab.schema.ddl }}</code></pre>
                </div>
              </div>
            </div>
</template>

<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  currentTab: { type: Object, required: true },
  copy: { type: Function, required: true },
  showToast: { type: Function, required: true },
})
</script>
