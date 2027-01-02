<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import type { ArchiveEntry, ArchiveStatus, ChartView, OutcomeKey } from '../types'
import { fetchChart, fetchChartList } from '../api'
import type { ChartSummary } from '../api'
import GameArchiveDetail from './GameArchiveDetail.vue'

interface ReviewPatch {
  outcome?: OutcomeKey | ''
  outcome_note?: string
}

const props = defineProps<{ entries: ArchiveEntry[]; notice?: string }>()
const emit = defineEmits<{
  (e: 'open', entry: ArchiveEntry): void
  (e: 'followup', entry: ArchiveEntry): void
  (e: 'restore', chart: ChartView): void
  (e: 'import', file: File): void
  (e: 'cast'): void
  (e: 'home'): void
  (e: 'delete', entry: ArchiveEntry): void
  (e: 'clear'): void
  (e: 'export'): void
  (e: 'review', entry: ArchiveEntry, patch: ReviewPatch): void
}>()

type FilterKey = 'all' | 'ai' | 'offline' | 'pending' | 'error'

const query = ref('')
const filter = ref<FilterKey>('all')
const selectedId = ref('')
const pendingDeleteId = ref('')
const confirmClear = ref(false)

const serverOpen = ref(false)
const serverLoading = ref(false)
const serverError = ref('')
const serverList = ref<ChartSummary[]>([])
const restoringId = ref('')
const importInput = ref<HTMLInputElement | null>(null)

function triggerImport() {
  importInput.value?.click()
}

function onImportFile(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (file) emit('import', file)
  input.value = ''
}

const serverItems = computed(() =>
  serverList.value.filter((item) => !props.entries.some((entry) => entry.chart_id === item.chart_id))
)

async function toggleServer() {
  if (serverOpen.value) {
    serverOpen.value = false
    return
  }
  serverOpen.value = true
  if (serverList.value.length || serverLoading.value) return
  serverLoading.value = true
  serverError.value = ''
  try {
    const data = await fetchChartList(100)
    serverList.value = data.items
  } catch (e) {
    serverError.value = e instanceof Error ? e.message : '本机盘面读取失败'
  } finally {
    serverLoading.value = false
  }
}

async function restoreFromServer(item: ChartSummary) {
  if (restoringId.value) return
  restoringId.value = item.chart_id
  serverError.value = ''
  try {
    const chart = await fetchChart(item.chart_id)
    emit('restore', chart)
  } catch (e) {
    serverError.value = e instanceof Error ? e.message : '盘面读取失败'
  } finally {
    restoringId.value = ''
  }
}

const PENDING_OPEN_KEY = 'mingyun.pending-open'

function openPendingEntry() {
  let chartId = ''
  try {
    chartId = window.sessionStorage.getItem(PENDING_OPEN_KEY) || ''
  } catch {
    return
  }
  if (!chartId) return
  const entry = props.entries.find((item) => item.chart_id === chartId)
  if (!entry) {
    // 条目可能还没从 localStorage 载入；等 entries 变化再看一次。
    if (props.entries.length) {
      try {
        window.sessionStorage.removeItem(PENDING_OPEN_KEY)
      } catch {
        // 清不掉也不影响本次导航。
      }
    }
    return
  }
  try {
    window.sessionStorage.removeItem(PENDING_OPEN_KEY)
  } catch {
    // 清不掉也不影响打开。
  }
  emit('open', entry)
}

onMounted(openPendingEntry)
watch(() => props.entries.length, openPendingEntry)

const filters: { key: FilterKey; label: string }[] = [
  { key: 'all', label: '全部' },
  { key: 'ai', label: 'AI 解读' },
  { key: 'offline', label: '离线摘要' },
  { key: 'pending', label: '待解读' },
  { key: 'error', label: '失败' }
]

function statusOf(entry: ArchiveEntry): ArchiveStatus {
  if (entry.status) return entry.status
  if (entry.reading) return 'done'
  if (entry.reading_error) return 'error'
  return 'pending'
}

function statusLabel(entry: ArchiveEntry): string {
  const status = statusOf(entry)
  if (status === 'error') return '解读失败'
  if (status === 'reading') return '解读中'
  if (status === 'pending') return '待解读'
  if (entry.mode === 'offline') return '离线摘要'
  return entry.model || 'AI 解读'
}

