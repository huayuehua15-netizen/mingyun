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
    { threshold: 0.12 }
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

const titleA = ['问', '一', '事']
const titleB = ['开', '一', '盘']

const methods = [
  {
    key: 'liuyao',
    volume: '卷一',
    roman: '壹',
    glyph: '六',
    name: '六爻',
    desc: '铜钱 · 纳甲 · 动变',
    steps: ['问事', '摇卦', '解卦']
  },
  {
    key: 'daliuren',
    volume: '卷二',
    roman: '贰',
    glyph: '壬',
    name: '大六壬',
    desc: '课体 · 三传 · 十二天将',
    steps: ['起课', '传课', '断课']
  },
  {
    key: 'ziwei',
    volume: '卷三',
    roman: '叁',
    glyph: '紫',
    name: '紫微斗数',
    desc: '星曜 · 十二宫 · 四化',
    steps: ['安星', '布宫', '读盘']
  },
  {
    key: 'xiaoliuren',
    volume: '卷四',
    roman: '肆',
    glyph: '小',
    name: '小六壬',
    desc: '月日时 · 六宫 · 近事',
    steps: ['问事', '起课', '断课']
  },
  {
    key: 'meihua',
    volume: '卷五',
    roman: '伍',
    glyph: '梅',
    name: '梅花易数',
    desc: '时间报数 · 体用 · 动爻',
    steps: ['起卦', '成卦', '断卦']
  },
  {
    key: 'qimen',
    volume: '卷六',
    roman: '陆',
    glyph: '奇',
    name: '奇门遁甲',
    desc: '九宫 · 星门神 · 近期',
    steps: ['定时', '起局', '断局']
  },
  {
    key: 'bazi',
    volume: '卷七',
    roman: '柒',
    glyph: '八',
    name: '八字四柱',
    desc: '四柱 · 十神 · 大运',
    steps: ['生辰', '排柱', '读盘']
  }
]

const PENDING_OPEN_KEY = 'mingyun.pending-open'

function openRecent(entry: ArchiveEntry) {
  try {
    window.sessionStorage.setItem(PENDING_OPEN_KEY, entry.chart_id)
  } catch {
    // 存不了就直接进卦历，用户还能手动点开这一则。
  }
  window.location.hash = '#/archive'
}

function enterMethod(method: { key: string }) {
  emit('start', method.key as 'liuyao' | 'daliuren' | 'ziwei' | 'xiaoliuren' | 'meihua' | 'qimen')
}
</script>

