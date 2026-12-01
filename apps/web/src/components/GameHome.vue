<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import type { ArchiveEntry, CalendarContext } from '../types'
import InkScene from './InkScene.vue'

const props = defineProps<{
  calendar: CalendarContext | null
  archiveCount: number
  hasChart: boolean
  lastEntry: ArchiveEntry | null
}>()

const emit = defineEmits<{
  (e: 'start', method?: 'liuyao' | 'daliuren' | 'ziwei' | 'xiaoliuren' | 'meihua' | 'qimen'): void
  (e: 'archive'): void
  (e: 'codex'): void
}>()

const routeEl = ref<HTMLElement | null>(null)
const routeVisible = ref(false)
let routeObserver: IntersectionObserver | null = null

onMounted(() => {
  if (!routeEl.value) return
  if (!('IntersectionObserver' in window)) {
    routeVisible.value = true
    return
  }
  routeObserver = new IntersectionObserver(
    (entries) => {
      if (entries.some((entry) => entry.isIntersecting)) {
        routeVisible.value = true
        routeObserver?.disconnect()
      }
    },
    { threshold: 0.18 }
  )
  routeObserver.observe(routeEl.value)
})

onUnmounted(() => {
  routeObserver?.disconnect()
})

const dateLine = computed(() => {
  const c = props.calendar
  if (!c) return '历法载入中'
  return `${c.year_gz}年 ${c.month_gz}月 ${c.day_gz}日`
})

const termLine = computed(() => {
  const c = props.calendar
  if (!c) return '—'
  return `${c.prev_term.name}后 · ${c.month_general.zhi}将${c.month_general.name}`
})

const methods = [
  {
    key: 'liuyao',
    volume: '卷一',
    roman: '壹',
    glyph: '六',
    name: '六爻',
    desc: '铜钱 · 纳甲 · 动变',
    state: '已开卷',
    open: true,
    steps: ['问事', '摇卦', '解卦'],
    action: '入卷'
  },
  {
    key: 'daliuren',
    volume: '卷二',
    roman: '贰',
    glyph: '壬',
    name: '大六壬',
    desc: '课体 · 三传 · 十二天将',
    state: '已开卷',
    open: true,
    steps: ['起课', '传课', '断课'],
    action: '入卷'
  },
  {
    key: 'ziwei',
    volume: '卷三',
    roman: '叁',
    glyph: '紫',
    name: '紫微斗数',
    desc: '星曜 · 十二宫 · 四化',
    state: '已开卷',
    open: true,
    steps: ['安星', '布宫', '读盘'],
    action: '入卷'
  },
  {
    key: 'xiaoliuren',
    volume: '卷四',
    roman: '肆',
    glyph: '小',
    name: '小六壬',
    desc: '月日时 · 六宫 · 近事',
    state: '已开卷',
    open: true,
    steps: ['问事', '起课', '断课'],
    action: '入卷'
  },
  {
    key: 'meihua',
    volume: '卷五',
    roman: '伍',
    glyph: '梅',
    name: '梅花易数',
    desc: '时间报数 · 体用 · 动爻',
    state: '已开卷',
    open: true,
    steps: ['起卦', '成卦', '断卦'],
    action: '入卷'
  },
  {
    key: 'qimen',
    volume: '卷六',
    roman: '陆',
    glyph: '奇',
    name: '奇门遁甲',
    desc: '九宫 · 星门神 · 近期',
    state: '已开卷',
    open: true,
    steps: ['定时', '起局', '断局'],
    action: '入卷'
  }
]

const openCount = methods.filter((method) => method.open).length

const PENDING_OPEN_KEY = 'mingyun.pending-open'

function openRecent(entry: ArchiveEntry) {
  try {
    window.sessionStorage.setItem(PENDING_OPEN_KEY, entry.chart_id)
  } catch {
    // 存不了就直接进卦历，用户还能手动点开这一则。
  }
  window.location.hash = '#/archive'
}

function enterMethod(method: { key: string; open: boolean }) {
  if (method.open) emit('start', method.key)
}
</script>