function statusClass(entry: ArchiveEntry): string {
  const status = statusOf(entry)
  if (status === 'error') return 'is-error'
  if (status === 'pending' || status === 'reading') return 'is-pending'
  if (entry.mode === 'offline') return 'is-offline'
  return 'is-ai'
}

function methodName(method?: string): string {
  switch (method) {
    case 'daliuren':
      return '大六壬'
    case 'ziwei':
      return '紫微'
    case 'xiaoliuren':
      return '小六壬'
    case 'meihua':
      return '梅花'
    case 'qimen':
      return '奇门'
    case 'bazi':
      return '八字'
    default:
      return '六爻'
  }
}

function methodLabel(entry: ArchiveEntry): string {
  return methodName(entry.method || entry.chart.method)
}

function titleOf(entry: ArchiveEntry): string {
  if (entry.title) return entry.title
  if (entry.gua_name) return entry.gua_name
  const payload = entry.chart.payload
  switch (entry.method || entry.chart.method) {
    case 'daliuren':
      return payload && 'ke_ti' in payload ? payload.ke_ti : '大六壬课'
    case 'ziwei':
      return payload && 'wu_xing_ju' in payload
        ? `${payload.ming_gong}宫 · ${payload.wu_xing_ju}`
        : '紫微命盘'
    case 'xiaoliuren':
      return payload && 'final_palace' in payload ? `小六壬 · ${payload.final_palace.name}` : '小六壬课'
    case 'meihua':
      return payload && 'ben_gua' in payload ? `梅花 · ${payload.ben_gua.name}` : '梅花卦'
    case 'qimen':
      return payload && 'zhi_fu' in payload ? `奇门 · ${payload.dun}${payload.ju}局` : '奇门局'
    case 'bazi':
      return payload && 'day_master' in payload ? `八字 · ${payload.day_master}${payload.day_master_wu_xing}日主` : '八字命盘'
    default:
      return '未名盘'
  }
}

function subtitleOf(entry: ArchiveEntry): string {
  if (entry.subtitle) return entry.subtitle
  if (entry.changed_gua) return '之 ' + entry.changed_gua
  return methodLabel(entry)
}

const OUTCOME_LABELS: Record<OutcomeKey, string> = {
  hit: '应',
  partial: '半应',
  miss: '不应',
  pending: '未应'
}

function outcomeLabel(entry: ArchiveEntry): string {
  return entry.outcome ? OUTCOME_LABELS[entry.outcome] ?? '' : ''
}

interface MethodStat {
  method: string
  label: string
  total: number
  hit: number
  partial: number
  miss: number
  pending: number
  unmarked: number
}

const methodStats = computed<MethodStat[]>(() => {
  const map = new Map<string, MethodStat>()
  for (const entry of props.entries) {
    const key = entry.method || entry.chart.method || 'liuyao'
    let stat = map.get(key)
    if (!stat) {
      stat = { method: key, label: methodName(key), total: 0, hit: 0, partial: 0, miss: 0, pending: 0, unmarked: 0 }
      map.set(key, stat)
    }
    stat.total += 1
    if (entry.outcome === 'hit') stat.hit += 1
    else if (entry.outcome === 'partial') stat.partial += 1
    else if (entry.outcome === 'miss') stat.miss += 1
    else if (entry.outcome === 'pending') stat.pending += 1
    else stat.unmarked += 1
  }
  return [...map.values()].sort((a, b) => b.total - a.total || a.label.localeCompare(b.label, 'zh-CN'))
})

const reviewTotals = computed(() => {
  const totals = { hit: 0, partial: 0, miss: 0, pending: 0, unmarked: 0 }
  for (const stat of methodStats.value) {
    totals.hit += stat.hit
    totals.partial += stat.partial
    totals.miss += stat.miss
    totals.pending += stat.pending
    totals.unmarked += stat.unmarked
  }
  return totals
})

const verifiedTotal = computed(() => reviewTotals.value.hit + reviewTotals.value.partial + reviewTotals.value.miss)

function hasVerified(stat: MethodStat): boolean {
  return stat.hit + stat.partial + stat.miss > 0
}

/** 应验率：半应按半个计入已出结果（应 + 半应 + 不应）的占比。 */
function verifyRateText(stat: MethodStat): string {
  const verified = stat.hit + stat.partial + stat.miss
  if (!verified) return '—'
  const rate = ((stat.hit + stat.partial * 0.5) / verified) * 100
  return `${Math.round(rate)}%`
}

