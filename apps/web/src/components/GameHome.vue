<script setup lang="ts">
import { computed, ref } from 'vue'
import type { AcademyMethodId } from '../data/academy'
import type { ArchiveEntry, CalendarContext } from '../types'
import { moonPhase } from '../moon'
import MethodPlate from './MethodPlate.vue'

const props = defineProps<{
  calendar: CalendarContext | null
  archiveCount: number
  hasChart: boolean
  lastEntry: ArchiveEntry | null
  /** 最近的盘（至多 5 条），来自卦历头部。 */
  recentEntries?: ArchiveEntry[]
  /** 与起盘页共享的问事内容，首页直接编辑。 */
  question?: string
}>()

const emit = defineEmits<{
  (e: 'start', method?: AcademyMethodId): void
  (e: 'archive'): void
  (e: 'codex'): void
  (e: 'open', chartId: string): void
  (e: 'academy'): void
  (e: 'settings'): void
  (e: 'update:question', value: string): void
}>()

const PENDING_OPEN_KEY = 'mingyun.pending-open'

const method = ref<AcademyMethodId>('liuyao')

const dateLine = computed(() => {
  const c = props.calendar
  if (!c) return '历法载入中'
  return `${c.year_gz}年 ${c.month_gz}月 ${c.day_gz}日`
})

/** 匾额副行：农历 + 月相 + 节气 + 旬空 + 时辰，一条天象题记。 */
const skyNotes = computed(() => {
  const c = props.calendar
  if (!c) return []
  const phase = moonPhase(c.lunar_date)
  const notes: string[] = []
  if (c.lunar_date) notes.push(c.lunar_date)
  if (phase) notes.push(`月相${phase.name}`)
  notes.push(`${c.prev_term.name}后${daysToNext(c)}日`)
  notes.push(`旬空${c.xun_kong.join('、')}`)
  notes.push(`${c.hour_gz}时`)
  return notes
})

function daysToNext(c: CalendarContext): number {
  const next = new Date(c.next_term.at).getTime()
  if (Number.isNaN(next)) return 0
  return Math.max(0, Math.round((next - Date.now()) / 86400000))
}

const methods: { key: AcademyMethodId; name: string; note: string }[] = [
  { key: 'liuyao', name: '六爻', note: '具体一事的成败、取舍、应期' },
  { key: 'daliuren', name: '大六壬', note: '人事细节与来龙去脉' },
  { key: 'xiaoliuren', name: '小六壬', note: '近事吉凶，快速起课' },
  { key: 'meihua', name: '梅花易数', note: '触机起卦，体用生克' },
  { key: 'qimen', name: '奇门遁甲', note: '方位时机与攻防取舍' },
  { key: 'ziwei', name: '紫微斗数', note: '命宫十二宫与四化大限' },
  { key: 'bazi', name: '八字四柱', note: '旺衰格局用神与岁运' }
]

const QUESTION_MAX = 200

function go(): void {
  emit('start', method.value)
}

function openRecent(entry: ArchiveEntry): void {
  try {
    window.sessionStorage.setItem(PENDING_OPEN_KEY, entry.chart_id)
  } catch {
    // 存不了就直接进卦历，用户还能手动点开这一则。
  }
  emit('archive')
}

function onQuestionInput(e: Event): void {
  emit('update:question', (e.target as HTMLTextAreaElement).value.slice(0, QUESTION_MAX + 50))
}

const questionLen = computed(() => (props.question ?? '').length)
</script>