<template>
  <section class="home-view">
    <div class="home-scene">
      <InkScene />
      <div class="home-copy">
        <div class="chapter-line">
          <span>序</span>
          <i></i>
          <b>山门</b>
        </div>
        <h1><span>问一事</span><span>开一盘</span></h1>
        <p class="home-lede">
          六爻问事，大六壬起课，紫微斗数看命。<br />
          小六壬、梅花、奇门补近期成败，六术共用一套盘面事实与模型解读。
        </p>
        <div class="home-actions">
          <button class="seal-btn" @click="$emit('start')">
            {{ hasChart ? '继续解盘' : '入山问卦' }}
            <i>→</i>
          </button>
          <button class="text-btn" @click="$emit('codex')">先读六术</button>
        </div>
        <div class="home-stamp">
          <span>心诚</span>
          <span>则灵</span>
          <i>命云</i>
        </div>
      </div>

      <aside class="home-aside">
        <div class="quest-board">
          <header>
            <span class="quest-kicker">今日</span>
            <b>{{ dateLine }}</b>
          </header>
          <dl class="quest-grid">
            <div><dt>节气</dt><dd>{{ termLine }}</dd></div>
            <div><dt>旬空</dt><dd>{{ calendar?.xun_kong.join('、') || '—' }}</dd></div>
            <div><dt>时辰</dt><dd>{{ calendar?.hour_gz || '—' }}时</dd></div>
            <div><dt>真太阳时</dt><dd>{{ calendar?.true_solar_used ? '已校正' : '未校正' }}</dd></div>
          </dl>
          <button class="quest-link" @click="$emit('archive')">
            <span>起卦历史</span>
            <b>{{ archiveCount }}</b>
            <i>→</i>
          </button>
        </div>

        <button
          v-if="lastEntry"
          class="side-note side-note-link"
          type="button"
          @click="openRecent(lastEntry)"
        >
          <span class="side-kicker">支线 · 最近一盘</span>
          <p>
            <b>{{ lastEntry.title || lastEntry.gua_name || '未名盘' }}</b>
            <i class="side-note-arrow">→</i>
            <span class="side-note-question">{{ lastEntry.question || '未记所问' }}</span>
          </p>
        </button>
        <div v-else class="side-note">
          <span class="side-kicker">支线</span>
          <p>每成一盘，会自动收入「卦历」，只存在这台机器上。</p>
        </div>
      </aside>
    </div>

    <section
      ref="routeEl"
      class="home-route"
      :class="{ 'is-revealed': routeVisible }"
    >
      <header class="section-head">
        <span>行卷</span>
        <i></i>
        <em>一卷六爻，二卷大六壬，三卷紫微斗数，四至六卷为近期占</em>
        <b class="route-progress">{{ openCount }}<span>/ {{ methods.length }}</span></b>
      </header>

      <div class="route-track">
        <div class="route-line" aria-hidden="true"></div>
        <button
          v-for="(m, i) in methods"
          :key="m.key"
          class="route-stop"
          :class="{ 'is-open': m.open, 'is-locked': !m.open }"
          :style="{ '--delay': `${i * 120}ms` }"
          :disabled="!m.open"
          @click="enterMethod(m)"
        >
          <span class="route-node"><i>{{ m.roman }}</i></span>
          <div class="route-card">
            <header class="route-card-head">
              <span class="route-volume">{{ m.volume }}</span>
              <em>{{ m.state }}</em>
            </header>
            <div class="route-title">
              <span class="route-glyph">{{ m.glyph }}</span>
              <div>
                <h2>{{ m.name }}</h2>
                <p>{{ m.desc }}</p>
              </div>
            </div>
            <ul class="route-steps">
              <li v-for="(step, i) in m.steps" :key="step">
                <span>{{ String(i + 1).padStart(2, '0') }}</span>{{ step }}
              </li>
            </ul>
            <footer class="route-card-foot">
              <span>{{ m.action }}</span>
              <i>{{ m.open ? '→' : '·' }}</i>
            </footer>
          </div>
        </button>
      </div>

      <div class="route-foot">
        <button class="text-btn" @click="$emit('archive')">查看历史记录 {{ archiveCount }}</button>
        <button class="text-btn" @click="$emit('codex')">展开六术</button>
      </div>
    </section>
  </section>
</template>

<style scoped>
.side-note-link {
  display: block;
  width: 100%;
  border: 0;
  border-left: 2px solid var(--rattan);
  font-family: inherit;
  text-align: left;
  cursor: pointer;
  transition: border-color 180ms ease, background 180ms ease;
  animation: ink-rise 380ms 240ms cubic-bezier(0.22, 1, 0.36, 1) both;
}

.side-note-link:hover {
  border-left-color: var(--cinnabar);
  background: #f2ebdd;
}

.side-note-link:focus-visible {
  outline: 1px solid var(--cinnabar);
  outline-offset: 3px;
}

.side-note-arrow {
  display: inline-block;
  margin-left: 4px;
  font-style: normal;
  color: var(--rattan);
  transition: transform 180ms ease, color 180ms ease;
}

.side-note-question {
  display: -webkit-box;
  margin-top: 2px;
  overflow: hidden;
  font-size: 11.5px;
  line-height: 1.7;
  word-break: break-word;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}

.side-note-link:hover .side-note-arrow {
  color: var(--cinnabar);
  transform: translateX(3px);
}
</style>