function followupCount(entry: ArchiveEntry): number {
  return (entry.followups ?? []).filter(
    (turn) => turn.role === 'assistant' && turn.status === 'done'
  ).length
}

function formatTime(iso: string): string {
  if (!iso) return ''
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ''
  return date.toLocaleString('zh-CN', {
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false
  })
}

function formatFullTime(iso: string): string {
  if (!iso) return ''
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ''
  return date.toLocaleString('zh-CN', { hour12: false })
}

const counts = computed<Record<FilterKey, number>>(() => {
  const result: Record<FilterKey, number> = { all: props.entries.length, ai: 0, offline: 0, pending: 0, error: 0 }
  for (const entry of props.entries) {
    const status = statusOf(entry)
    if (status === 'error') {
      result.error += 1
    } else if (status === 'pending' || status === 'reading') {
      result.pending += 1
    } else if (entry.mode === 'offline') {
      result.offline += 1
    } else {
      result.ai += 1
    }
  }
  return result
})

const filteredEntries = computed(() => {
  const keyword = query.value.trim().toLowerCase()
  return props.entries.filter((entry) => {
    const status = statusOf(entry)
    if (filter.value === 'ai' && !(status === 'done' && entry.mode === 'ai')) return false
    if (filter.value === 'offline' && !(status === 'done' && entry.mode === 'offline')) return false
    if (filter.value === 'pending' && !(status === 'pending' || status === 'reading')) return false
    if (filter.value === 'error' && status !== 'error') return false
    if (!keyword) return true
    const haystack = [
      entry.question,
      entry.title,
      entry.gua_name,
      entry.subtitle,
      entry.changed_gua,
      entry.method,
      entry.topic_label,
      entry.model,
      entry.reading,
      ...(entry.followups ?? []).map((turn) => turn.content)
    ]
      .join(' ')
      .toLowerCase()
    return haystack.includes(keyword)
  })
})

const selectedEntry = computed(
  () => filteredEntries.value.find((entry) => entry.chart_id === selectedId.value) || null
)

function selectEntry(entry: ArchiveEntry) {
  confirmClear.value = false
  if (selectedId.value === entry.chart_id) {
    selectedId.value = ''
    pendingDeleteId.value = ''
    return
  }
  selectedId.value = entry.chart_id
  pendingDeleteId.value = ''
}

function requestDelete(entry: ArchiveEntry) {
  if (pendingDeleteId.value === entry.chart_id) {
    emit('delete', entry)
    pendingDeleteId.value = ''
    selectedId.value = ''
    return
  }
  pendingDeleteId.value = entry.chart_id
  confirmClear.value = false
}

function requestClear() {
  if (confirmClear.value) {
    emit('clear')
    confirmClear.value = false
    return
  }
  confirmClear.value = true
  pendingDeleteId.value = ''
}
</script>