<template>
  <section class="wb-home">
    <!-- 匾额：今日天象 -->
    <div class="tk-plate wb-plate">
      <h1>{{ dateLine }}</h1>
      <div v-if="calendar" class="wb-plate-sub">
        <span v-for="n in skyNotes" :key="n">{{ n }}</span>
        <span v-if="calendar.true_solar_used">真太阳时已校</span>
      </div>
    </div>

    <div class="wb-grid">
      <!-- 左：界行表文（写一张问事的表） -->
      <main class="wb-askcol">
        <h2 class="tk-tag wb-tag">问　事</h2>
        <div class="tk-memorial">
          <span class="tk-mem-rail">一事一占</span>
          <label class="wb-sr" for="wb-question">所问之事</label>
          <textarea
            id="wb-question"
            :value="question ?? ''"
            placeholder="例：这次合作能不能成？该不该接？"
            maxlength="200"
            @input="onQuestionInput"
          ></textarea>
          <div class="wb-mem-foot">
            <span class="wb-count" :class="{ 'is-near': questionLen > 180 }">{{ questionLen }} / {{ QUESTION_MAX }}</span>
            <span class="wb-hint">命类（紫微、八字）到下一步填生辰</span>
          </div>
        </div>

        <div class="wb-actions">
          <button class="tk-btn-fu wb-go" type="button" @click="go">起　盘</button>
          <button v-if="hasChart" class="wb-continue" type="button" @click="$emit('start')">
            继续解当前盘 →
          </button>
        </div>

        <p class="wb-foot-note">
          盘面由 Go 引擎计算；解读使用你配置的模型；起盘与解读记录同步到服务端，可按盘补回。
        </p>
      </main>

      <!-- 右：式盘选术 -->
      <aside class="wb-platecol">
        <h2 class="tk-tag wb-tag">择　术</h2>
        <MethodPlate :options="methods" :model="method" @update:model="(v) => (method = v as AcademyMethodId)" />
        <p class="wb-plate-note">{{ methods.find((m) => m.key === method)?.note }}</p>
      </aside>
    </div>

    <!-- 下：册页界格（最近的盘）+ 常去题签 -->
    <div class="wb-below">
      <section class="wb-ledger">
        <header class="wb-ledger-head">
          <h2 class="tk-tag">近　盘</h2>
          <span class="wb-ledger-count">{{ archiveCount }} 则</span>
        </header>
        <ul v-if="recentEntries && recentEntries.length" class="wb-recent">
          <li v-for="entry in recentEntries" :key="entry.chart_id">
            <button type="button" @click="openRecent(entry)">
              <span class="wb-recent-tag">{{ entry.method || 'liuyao' }}</span>
              <span class="wb-recent-title">{{ entry.title || entry.gua_name || '未名盘' }}</span>
              <em class="wb-recent-sub">{{ entry.question || '未记所问' }}</em>
            </button>
          </li>
        </ul>
        <p v-else class="wb-empty">还没有盘。起第一盘后，这里列出待查看与待验证的记录。</p>
        <p v-if="archiveCount" class="wb-ledger-foot">
          <button class="wb-more" type="button" @click="$emit('archive')">全部卦历 →</button>
        </p>
      </section>

      <nav class="wb-links" aria-label="常用入口">
        <button type="button" @click="$emit('academy')">
          <span class="wb-link-name">教学</span>
          <em>七术各六课 · 带盘面演练与原典</em>
        </button>
        <button type="button" @click="$emit('codex')">
          <span class="wb-link-name">图鉴</span>
          <em>64 卦分域 · 词条读法</em>
        </button>
        <button type="button" @click="$emit('settings')">
          <span class="wb-link-name">模型</span>
          <em>接入与热切换</em>
        </button>
      </nav>
    </div>
  </section>
</template>

<style scoped>
/* 匾额副行 */
.wb-plate {
  margin: 4px 0 22px;
}

.wb-plate-sub {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 4px 14px;
  margin-top: 7px;
}

.wb-plate-sub span {
  font-size: 11.5px;
  letter-spacing: 0.1em;
  color: var(--mute-text);
}

/* 题签 */
.wb-tag {
  margin: 0 0 9px;
}

/* 表文 */
.wb-askcol {
  min-width: 0;
}

.wb-sr {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0 0 0 0);
  white-space: nowrap;
  border: 0;
}

.tk-memorial textarea {
  display: block;
  width: 100%;
  box-sizing: border-box;
  min-height: 108px;
  padding: 2px 0 2px 2px;
  border: 0;
  background: transparent;
  font: inherit;
  font-size: 16px;
  line-height: 34px; /* 与界行间距对齐，字正好落在行上 */
  color: var(--ink);
  resize: vertical;
}

