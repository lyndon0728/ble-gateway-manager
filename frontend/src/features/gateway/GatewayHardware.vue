<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { api } from '../../lib/api'
import { dateTime } from '../../lib/format'
import { enc, errorText, isPoeR4B, type Page, type Row } from './utils'

const props = defineProps<{ gateway: Row }>()
const inventory = ref<Row[]>([])
const network = ref<Row>()
const problem = ref('')
const busy = ref(false)
const isR4B = computed(() => isPoeR4B(props.gateway))
const reported = computed(() => Array.isArray(props.gateway.availableCapabilities))
const links: Record<string,string> = { ETHERNET: '以太网', WIFI_STA: 'Wi-Fi STA', NONE: '无活动接口' }
const evidence: Record<string,string> = { UNKNOWN: '未知', VERSION_ONLY: '仅版本', CONFIRMED_ARTIFACT: '已确认镜像' }
const components = computed(() => (['GATEWAY', 'NRF54'] as const).map(component =>
  inventory.value.find(row => row.component === component) || { component }))
function availability(name: string) {
  if (!reported.value) return '未收到运行能力'
  return props.gateway.availableCapabilities.includes(name) ? '可用' : '当前不可用'
}

watch(() => props.gateway.gatewayId, async (id, _, cleanUp) => {
  let current = true
  cleanUp(() => { current = false })
  inventory.value = []
  network.value = undefined
  problem.value = ''
  busy.value = true
  const base = '/api/v1/gateways/' + enc(id)
  const [state, images] = await Promise.allSettled([
    api<Row>(base + '/network-state'), api<Page>(base + '/components'),
  ])
  if (!current) return
  const errors: string[] = []
  if (state.status === 'fulfilled') network.value = state.value
  else if (state.reason?.status !== 404) errors.push(errorText(state.reason))
  if (images.status === 'fulfilled') inventory.value = images.value.items
  else errors.push(errorText(images.reason))
  problem.value = errors.join(' · ')
  busy.value = false
}, { immediate: true })
</script>

<template>
  <section v-loading="busy" class="hardware">
    <h3>网络与组件</h3>
    <el-alert v-if="problem" :title="problem" type="warning" :closable="false" />
    <p v-if="isR4B">R4B · PoE 网关 · CH390 以太网 · AT2401C 射频前端</p>
    <el-descriptions :column="2" border>
      <el-descriptions-item label="以太网能力">{{ availability('NETWORK_ETHERNET') }}</el-descriptions-item>
      <el-descriptions-item label="Wi-Fi 能力">{{ availability('NETWORK_WIFI_STA') }}</el-descriptions-item>
      <el-descriptions-item label="最近上报的上行接口">{{ links[network?.activeInterface] || network?.activeInterface || '未上报' }}</el-descriptions-item>
      <el-descriptions-item v-if="isR4B" label="供电来源">设备未提供电源检测数据</el-descriptions-item>
    </el-descriptions>
    <el-table :data="components" size="small">
      <el-table-column label="组件" min-width="105"><template #default="{row}">{{ row.component === 'GATEWAY' ? 'ESP32-S3' : 'nRF54L15' }}</template></el-table-column>
      <el-table-column label="上报版本" min-width="90"><template #default="{row}">{{ row.firmwareVersion || '—' }}</template></el-table-column>
      <el-table-column label="镜像证据" min-width="110"><template #default="{row}">{{ evidence[row.evidenceLevel] || '未上报' }}</template></el-table-column>
      <el-table-column label="证据接收时间" min-width="155"><template #default="{row}">{{ row.evidenceReceivedAt ? dateTime(row.evidenceReceivedAt) : '—' }}</template></el-table-column>
    </el-table>
  </section>
</template>

<style scoped>
.hardware { margin-top: 24px }
h3 { margin-bottom: 12px }
p { color: #475569; font-size: 14px }
.el-table { margin-top: 14px }
</style>