<template>
  <section class="archive-view">
    <header class="archive-top">
      <button class="archive-back" @click="$emit('home')">← 案头</button>
      <div class="archive-top-main">
        <h1>卦历</h1>
        <p>每次起盘自动留档，完整盘面、要点与当时解读都收在这里；点一则展开详情。</p>
      </div>
      <div class="archive-total"><b :key="entries.length">{{ entries.length }}</b><span>则记录</span></div>
    </header>

    <p v-if="notice" :key="notice" class="archive-import-notice" role="status">{{ notice }}</p>

    <div v-if="entries.length" class="archive-body">
      <section class="archive-stats" aria-label="分术应验统计">
        <header class="archive-stats-head">
          <h2>应验统计</h2>
          <span>
            已验 {{ verifiedTotal }} 则 · 应 {{ reviewTotals.hit }} · 半应 {{ reviewTotals.partial }} · 不应
            {{ reviewTotals.miss }} · 未应 {{ reviewTotals.pending }} · 未标 {{ reviewTotals.unmarked }}
          </span>
        </header>
        <div class="archive-stats-list">
          <div v-for="stat in methodStats" :key="stat.method" class="archive-stats-row">
            <b class="archive-stats-method">{{ stat.label }}</b>
            <span class="archive-stats-nums">
              <i class="is-hit">应 {{ stat.hit }}</i>
              <i class="is-partial">半应 {{ stat.partial }}</i>
              <i class="is-miss">不应 {{ stat.miss }}</i>
              <i class="is-pending">未应 {{ stat.pending }}</i>
              <i v-if="stat.unmarked" class="is-unmarked">未标 {{ stat.unmarked }}</i>
            </span>
            <span class="archive-stats-rate" :class="{ 'is-mute': !hasVerified(stat) }" :title="'应验率 =（应 + 半应×0.5）÷ 已验'">
              <template v-if="hasVerified(stat)">应验率<b>{{ verifyRateText(stat) }}</b></template>
              <template v-else>尚无结果</template>
            </span>
          </div>
        </div>
      </section>

      <div class="archive-main-column">
        <div class="archive-toolbar">
          <label class="archive-search">
            <span>寻</span>
            <input v-model="query" type="search" placeholder="按问题、卦名、模型或断语搜索" />
            <button v-if="query" type="button" @click="query = ''">清</button>
          </label>
          <div class="archive-filters" aria-label="按解读状态筛选">
            <button
              v-for="item in filters"
              :key="item.key"
              type="button"
              class="archive-filter"
              :class="{ 'is-on': filter === item.key }"
              @click="filter = item.key; confirmClear = false"
            >
              {{ item.label }} <b>{{ counts[item.key] }}</b>
            </button>
          </div>
        </div>

        <div v-if="filteredEntries.length" class="archive-list">
          <div
            v-for="(entry, i) in filteredEntries"
            :key="entry.chart_id"
            class="archive-entry"
            :style="{ '--row': i < 9 ? i : 9 }"
          >
            <button
              class="archive-row"
              :class="{ 'is-selected': selectedEntry?.chart_id === entry.chart_id }"
              @click="selectEntry(entry)"
            >
              <span class="archive-no">{{ String(i + 1).padStart(2, '0') }}</span>
              <div class="archive-main">
                <h2>
                  {{ titleOf(entry) }}
                  <i>{{ subtitleOf(entry) }}</i>
                </h2>
                <p>{{ entry.question || '未记所问之事' }}</p>
                <em v-if="entry.topic_label">{{ entry.topic_label }}</em>
                <em
                  v-if="followupCount(entry)"
                  class="archive-followup-count"
                >
                  含 {{ followupCount(entry) }} 轮追问
                </em>
              </div>
              <div class="archive-meta">
                <span v-if="outcomeLabel(entry)" class="archive-outcome" :class="`is-${entry.outcome}`">{{ outcomeLabel(entry) }}</span>
                <span :class="statusClass(entry)">{{ statusLabel(entry) }}</span>
                <time>{{ formatTime(entry.cast_at || entry.chart.created_at || entry.saved_at) }}</time>
              </div>
              <i class="archive-arrow">↗</i>
            </button>
            <GameArchiveDetail
              v-if="selectedEntry?.chart_id === entry.chart_id"
              :entry="selectedEntry"
              :confirming-delete="pendingDeleteId === entry.chart_id"
              @open="$emit('open', $event)"
              @followup="$emit('followup', $event)"
              @delete="requestDelete"
              @review="$emit('review', entry, $event)"
            />
          </div>
        </div>

        <div v-else class="archive-no-match">
          <span>无</span>
          <p>没有找到匹配的记录。</p>
          <button type="button" class="text-btn" @click="query = ''; filter = 'all'">清掉筛选</button>
        </div>
      </div>

      <aside class="archive-aside">
        <div class="archive-tally">
          <span>共录</span>
          <b :key="entries.length">{{ entries.length }}</b>
          <em>则</em>
          <p>{{ counts.ai }} 则有 AI 解读 · {{ counts.offline }} 则离线摘要 · {{ counts.pending }} 则待解读</p>
        </div>

        <div v-if="entries[0]" class="archive-latest">
          <span class="side-kicker">最近一盘</span>
          <h3>{{ titleOf(entries[0]) }}</h3>
          <p>{{ entries[0].question || '未记所问之事' }}</p>
          <dl>
            <div>
              <dt>起盘</dt>
              <dd>{{ formatFullTime(entries[0].cast_at || entries[0].chart.created_at) }}</dd>
            </div>
            <div>
              <dt>解读</dt>
              <dd>{{ statusLabel(entries[0]) }}</dd>
            </div>
          </dl>
          <button class="archive-latest-btn" @click="$emit('open', entries[0])">
            翻回原盘 <i>→</i>
          </button>
        </div>

        <div class="archive-actions">
          <button type="button" class="archive-tool" @click="triggerImport">导入 JSON</button>
          <button type="button" class="archive-tool" @click="$emit('export')">导出 JSON</button>
          <button
            type="button"
            class="archive-tool is-danger"
            :class="{ 'is-confirming': confirmClear }"
            @click="requestClear"
          >
            {{ confirmClear ? '再点一次清空' : '清空记录' }}
          </button>
        </div>

        <div class="archive-note">
          <span class="side-kicker">存档说明</span>
          <p>
            卦历以浏览器 localStorage 为主，最多保留 100 则；服务端同步保存盘面、所问之事与解读、追问原文，可按盘补回。
          </p>
        </div>

        <div class="archive-aside-server">
          <button class="text-btn" type="button" @click="toggleServer">
            {{ serverOpen ? '收起补录' : '从服务端补录' }}
          </button>
          <div v-if="serverOpen" class="archive-server archive-server--aside">
            <header>
              <span class="side-kicker">本机服务端</span>
              <b>{{ serverItems.length }} 盘可收入</b>
            </header>
            <p v-if="serverLoading" class="archive-server-hint">正在读取盘面…</p>
            <p v-else-if="serverError" class="archive-server-hint is-error">{{ serverError }}</p>
            <p v-else-if="!serverItems.length" class="archive-server-hint">没有可补录的盘面。</p>
            <div v-else class="archive-server-list">
              <button
                v-for="(item, i) in serverItems"
                :key="item.chart_id"
                type="button"
                :style="{ '--row': i < 9 ? i : 9 }"
                :disabled="restoringId === item.chart_id"
                @click="restoreFromServer(item)"
              >
                <span class="archive-server-method">{{ methodName(item.method) }}</span>
                <b>{{ item.summary || item.question || '未记所问' }}</b>
                <time>{{ formatTime(item.created_at) }}</time>
                <i>{{ restoringId === item.chart_id ? '读取中' : '收入' }} →</i>
              </button>
            </div>
          </div>
        </div>
      </aside>
    </div>

    <div v-else class="archive-empty">
      <div class="archive-empty-main">
        <h2>还没有记录</h2>
        <p>先问一事，选一种术数起盘。盘面与解读会自动收进这里。</p>
        <div class="archive-empty-actions">
          <button class="seal-btn seal-btn--small" @click="$emit('cast')">去起一盘 <i>→</i></button>
          <button class="text-btn" type="button" @click="triggerImport">导入 JSON</button>
          <button class="text-btn" type="button" @click="toggleServer">
            {{ serverOpen ? '收起本机盘面' : '从本机服务端找回' }}
          </button>
        </div>

        <div v-if="serverOpen" class="archive-server">
          <header>
            <span class="side-kicker">本机服务端</span>
            <b>{{ serverItems.length }} 盘可收入</b>
          </header>
          <p v-if="serverLoading" class="archive-server-hint">正在读取盘面…</p>
          <p v-else-if="serverError" class="archive-server-hint is-error">{{ serverError }}</p>
          <p v-else-if="!serverItems.length" class="archive-server-hint">没有可找回的盘面。</p>
          <div v-else class="archive-server-list">
            <button
              v-for="(item, i) in serverItems"
              :key="item.chart_id"
              type="button"
              :style="{ '--row': i < 9 ? i : 9 }"
              :disabled="restoringId === item.chart_id"
              @click="restoreFromServer(item)"
            >
              <span class="archive-server-method">{{ methodName(item.method) }}</span>
              <b>{{ item.summary || item.question || '未记所问' }}</b>
              <time>{{ formatTime(item.created_at) }}</time>
              <i>{{ restoringId === item.chart_id ? '读取中' : '收入' }} →</i>
            </button>
          </div>
        </div>
      </div>
    </div>

    <input
      ref="importInput"
      class="archive-import-input"
      type="file"
      accept="application/json,.json"
      @change="onImportFile"
    />
  </section>