.tk-memorial textarea:focus {
  outline: none;
}

.tk-memorial textarea::placeholder {
  color: var(--mute-text);
  opacity: 0.85;
}

.wb-mem-foot {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  margin-top: 8px;
  font-size: 11px;
  color: var(--mute-text);
}

.wb-count {
  font-variant-numeric: tabular-nums;
  letter-spacing: 0.06em;
}

.wb-count.is-near {
  color: var(--gold-ink);
}

.wb-actions {
  display: flex;
  align-items: center;
  gap: 18px;
  margin: 16px 0 10px;
}

.wb-continue,
.wb-more {
  border: 0;
  background: none;
  padding: 0;
  font: inherit;
  font-size: 13px;
  color: var(--stone);
  cursor: pointer;
}

.wb-continue:hover,
.wb-more:hover {
  color: var(--azure-deep);
}

.wb-foot-note {
  margin: 0;
  font-size: 11.5px;
  line-height: 1.7;
  color: var(--mute-text);
}

/* 式盘列 */
.wb-platecol {
  min-width: 0;
}

.wb-plate-note {
  margin: 12px 0 0;
  text-align: center;
  font-size: 12px;
  line-height: 1.7;
  color: var(--mute-text);
}

/* 册页 */
.wb-below {
  display: grid;
  grid-template-columns: minmax(0, 1.5fr) minmax(0, 1fr);
  gap: 30px;
  margin-top: 30px;
  padding-top: 22px;
  border-top: 1px solid var(--line);
}

.wb-ledger-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--line-2);
}

.wb-ledger-count {
  font-size: 11px;
  letter-spacing: 0.14em;
  color: var(--mute-text);
}

.wb-recent {
  list-style: none;
  margin: 0;
  padding: 0;
}

.wb-recent li + li {
  border-top: 1px solid var(--line-2);
}

.wb-recent button {
  display: grid;
  grid-template-columns: 64px minmax(0, 1fr);
  gap: 2px 12px;
  width: 100%;
  padding: 10px 4px;
  border: 0;
  background: none;
  text-align: left;
  cursor: pointer;
  font: inherit;
  color: var(--ink);
}

.wb-recent button:hover {
  background: var(--paper-hover);
}

.wb-recent-tag {
  grid-row: span 2;
  align-self: center;
  font-family: 'Songti SC', 'STSong', 'Noto Serif SC', serif;
  font-size: 12.5px;
  letter-spacing: 0.14em;
  color: var(--gold-ink);
}

.wb-recent-title {
  font-size: 14px;
}

.wb-recent-sub {
  font-style: normal;
  font-size: 12px;
  color: var(--mute-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.wb-empty {
  margin: 12px 0 0;
  font-size: 12.5px;
  line-height: 1.75;
  color: var(--mute-text);
}

.wb-ledger-foot {
  margin: 10px 0 0;
}

/* 常去：题签式横排，不用卡片 */
.wb-links {
  display: flex;
  flex-direction: column;
}

.wb-links button {
  display: flex;
  align-items: baseline;
  gap: 12px;
  padding: 11px 2px;
  border: 0;
  border-bottom: 1px solid var(--line-2);
  background: none;
  text-align: left;
  font: inherit;
  cursor: pointer;
  color: var(--ink-2);
}

.wb-links button:first-child {
  border-top: 1px solid var(--line-2);
}

.wb-links button:hover {
  color: var(--azure-deep);
}

.wb-link-name {
  flex: none;
  width: 3.2em;
  font-family: 'Songti SC', 'STSong', 'Noto Serif SC', serif;
  font-size: 14.5px;
  letter-spacing: 0.22em;
  color: var(--ink);
}

.wb-links em {
  font-style: normal;
  font-size: 12px;
  color: var(--mute-text);
}

@media (max-width: 980px) {
  .wb-below {
    grid-template-columns: minmax(0, 1fr);
    gap: 24px;
  }
}
</style>