<template>
  <section class="home-view mh-home">
    <div class="mh-hero">
      <span class="mh-watermark" aria-hidden="true">问</span>
      <div class="mh-copy">
        <div class="chapter-line mh-kicker">
          <span>序</span>
          <i></i>
          <b>山门</b>
          <em>MINGYUN · 七术</em>
        </div>

        <h1 class="mh-title" aria-label="问一事，开一盘">
          <span class="mh-title-row" aria-hidden="true">
            <i
              v-for="(ch, idx) in titleA"
              :key="`a-${idx}`"
              :style="{ '--n': idx, '--row': 0 }"
            >{{ ch }}</i>
          </span>
          <span class="mh-title-row is-second" aria-hidden="true">
            <i
              v-for="(ch, idx) in titleB"
              :key="`b-${idx}`"
              :style="{ '--n': idx, '--row': 1 }"
            >{{ ch }}</i>
          </span>
        </h1>

        <p class="mh-lede">
          六爻问事，大六壬起课，紫微斗数与八字看命。小六壬、梅花、奇门补近期成败——七术共用一套盘面事实，再由你接上的模型说人话。
        </p>

        <div class="mh-actions">
          <button class="mh-primary" type="button" @click="$emit('start')">
            <span>{{ hasChart ? '继续解盘' : '入山问卦' }}</span>
            <i aria-hidden="true">→</i>
          </button>
          <button class="mh-quiet" type="button" @click="$emit('codex')">先读七术</button>
        </div>

        <ul class="mh-meta" aria-label="平台特点">
          <li>盘面由引擎计算</li>
          <li>解读可换模型</li>
          <li>记录只存本机</li>
        </ul>
      </div>

      <figure class="mh-landscape">
        <div class="mh-landscape-art">
          <InkScene />
          <div class="mh-inscription" aria-hidden="true">
            <b>山门所见</b>
            <i>命</i>
          </div>
        </div>
        <figcaption class="mh-caption">
          <span>山门 · 一念既起</span>
          <i aria-hidden="true"></i>
          <em>不问不占，问则诚之</em>
        </figcaption>
      </figure>

      <aside class="mh-almanac" aria-label="今日历法与最近一盘">
        <header class="mh-almanac-head">
          <span class="mh-almanac-kicker">今日</span>
          <b>{{ dateLine }}</b>
          <i class="mh-almanac-seal" aria-hidden="true">今</i>
        </header>

        <dl class="mh-almanac-grid">
          <div><dt>节气</dt><dd>{{ termLine }}</dd></div>
          <div><dt>旬空</dt><dd>{{ calendar?.xun_kong.join('、') || '—' }}</dd></div>
          <div><dt>时辰</dt><dd>{{ calendar?.hour_gz || '—' }}时</dd></div>
          <div><dt>真太阳时</dt><dd>{{ calendar?.true_solar_used ? '已校正' : '未校正' }}</dd></div>
        </dl>

        <button class="mh-almanac-link" type="button" @click="$emit('archive')">
          <span>起卦历史</span>
          <b>{{ archiveCount }}</b>
          <i aria-hidden="true">→</i>
        </button>

        <button
          v-if="lastEntry"
          class="mh-recent"
          type="button"
          @click="openRecent(lastEntry)"
        >
          <span>最近一盘</span>
          <strong>{{ lastEntry.title || lastEntry.gua_name || '未名盘' }}<i aria-hidden="true">→</i></strong>
          <em>{{ lastEntry.question || '未记所问' }}</em>
        </button>
        <p v-else class="mh-recent is-empty">
          <span>支线</span>
          每成一盘自动收入「卦历」，只存在这台机器上。
        </p>
      </aside>
    </div>

    <section
      ref="routeEl"
      class="mh-scrolls"
      :class="{ 'is-revealed': routeVisible }"
    >
      <header class="mh-section-head">
        <div>
          <span>行卷</span>
          <i aria-hidden="true"></i>
          <em>七术各成一卷，先问事，再看盘</em>
        </div>
        <b>七卷<span> · 七术俱开</span></b>
      </header>

      <div class="mh-volumes">
        <button
          v-for="(m, i) in methods"
          :key="m.key"
          class="mh-volume"
          type="button"
          :style="{ '--i': i }"
          @click="enterMethod(m)"
        >
          <span class="mh-volume-no">{{ m.volume }}<i>{{ m.roman }}</i></span>
          <span class="mh-volume-glyph" aria-hidden="true">{{ m.glyph }}</span>
          <span class="mh-volume-name">{{ m.name }}</span>
          <span class="mh-volume-desc">{{ m.desc }}</span>
          <span class="mh-volume-steps">
            <template v-for="(step, idx) in m.steps" :key="step">
              <em v-if="idx" aria-hidden="true">·</em>
              <i>{{ step }}</i>
            </template>
          </span>
          <span class="mh-volume-foot">
            <span>入卷</span>
            <i aria-hidden="true">→</i>
          </span>
        </button>
      </div>

      <div class="mh-scrolls-foot">
        <button class="mh-quiet" type="button" @click="$emit('archive')">
          查看历史记录<span class="mh-count">{{ archiveCount }}</span>
        </button>
        <button class="mh-quiet" type="button" @click="$emit('codex')">展开七术</button>
      </div>
    </section>
  </section>
</template>