</template>

<style scoped>
.archive-import-input {
  display: none;
}

.archive-import-notice {
  max-width: 720px;
  margin: 0 auto 18px;
  padding: 10px 14px;
  border-left: 2px solid var(--cinnabar);
  background: var(--paper-2);
  font-size: 11.5px;
  line-height: 1.7;
  color: var(--ink-2);
}

.archive-empty-main {
  flex: 1;
  min-width: 0;
}

.archive-empty-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 14px;
}

.archive-server {
  margin-top: 20px;
  padding-top: 14px;
  border-top: 1px solid var(--line);
}

.archive-aside-server {
  margin-top: 16px;
  padding-top: 14px;
  border-top: 1px solid var(--line);
}

.archive-server--aside {
  margin-top: 10px;
  padding-top: 10px;
  border-top: 0;
}

.archive-server--aside .archive-server-list {
  max-height: 320px;
}

.archive-server--aside .archive-server-list button {
  grid-template-columns: 44px minmax(0, 1fr) 36px;
  gap: 8px;
  padding: 8px 0;
}

.archive-server--aside .archive-server-list time {
  display: none;
}

.archive-server header {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 8px;
}

.archive-server header b {
  font-size: 10.5px;
  font-weight: 400;
  letter-spacing: 0.08em;
  color: var(--ink-2);
}

