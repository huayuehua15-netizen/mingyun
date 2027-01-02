<script setup lang="ts">
import { computed, ref } from 'vue'
import type { AcademyMethodId } from '../data/academy'
import type { ArchiveEntry, CalendarContext } from '../types'
import { moonDiscPath, moonPhase } from '../moon'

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

/** 历法条上的月相（朔望弦加重）；解析不出农历日就整块省略。 */
const moon = computed(() => {
  const phase = moonPhase(props.calendar?.lunar_date)
  if (!phase) return null
  return { ...phase, disc: moonDiscPath(phase, 6.4) }
})

const methods: { key: AcademyMethodId; name: string; note: string }[] = [
  { key: 'liuyao', name: '六爻', note: '具体一事的成败、取舍、应期' },
  { key: 'daliuren', name: '大六壬', note: '人事细节与来龙去脉' },
  { key: 'xiaoliuren', name: '小六壬', note: '近事吉凶，快速起课' },
  { key: 'meihua', name: '梅花易数', note: '时间、数字起卦，体用断吉凶' },
  { key: 'qimen', name: '奇门遁甲', note: '方位与时机的趋避选择' },
  { key: 'ziwei', name: '紫微斗数', note: '一生的宫度盘面（需要生辰）' },
  { key: 'bazi', name: '八字四柱', note: '一生的格局底稿（需要生辰）' },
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
</script>

<template>
  <section class="wb-home">
    <header class="wb-topline">
      <span
        v-if="moon"
        class="wb-moon"
        :class="{ 'is-key': moon.key }"
        :title="`月相 ${moon.name} · 月龄约 ${Math.round(moon.age)} 天 · ${calendar?.lunar_date || ''}`"
      >
        <svg viewBox="-8 -8 16 16" aria-hidden="true">
          <circle r="6.4" class="wb-moon-ring" />
          <path :d="moon.disc" class="wb-moon-disc" />
        </svg>
        {{ moon.name }}
      </span>
      <b>{{ dateLine }}</b>
      <span v-if="calendar">{{ calendar.prev_term.name }}后 · {{ calendar.month_general.zhi }}将{{ calendar.month_general.name }}</span>
      <span v-if="calendar">旬空 {{ calendar.xun_kong.join('、') }}</span>
      <span v-if="calendar">{{ calendar.hour_gz }}时 · 真太阳时{{ calendar.true_solar_used ? '已校正' : '未校正' }}</span>
      <span class="wb-top-hint">命云 · 七术排盘与解读</span>
    </header>

    <div class="wb-grid">
      <main>
        <div class="wb-card wb-ask">
          <div class="wb-card-head">
            <h2>问事起盘</h2>
            <span>一事一占；命类（紫微、八字）用生辰起盘</span>
          </div>

          <label for="wb-question">所问之事</label>
          <textarea
            id="wb-question"
            :value="question ?? ''"
            @input="onQuestionInput"
            placeholder="例：这次合作能不能成？该不该接？"
            maxlength="200"
          ></textarea>

          <label>选术</label>
          <div class="wb-methods" role="radiogroup" aria-label="术数方法">
            <button
              v-for="m in methods"
              :key="m.key"
              type="button"
              class="wb-method"
              :class="{ 'is-on': method === m.key }"
              role="radio"
              :aria-checked="method === m.key"
              @click="method = m.key"
            >
              <b>{{ m.name }}</b>
              <span>{{ m.note }}</span>
            </button>
          </div>

          <button class="wb-go" type="button" @click="go">去起盘</button>
          <button v-if="hasChart" class="wb-continue" type="button" @click="$emit('start')">
            继续解当前盘 →
          </button>
          <p class="wb-foot-note">
            盘面由 Go 引擎计算；解读使用你配置的模型；起盘与解读记录同步到服务端，可按盘补回。
          </p>
        </div>
      </main>

      <aside>
        <div class="wb-card">
          <div class="wb-card-head">
            <h2>最近的盘</h2>
            <span>共 {{ archiveCount }} 条</span>
          </div>
          <ul v-if="recentEntries && recentEntries.length" class="wb-recent">
            <li v-for="entry in recentEntries" :key="entry.chart_id">
              <button type="button" @click="openRecent(entry)">
                <span class="wb-recent-tag">{{ entry.method || 'liuyao' }}</span>
                <span class="wb-recent-title">{{ entry.title || entry.gua_name || '未名盘' }}</span>
                <em class="wb-recent-sub">{{ entry.question || '未记所问' }}</em>
              </button>
            </li>
          </ul>
          <p v-else class="wb-empty">还没有盘。起第一盘后，这里会列出待查看与待验证的记录。</p>
          <p v-if="archiveCount" class="wb-foot-note">
            <button class="wb-more" type="button" @click="$emit('archive')">全部卦历 →</button>
          </p>
        </div>

        <div class="wb-card">
          <div class="wb-card-head"><h2>常去</h2></div>
          <div class="wb-links">
            <button type="button" @click="$emit('academy')">
              <span>新手教学</span>
              <em>七术各六课 · 带盘面演练</em>
            </button>
            <button type="button" @click="$emit('codex')">
              <span>图鉴</span>
              <em>64 卦分域 · 词条读法</em>
            </button>
            <button type="button" @click="$emit('settings')">
              <span>模型</span>
              <em>接入与热切换</em>
            </button>
          </div>
        </div>
      </aside>
    </div>
  </section>
</template>

<style scoped>
.wb-recent-sub {
  font-style: normal;
}

.wb-more {
  border: 0;
  background: none;
  padding: 0;
  font: inherit;
  font-size: 11px;
  color: var(--stone);
  cursor: pointer;
}

.wb-continue {
  margin-left: 14px;
  border: 0;
  background: none;
  padding: 0;
  font: inherit;
  font-size: 13px;
  color: var(--stone);
  cursor: pointer;
}
</style>
