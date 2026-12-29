<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import type { ArchiveEntry, ArchiveStatus, ChartView } from '../types'
import { fetchChart, fetchChartList } from '../api'
import type { ChartSummary } from '../api'
import GameArchiveDetail from './GameArchiveDetail.vue'
import SeasonalFlower from './SeasonalFlower.vue'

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
}>()

const currentMonth = new Date().getMonth() + 1

type FilterKey = 'all' | 'ai' | 'offline' | 'pending' | 'error'

// 空态底部的八卦纹样：lines 自上而下，1 为阳爻，0 为阴爻。
const hexagrams = [
  { name: '乾', lines: [1, 1, 1] },
  { name: '兑', lines: [0, 1, 1] },
  { name: '离', lines: [1, 0, 1] },
  { name: '震', lines: [0, 0, 1] },
  { name: '巽', lines: [1, 1, 0] },
  { name: '坎', lines: [0, 1, 0] },
  { name: '艮', lines: [1, 0, 0] },
  { name: '坤', lines: [0, 0, 0] }
] as const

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
    <span class="view-watermark" aria-hidden="true">藏</span>
    <header class="scene-bar scene-bar--page">
      <button class="scene-back" @click="$emit('home')">← 山门</button>
      <div class="scene-heading">
        <span>藏 · 卦历</span>
        <h1>卦历</h1>
        <SeasonalFlower class="scene-seasonal" :month="currentMonth" />
      </div>
      <div class="archive-count"><b :key="entries.length">{{ entries.length }}</b><span>则</span></div>
    </header>

    <p v-if="notice" :key="notice" class="archive-import-notice" role="status">{{ notice }}</p>

    <div v-if="entries.length" class="archive-body">
      <p class="archive-intro">
        每次起盘自动留档，完整盘面、关键事实与当时解读都收在这里；点一则展开详情。起盘时盘面会提交给本机 API，解读原文只留在这台浏览器。
      </p>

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
      <div class="archive-empty-seal">空</div>
      <div class="archive-empty-main">
        <h2>尚无卦历</h2>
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
      <div class="archive-empty-mark" aria-hidden="true">
        <span>卷未成</span>
        <span>事未问</span>
      </div>
    </div>

    <div v-if="!entries.length" class="archive-empty-notes">
      <div>
        <span>一</span>
        <b>问进退</b>
        <p>这件事，此刻该进还是该退？</p>
      </div>
      <div>
        <span>二</span>
        <b>问成败</b>
        <p>这桩合作、这次考试，能否成？</p>
      </div>
      <div>
        <span>三</span>
        <b>问应期</b>
        <p>若成，大约落在什么时候？</p>
      </div>
    </div>

    <div v-if="!entries.length" class="archive-empty-extra">
      <div class="archive-empty-rules">
        <span class="archive-empty-rules-title">凡例</span>
        <ol>
          <li><b>一</b>每起一盘，自动留一档；盘面与所问之事同存。</li>
          <li><b>二</b>解读与追问原文同步存服务端，可按盘补回。</li>
          <li><b>三</b>本机卦历最多 100 则；丢失后可从服务端盘面列表补录。</li>
        </ol>
      </div>
      <div class="archive-empty-bagua" aria-hidden="true">
        <div v-for="(trigram, ti) in hexagrams" :key="trigram.name" class="bagua-col" :style="{ '--n': ti }">
          <span class="bagua-bars">
            <i v-for="(line, li) in trigram.lines" :key="li" :class="{ 'is-broken': line === 0 }"></i>
          </span>
          <em>{{ trigram.name }}</em>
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
</style>