.archive-server-hint {
  margin: 6px 0 0 !important;
  font-size: 11.5px;
  color: var(--ink-2);
}

.archive-server-hint.is-error {
  color: var(--cinnabar);
}

.archive-server-list {
  max-height: 250px;
  overflow: auto;
  border-top: 1px solid var(--line);
}

.archive-server-list button {
  display: grid;
  grid-template-columns: 54px minmax(0, 1fr) auto 42px;
  align-items: center;
  gap: 10px;
  width: 100%;
  padding: 9px 2px;
  border: 0;
  border-bottom: 1px solid var(--line);
  background: none;
  font-family: inherit;
  text-align: left;
  cursor: pointer;
}

.archive-server-list button:hover {
  background: var(--paper);
}

.archive-server-list button:disabled {
  cursor: wait;
  opacity: 0.55;
}

.archive-server-method {
  font-size: 10px;
  letter-spacing: 0.08em;
  color: var(--rattan);
}

.archive-server-list b {
  overflow: hidden;
  font-size: 11.5px;
  font-weight: 400;
  color: var(--ink);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.archive-server-list time {
  font-size: 10px;
  color: var(--ink-2);
  white-space: nowrap;
}

.archive-server-list i {
  font-size: 10px;
  font-style: normal;
  color: var(--rattan);
  text-align: right;
  white-space: nowrap;
}

@media (max-width: 520px) {
  .archive-server-list button {
    grid-template-columns: 46px minmax(0, 1fr) 38px;
  }

  .archive-server-list time {
    display: none;
  }
}

@media (max-width: 760px) {
  .archive-view {
    padding-bottom: 92px;
  }
}

/* 去 DEMO 化第二波：卦历页工具化 */
.archive-view {
  max-width: 1120px;
  margin: 0 auto;
  padding: 10px 0 40px;
}

.archive-top {
  display: flex;
  align-items: flex-start;
  gap: 16px;
  padding: 8px 0 14px;
  border-bottom: 1px solid var(--line);
}

.archive-back {
  flex: none;
  border: 0;
  background: none;
  padding: 3px 0 0;
  font: inherit;
  font-size: 13px;
  color: var(--ink-2);
  cursor: pointer;
}

.archive-back:hover {
  color: var(--cinnabar);
}

.archive-top-main {
  flex: 1;
  min-width: 0;
}

.archive-top-main h1 {
  margin: 0;
  font-family: inherit;
  font-size: 20px;
  font-weight: 600;
  letter-spacing: 0;
  color: var(--ink);
}

.archive-top-main p {
  margin: 4px 0 0;
  font-size: 12.5px;
  line-height: 1.7;
  color: var(--ink-2);
}

.archive-total {
  display: flex;
  align-items: baseline;
  gap: 4px;
  padding-top: 2px;
  white-space: nowrap;
}

.archive-total b {
  font-family: inherit;
  font-size: 20px;
  font-weight: 600;
  color: var(--cinnabar);
  font-variant-numeric: tabular-nums;
}

.archive-total span {
  font-size: 12px;
  color: var(--mute-text);
}

.archive-empty {
  flex-direction: column;
  align-items: flex-start;
  gap: 12px;
  max-width: none;
  margin: 18px 0 0;
  padding: 22px 24px;
  border: 1px solid var(--line);
  border-top: 1px solid var(--line);
  border-radius: 4px;
  background: var(--paper-2);
}

.archive-empty::before {
  display: none;
}

.archive-empty h2 {
  margin: 0 0 6px;
  font-family: inherit;
  font-size: 17px;
  font-weight: 600;
  letter-spacing: 0;
  color: var(--ink);
}

.archive-empty p {
  max-width: none;
  margin: 0 0 14px;
  font-size: 13px;
  line-height: 1.7;
  color: var(--ink-2);
}

.archive-import-notice {
  max-width: none;
  margin: 14px 0 0;
}

.archive-body {
  margin-top: 16px;
}

/* 验案闭环：分术应验统计 + 行内结论标签 */
.archive-stats {
  grid-column: 1 / -1;
  padding: 14px 16px;
  border: 1px solid var(--line);
  border-radius: 4px;
  background: var(--paper-2);
}

.archive-stats-head {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 4px 14px;
  margin-bottom: 8px;
}

.archive-stats-head h2 {
  margin: 0;
  font-family: inherit;
  font-size: 14px;
  font-weight: 600;
  letter-spacing: 0;
  color: var(--ink);
}

.archive-stats-head span {
  font-size: 12px;
  color: var(--ink-2);
}

.archive-stats-row {
  display: grid;
  grid-template-columns: 72px minmax(0, 1fr) 116px;
  align-items: center;
  gap: 12px;
  padding: 7px 0;
  border-top: 1px solid var(--line-2);
  font-size: 12.5px;
}

.archive-stats-method {
  font-weight: 600;
  color: var(--ink);
}

.archive-stats-nums {
  display: flex;
  flex-wrap: wrap;
  gap: 2px 12px;
}

.archive-stats-nums i {
  font-style: normal;
  font-variant-numeric: tabular-nums;
}

.archive-stats-nums .is-hit {
  color: var(--v-ok);
}

.archive-stats-nums .is-partial {
  color: var(--v-partial);
}

.archive-stats-nums .is-miss {
  color: var(--v-fail);
}

.archive-stats-nums .is-pending,
.archive-stats-nums .is-unmarked {
  color: var(--mute-text);
}

.archive-stats-rate {
  text-align: right;
  color: var(--ink-2);
}

.archive-stats-rate b {
  margin-left: 6px;
  font-weight: 600;
  color: var(--ink);
  font-variant-numeric: tabular-nums;
}

.archive-stats-rate.is-mute {
  color: var(--mute-text);
}

.archive-outcome {
  flex: none;
  padding: 1px 6px;
  border: 1px solid currentColor;
  border-radius: 2px;
  font-size: 10.5px;
  line-height: 1.5;
  color: var(--mute-text);
}

.archive-outcome.is-hit {
  color: var(--v-ok);
}

.archive-outcome.is-partial {
  color: var(--v-partial);
}

.archive-outcome.is-miss {
  color: var(--v-fail);
}

@media (max-width: 640px) {
  .archive-stats-row {
    grid-template-columns: 64px minmax(0, 1fr);
  }

  .archive-stats-rate {
    grid-column: 1 / -1;
    text-align: left;
  }
}

/* 卦历正文与侧栏：与首页工作台同一套线条与字号 */
.archive-tally,
.archive-latest {
  border: 1px solid var(--line);
  border-radius: 4px;
  background: var(--paper-2);
}

.archive-tally b {
  font-family: inherit;
  font-size: 24px;
  font-weight: 600;
  color: var(--ink);
}

.archive-tally p {
  border-top-color: var(--line-2);
  font-size: 11.5px;
}

.archive-latest h3 {
  font-size: 16px;
  font-weight: 600;
  letter-spacing: 0;
}

.archive-latest dd {
  font-family: inherit;
  font-size: 11.5px;
}

.archive-latest-btn {
  border-top: 1px solid var(--line);
  font-size: 12.5px;
}

.archive-tool,
.archive-filter {
  font-size: 11.5px;
  letter-spacing: 0;
}

.archive-search input {
  font-size: 12.5px;
}

.archive-search > span {
  font-family: inherit;
  font-size: 12.5px;
  color: var(--mute-text);
}

.archive-no {
  font-family: inherit;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}

.archive-row {
  gap: 14px;
  padding: 13px 10px 13px 0;
}

.archive-meta {
  gap: 4px;
  letter-spacing: 0;
}

.archive-meta time {
  font-size: 11px;
}
</style>
