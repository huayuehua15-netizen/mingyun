<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { ACADEMY_METHODS, ACADEMY_METHOD_MAP } from '../data/academy'
import type { AcademyMethodId, AcademyMode } from '../data/academy'
import { HEXAGRAMS, TRIGRAMS } from '../data/hexagrams'
import type { HexagramEntry } from '../data/hexagrams'
import { HEXAGRAM_STUDIES } from '../data/hexagramStudies'
import HexagramFigure from './HexagramFigure.vue'
import GameLesson from './GameLesson.vue'

const props = defineProps<{
  initialMethod?: AcademyMethodId
  initialMode?: AcademyMode
}>()

const emit = defineEmits<{
  (e: 'cast', method: AcademyMethodId): void
  (e: 'home'): void
  (e: 'codex'): void
}>()

const activeId = ref<AcademyMethodId>(
  props.initialMethod && ACADEMY_METHOD_MAP[props.initialMethod] ? props.initialMethod : 'liuyao'
)
const activeMethod = computed(() => ACADEMY_METHOD_MAP[activeId.value])
const mode = ref<AcademyMode>(props.initialMode === 'lesson' ? 'lesson' : 'reader')

watch(
  () => [props.initialMethod, props.initialMode] as const,
  ([next, nextMode]) => {
    if (next && ACADEMY_METHOD_MAP[next] && next !== activeId.value) {
      selectMethod(next)
    }
    if (nextMode) mode.value = nextMode
  }
)

const tocItems = computed(() => [
  { id: 'history', label: '源流', note: '从何而来' },
  { id: 'concepts', label: '核心', note: '怎么读懂' },
  { id: 'study', label: '典籍与入门', note: '从哪里下手' },
  {
    id: 'catalog',
    label: activeMethod.value.id === 'liuyao' ? '六十四卦' : '本卷图鉴',
    note: activeMethod.value.id === 'liuyao' ? '逐卦查阅' : `${activeMethod.value.catalogGroups.length} 组图鉴`
  }
])

function selectMethod(id: AcademyMethodId) {
  if (!ACADEMY_METHOD_MAP[id] || activeId.value === id) return
  activeId.value = id
  hexQuery.value = ''
  palaceFilter.value = 'all'
  selectedHexName.value = null
}

function scrollToSection(section: string) {
  const el = document.getElementById(`academy-${activeId.value}-${section}`)
  if (!el) return
  const reduce = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
  el.scrollIntoView({ behavior: reduce ? 'auto' : 'smooth', block: 'start' })
}

/* ---------- 六十四卦图鉴 ---------- */

const PALACE_HINTS = [
  '刚健开创，重在担当与分寸',
  '和悦沟通，重在关系与口舌',
  '光明依附，重在表达与展示',
  '奋动警醒，重在行动与变化',
  '柔顺渗透，重在沟通与渐进',
  '险陷考验，重在定心与智慧',
  '止静界限，重在收束与沉静',
  '柔顺承载，重在积累与包容'
]

const READ_KEY = 'mingyun.academy.hex.read.v1'
const hexNameSet = new Set(HEXAGRAMS.map((hex) => hex.name))

const hexQuery = ref('')
const palaceFilter = ref<number | 'all'>('all')
const selectedHexName = ref<string | null>(null)
const readNames = ref<Set<string>>(new Set())
const tabsEl = ref<HTMLElement | null>(null)
const dialogRef = ref<HTMLElement | null>(null)
const dialogScrollEl = ref<HTMLElement | null>(null)
const dialogCloseEl = ref<HTMLButtonElement | null>(null)

function onTabKeydown(event: KeyboardEvent, index: number) {
  if (event.altKey || event.ctrlKey || event.metaKey) return
  let target = -1
  if (event.key === 'ArrowLeft') target = (index - 1 + ACADEMY_METHODS.length) % ACADEMY_METHODS.length
  else if (event.key === 'ArrowRight') target = (index + 1) % ACADEMY_METHODS.length
  else if (event.key === 'Home') target = 0
  else if (event.key === 'End') target = ACADEMY_METHODS.length - 1
  if (target < 0) return
  event.preventDefault()
  selectMethod(ACADEMY_METHODS[target].id)
  nextTick(() => {
    const tabs = tabsEl.value?.querySelectorAll<HTMLButtonElement>('[role="tab"]')
    tabs?.[target]?.focus()
  })
}

function loadRead() {
  try {
    const raw = window.localStorage.getItem(READ_KEY)
    if (!raw) return
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return
    readNames.value = new Set(parsed.filter((name): name is string => typeof name === 'string' && hexNameSet.has(name)))
  } catch {
    // 隐私模式或本地存储不可用时，不影响阅读。
  }
}

function persistRead() {
  try {
    window.localStorage.setItem(READ_KEY, JSON.stringify([...readNames.value]))
  } catch {
    // 存不了就只保留本次会话的阅读标记。
  }
}

function markRead(name: string) {
  if (readNames.value.has(name)) return
  readNames.value = new Set([...readNames.value, name])
  persistRead()
}

function clearRead() {
  readNames.value = new Set()
  try {
    window.localStorage.removeItem(READ_KEY)
  } catch {
    // 同上，忽略本地存储异常。
  }
}

const normalizedQuery = computed(() => hexQuery.value.trim().toLowerCase())

const filteredHexagrams = computed(() => {
  const q = normalizedQuery.value
  return HEXAGRAMS.filter((hex) => {
    if (palaceFilter.value !== 'all' && hex.palaceIndex !== palaceFilter.value) return false
    if (!q) return true
    const haystack = [
      hex.name,
      hex.judgment,
      hex.meaning,
      hex.advice,
      hex.palace,
      hex.rank,
      hex.upperTrigram.name,
      hex.lowerTrigram.name,
      hex.upperTrigram.nature,
      hex.lowerTrigram.nature,
      ...hex.keywords
    ]
      .join(' ')
      .toLowerCase()
    return haystack.includes(q)
  }).sort((a, b) => a.palaceIndex - b.palaceIndex || a.rankIndex - b.rankIndex)
})

const hexGroups = computed(() => {
  const groups: {
    palaceIndex: number
    palace: string
    palaceElement: string
    hint: string
    items: HexagramEntry[]
  }[] = []

  for (const hex of filteredHexagrams.value) {
    let group = groups.find((item) => item.palaceIndex === hex.palaceIndex)
    if (!group) {
      group = {
        palaceIndex: hex.palaceIndex,
        palace: hex.palace,
        palaceElement: hex.palaceElement,
        hint: PALACE_HINTS[hex.palaceIndex] || '',
        items: []
      }
      groups.push(group)
    }
    group.items.push(hex)
  }
  return groups
})

const readCount = computed(() => readNames.value.size)
const readPercent = computed(() => (readCount.value / 64) * 100)

function resetHexFilters() {
  hexQuery.value = ''
  palaceFilter.value = 'all'
}

const selectedHex = computed(() => HEXAGRAMS.find((hex) => hex.name === selectedHexName.value) || null)
const selectedStudy = computed(() => (selectedHex.value ? HEXAGRAM_STUDIES[selectedHex.value.name] || null : null))

const LINE_POSITION_NAMES = ['初', '二', '三', '四', '五', '上'] as const

function lineLabelAt(hex: HexagramEntry, position: number) {
  const yang = hex.lines[position - 1]
  if (position === 1) return yang ? '初九' : '初六'
  if (position === 6) return yang ? '上九' : '上六'
  return `${yang ? '九' : '六'}${LINE_POSITION_NAMES[position - 1]}`
}

const selectedShiLabel = computed(() =>
  selectedHex.value ? lineLabelAt(selectedHex.value, selectedHex.value.shi) : ''
)
const selectedYingLabel = computed(() =>
  selectedHex.value ? lineLabelAt(selectedHex.value, selectedHex.value.ying) : ''
)

const selectedIndex = computed(() =>
  selectedHex.value ? filteredHexagrams.value.findIndex((hex) => hex.name === selectedHex.value?.name) : -1
)
const prevHex = computed(() => {
  const list = filteredHexagrams.value
  if (!list.length || selectedIndex.value < 0) return null
  return list[(selectedIndex.value - 1 + list.length) % list.length]
})
const nextHex = computed(() => {
  const list = filteredHexagrams.value
  if (!list.length || selectedIndex.value < 0) return null
  return list[(selectedIndex.value + 1) % list.length]
})

let triggerEl: HTMLElement | null = null

function openHex(hex: HexagramEntry) {
  const active = document.activeElement
  if (active instanceof HTMLElement && !active.closest('.hex-dialog')) {
    triggerEl = active
  }
  selectedHexName.value = hex.name
  markRead(hex.name)
}

function closeHex() {
  selectedHexName.value = null
}

function openRandomHex() {
  const pool = filteredHexagrams.value.length ? filteredHexagrams.value : HEXAGRAMS
  const pick = pool[Math.floor(Math.random() * pool.length)]
  if (pick) openHex(pick)
}

function stepHex(delta: number) {
  const list = filteredHexagrams.value
  if (list.length <= 1 || selectedIndex.value < 0) return
  const next = list[(selectedIndex.value + delta + list.length) % list.length]
  if (next) openHex(next)
}

let bodyLocked = false
let bodyOverflowBefore = ''
let bodyPaddingRightBefore = ''

function lockBody() {
  if (bodyLocked) return
  bodyOverflowBefore = document.body.style.overflow
  bodyPaddingRightBefore = document.body.style.paddingRight
  const scrollbarWidth = window.innerWidth - document.documentElement.clientWidth
  if (scrollbarWidth > 0) {
    const current = Number.parseFloat(window.getComputedStyle(document.body).paddingRight) || 0
    document.body.style.paddingRight = `${current + scrollbarWidth}px`
  }
  document.body.style.overflow = 'hidden'
  bodyLocked = true
}

function unlockBody() {
  if (!bodyLocked) return
  document.body.style.paddingRight = bodyPaddingRightBefore
  document.body.style.overflow = bodyOverflowBefore
  bodyLocked = false
}

let wasHexOpen = false

watch(selectedHexName, async (name) => {
  if (name) {
    const opening = !wasHexOpen
    wasHexOpen = true
    lockBody()
    await nextTick()
    if (dialogScrollEl.value) dialogScrollEl.value.scrollTop = 0
    if (opening) dialogCloseEl.value?.focus({ preventScroll: true })
  } else {
    wasHexOpen = false
    unlockBody()
    const target = triggerEl
    triggerEl = null
    if (target?.isConnected) target.focus({ preventScroll: true })
  }
})

function trapDialogFocus(event: KeyboardEvent) {
  const dialog = dialogRef.value
  if (!dialog) return
  const focusables = Array.from(
    dialog.querySelectorAll<HTMLElement>(
      'button:not([disabled]), a[href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'
    )
  ).filter((el) => el.getClientRects().length > 0)
  if (!focusables.length) {
    event.preventDefault()
    return
  }
  const first = focusables[0]
  const last = focusables[focusables.length - 1]
  const active = document.activeElement instanceof HTMLElement ? document.activeElement : null
  if (event.shiftKey) {
    if (!active || !dialog.contains(active) || active === first) {
      event.preventDefault()
      last.focus()
    }
  } else if (!active || !dialog.contains(active) || active === last) {
    event.preventDefault()
    first.focus()
  }
}

function onWindowKeydown(event: KeyboardEvent) {
  if (!selectedHex.value) return
  if (event.key === 'Tab') {
    trapDialogFocus(event)
  } else if (event.key === 'Escape') {
    event.preventDefault()
    closeHex()
  } else if (event.key === 'ArrowLeft' && !event.altKey && !event.ctrlKey && !event.metaKey) {
    event.preventDefault()
    stepHex(-1)
  } else if (event.key === 'ArrowRight' && !event.altKey && !event.ctrlKey && !event.metaKey) {
    event.preventDefault()
    stepHex(1)
  }
}

onMounted(() => {
  loadRead()
  window.addEventListener('keydown', onWindowKeydown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', onWindowKeydown)
  unlockBody()
})
</script>

<template>
  <section class="academy-view">
    <header class="academy-top">
      <button class="academy-back" type="button" @click="emit('home')">← 案头</button>
      <div class="academy-top-main">
        <h1>七术研习</h1>
        <p>七门术数的源流、核心概念、典籍与图鉴。也可以切到「新手教学」，每术六课，课末带自测。</p>
      </div>
      <div class="academy-top-stats" aria-label="内容规模">
        <span><b>7</b>门术数</span>
        <span><b>42</b>教学课节</span>
        <span><b>64</b>卦象释义</span>
      </div>
    </header>

    <div ref="tabsEl" class="academy-method-tabs" role="tablist" aria-label="选择术数">
      <button
        v-for="(item, index) in ACADEMY_METHODS"
        :key="item.id"
        :id="`academy-tab-${item.id}`"
        class="academy-method-tab"
        :class="{ 'is-active': activeId === item.id }"
        type="button"
        role="tab"
        :aria-selected="activeId === item.id"
        aria-controls="academy-panel"
        :tabindex="activeId === item.id ? 0 : -1"
        @click="selectMethod(item.id)"
        @keydown="onTabKeydown($event, index)"
      >
        <span class="academy-tab-no">0{{ index + 1 }}</span>
        <span class="academy-tab-copy">
          <b>{{ item.name }}</b>
          <em>{{ item.tagline }}</em>
        </span>
      </button>
    </div>

    <div
      id="academy-panel"
      :key="activeId"
      class="academy-panel"
      role="tabpanel"
      :aria-labelledby="`academy-tab-${activeId}`"
    >
      <header class="academy-method-head">
        <div class="academy-method-main">
          <div class="academy-method-meta">
            <span>{{ activeMethod.volume }}</span>
            <i aria-hidden="true"></i>
            <span>{{ activeMethod.era }}</span>
          </div>
          <h2>{{ activeMethod.name }}</h2>
          <p class="academy-method-tagline">{{ activeMethod.tagline }}</p>
          <p class="academy-method-intro">{{ activeMethod.intro }}</p>
          <div class="academy-method-actions">
            <button class="academy-cta" type="button" @click="emit('cast', activeMethod.id)">
              <span>{{ activeMethod.ctaLabel }}</span>
              <i aria-hidden="true">→</i>
            </button>
            <button
              class="academy-ghost"
              type="button"
              :class="{ 'is-on': mode === 'lesson' }"
              @click="mode = mode === 'lesson' ? 'reader' : 'lesson'"
            >
              {{ mode === 'lesson' ? '回到读本' : '新手教学 · 六课' }}
            </button>
            <button v-if="mode === 'reader'" class="academy-ghost" type="button" @click="scrollToSection('catalog')">
              {{ activeMethod.id === 'liuyao' ? '翻六十四卦' : '看本卷图鉴' }}
            </button>
          </div>
        </div>
      </header>

        <div v-if="mode === 'reader'" class="academy-body">
        <aside class="academy-toc" aria-label="本卷目录">
          <span class="academy-toc-kicker">本卷目录</span>
          <nav>
            <button
              v-for="(item, index) in tocItems"
              :key="item.id"
              type="button"
              @click="scrollToSection(item.id)"
            >
              <i>0{{ index + 1 }}</i>
              <span>
                <b>{{ item.label }}</b>
                <em>{{ item.note }}</em>
              </span>
            </button>
          </nav>
          <p class="academy-toc-note">先读源流，再看图鉴；读完一术，不妨带着一个具体问题去起一卦。</p>
        </aside>

        <div class="academy-main">
          <section :id="`academy-${activeId}-history`" class="academy-section">
            <header class="academy-section-head">
              <span class="academy-section-no">01</span>
              <div>
                <h3>源流</h3>
                <p>从何而来，如何成形</p>
              </div>
            </header>
            <div class="academy-history">
              <p v-for="(para, index) in activeMethod.history" :key="index">{{ para }}</p>
            </div>
            <ol class="academy-timeline" :style="{ '--steps': activeMethod.timeline.length }">
              <li v-for="item in activeMethod.timeline" :key="`${item.era}-${item.title}`">
                <span class="academy-timeline-era">{{ item.era }}</span>
                <i class="academy-timeline-dot" aria-hidden="true"></i>
                <b>{{ item.title }}</b>
                <p>{{ item.text }}</p>
              </li>
            </ol>
          </section>

          <section :id="`academy-${activeId}-concepts`" class="academy-section">
            <header class="academy-section-head">
              <span class="academy-section-no">02</span>
              <div>
                <h3>核心概念</h3>
                <p>先抓住读这一术的骨架</p>
              </div>
            </header>
            <div class="academy-concepts">
              <article v-for="(concept, index) in activeMethod.concepts" :key="concept.term" class="academy-concept">
                <span>0{{ index + 1 }}</span>
                <h4>{{ concept.term }}</h4>
                <p>{{ concept.desc }}</p>
              </article>
            </div>
          </section>

          <section :id="`academy-${activeId}-study`" class="academy-section">
            <header class="academy-section-head">
              <span class="academy-section-no">03</span>
              <div>
                <h3>典籍与入门</h3>
                <p>可读的书，与循序渐进的路径</p>
              </div>
            </header>
            <div class="academy-study-grid">
              <div class="academy-classics">
                <h4>可读的典籍</h4>
                <ul>
                  <li v-for="book in activeMethod.classics" :key="book.title">
                    <div>
                      <b>{{ book.title }}</b>
                      <em>{{ book.meta }}</em>
                    </div>
                    <p>{{ book.note }}</p>
                  </li>
                </ul>
              </div>
              <div class="academy-steps">
                <h4>入门次序</h4>
                <ol>
                  <li v-for="(step, index) in activeMethod.steps" :key="step.title">
                    <span>{{ index + 1 }}</span>
                    <div>
                      <b>{{ step.title }}</b>
                      <p>{{ step.text }}</p>
                    </div>
                  </li>
                </ol>
              </div>
            </div>
          </section>

          <section :id="`academy-${activeId}-catalog`" class="academy-section academy-section--catalog">
            <header class="academy-section-head">
              <span class="academy-section-no">04</span>
              <div>
                <h3>{{ activeMethod.catalogTitle }}</h3>
                <p>{{ activeMethod.catalogNote }}</p>
              </div>
            </header>

            <template v-if="activeId === 'liuyao'">
              <div class="hex-lib">
                <aside class="hex-primer" aria-label="新手读卦小抄">
                  <div class="hex-primer-head">
                    <span>读卦小抄</span>
                    <p>第一次翻卦，先把这些名词和读法理清。</p>
                  </div>
                  <ul class="hex-primer-list">
                    <li>
                      <b>卦辞 / 爻辞</b>
                      <span><em>卦辞</em>是一卦总纲；<em>爻辞</em>按初至上六个阶段讲处境；<em>大象辞</em>则从上下卦象引出修身提醒。</span>
                    </li>
                    <li>
                      <b>九 / 六</b>
                      <span>九为阳爻，六为阴爻；六爻自下而上读：初、二、三、四、五、上。如“初九”是最下阳爻，“六二”是第二阴爻。</span>
                    </li>
                    <li>
                      <b>世 / 应</b>
                      <span><em>世爻</em>代表自己或事情主线，<em>应爻</em>代表对方或外部环境；世爻位置由八宫世次推定，不是固定在第一爻。</span>
                    </li>
                    <li>
                      <b>八宫 / 世次</b>
                      <span>八纯卦各领一宫（<em>本宫</em>），其余七卦按一世至五世、<em>游魂</em>、<em>归魂</em>排入；本宫世在六爻，一世在初爻，依次上移，游魂回四爻，归魂归三爻。</span>
                    </li>
                    <li>
                      <b>宫五行·六亲</b>
                      <span>八宫各配五行（乾兑金、震巽木、坎水、离火、坤艮土）；六爻排盘以宫五行为“我”，与各爻五行生克定<em>父母、兄弟、子孙、妻财、官鬼</em>六亲。</span>
                    </li>
                    <li>
                      <b>读卦顺序</b>
                      <span>先看<em>卦象结构</em>与卦辞定大方向，再读大象、整体寓意，最后逐爻对照自己的处境；吉凶是条件提醒，不是现实判决。</span>
                    </li>
                  </ul>
                </aside>

                <div class="hex-toolbar">
                  <label class="hex-search">
                    <svg viewBox="0 0 24 24" aria-hidden="true">
                      <circle cx="10.5" cy="10.5" r="6.5" />
                      <path d="M15.5 15.5 21 21" />
                    </svg>
                    <input
                      v-model="hexQuery"
                      type="text"
                      inputmode="search"
                      placeholder="搜卦名、卦辞、寓意或关键词…"
                      aria-label="搜索六十四卦"
                    />
                    <button
                      v-if="hexQuery"
                      type="button"
                      class="hex-search-clear"
                      aria-label="清空搜索"
                      @click="hexQuery = ''"
                    >
                      ×
                    </button>
                  </label>
                  <button class="hex-tool" type="button" @click="openRandomHex">随手翻一卦</button>
                </div>

                <div class="hex-palace-filter" role="group" aria-label="按八宫筛选">
                  <button
                    type="button"
                    :class="{ 'is-active': palaceFilter === 'all' }"
                    @click="palaceFilter = 'all'"
                  >
                    全部 <em>64</em>
                  </button>
                  <button
                    v-for="(trigram, index) in TRIGRAMS"
                    :key="trigram.name"
                    type="button"
                    :class="{ 'is-active': palaceFilter === index }"
                    @click="palaceFilter = index"
                  >
                    {{ trigram.name }}宫 <em>{{ trigram.element }}</em>
                  </button>
                </div>

                <div class="hex-progress">
                  <div class="hex-progress-copy">
                    <span>已读 <b>{{ readCount }}</b> / 64</span>
                    <button v-if="readCount > 0" type="button" @click="clearRead">清空标记</button>
                  </div>
                  <div
                    class="hex-progress-track"
                    role="progressbar"
                    :aria-valuenow="readCount"
                    aria-valuemin="0"
                    aria-valuemax="64"
                    aria-label="六十四卦阅读进度"
                  >
                    <i :style="{ width: `${readPercent}%` }"></i>
                  </div>
                </div>

                <p class="hex-result-line" aria-live="polite">
                  <template v-if="normalizedQuery || palaceFilter !== 'all'">
                    <span class="hex-result-text">筛得 <b>{{ filteredHexagrams.length }}</b> 卦</span>
                    <button type="button" @click="resetHexFilters">重置筛选</button>
                  </template>
                  <template v-else>
                    <span class="hex-result-text">共 <b>64</b> 卦 · 按八宫次序排列</span>
                  </template>
                </p>

                <div v-if="hexGroups.length" class="hex-groups">
                  <section v-for="group in hexGroups" :key="group.palaceIndex" class="hex-group">
                    <header class="hex-group-head">
                      <div>
                        <h4>{{ group.palace }}</h4>
                        <span>{{ group.palaceElement }} · {{ group.items.length }} 卦</span>
                      </div>
                      <p>{{ group.hint }}</p>
                    </header>
                    <div class="hex-grid">
                      <button
                        v-for="hex in group.items"
                        :key="hex.name"
                        type="button"
                        class="hex-card"
                        :class="{ 'is-read': readNames.has(hex.name) }"
                        :aria-label="`${hex.name}，${hex.keywords.join('、')}，查看卦辞、爻辞与详解`"
                        @click="openHex(hex)"
                      >
                        <div class="hex-card-top">
                          <HexagramFigure :hex="hex" />
                          <div class="hex-card-title">
                            <h5>{{ hex.name }}</h5>
                            <em>{{ hex.palace }} · {{ hex.rank }} · {{ hex.upperTrigram.name }}上{{ hex.lowerTrigram.name }}下</em>
                          </div>
                          <span v-if="readNames.has(hex.name)" class="hex-read-mark" aria-label="已读">已读</span>
                        </div>
                        <p class="hex-card-meaning">{{ hex.meaning }}</p>
                        <div class="hex-card-foot">
                          <span v-for="keyword in hex.keywords" :key="keyword">{{ keyword }}</span>
                          <i aria-hidden="true">→</i>
                        </div>
                      </button>
                    </div>
                  </section>
                </div>

                <div v-else class="hex-empty">
                  <b>没有找到相应的卦</b>
                  <p>试试卦名、上下卦、宫位或关键词，例如“乾”“水”“等待”。</p>
                  <button type="button" @click="resetHexFilters">重置筛选</button>
                </div>
              </div>
            </template>

            <template v-else>
              <div
                v-for="group in activeMethod.catalogGroups"
                :key="group.title"
                class="academy-catalog-group"
              >
                <div class="academy-group-head">
                  <h4>{{ group.title }}</h4>
                  <p v-if="group.note">{{ group.note }}</p>
                </div>
                <div class="academy-catalog-grid" :class="`is-cols-${group.cols || 3}`">
                  <article
                    v-for="item in group.items"
                    :key="`${group.title}-${item.title}`"
                    class="academy-catalog-card"
                    :class="item.tone ? `is-${item.tone}` : ''"
                  >
                    <div class="academy-card-top">
                      <div class="academy-card-title">
                        <h5>{{ item.title }}</h5>
                        <em v-if="item.subtitle">{{ item.subtitle }}</em>
                        <span v-if="item.meta" class="academy-card-badge">{{ item.meta }}</span>
                      </div>
                    </div>
                    <p>{{ item.desc }}</p>
                    <p v-if="item.more" class="academy-card-more">{{ item.more }}</p>
                  </article>
                </div>
              </div>
            </template>
          </section>

          <div class="academy-caution">
            <span>读法说明</span>
            <p>{{ activeMethod.caution }}</p>
          </div>

          <div class="academy-next">
            <div>
              <b>读完这一卷</b>
              <p>看盘时不必急着求断语：先认结构，再找主线，最后才看吉凶。带着一个具体问题去起一盘试试。</p>
            </div>
            <div class="academy-next-actions">
              <button class="academy-cta" type="button" @click="emit('cast', activeMethod.id)">
                <span>{{ activeMethod.ctaLabel }}</span>
                <i aria-hidden="true">→</i>
              </button>
              <button class="academy-ghost" type="button" @click="emit('codex')">回到七术列表</button>
            </div>
          </div>
        </div>
      </div>

      <GameLesson
        v-else
        :key="`lesson-${activeId}`"
        :method-id="activeId"
        @cast="(m) => emit('cast', m)"
        @reader="mode = 'reader'"
      />
    </div>

    <footer class="academy-footnote">
      <template v-if="activeId === 'liuyao'">卦辞、爻辞与大象辞采《周易》通行本，白话解读与图鉴为学习性整理，非唯一解释；传统文化学习资料，不构成专业建议。</template>
      <template v-else>源流、概念、典籍与图鉴为学习性整理，流派口径与师承差异较大，非唯一解释；传统文化学习资料，不构成专业建议。</template>
    </footer>

    <Teleport to="body">
      <Transition name="hex-modal">
        <div v-if="selectedHex" class="hex-modal" role="presentation" @click.self="closeHex">
          <article
            ref="dialogRef"
            class="hex-dialog"
            role="dialog"
            aria-modal="true"
            :aria-label="`${selectedHex.name}卦象详解`"
          >
            <div class="hex-dialog-bar">
              <button
                ref="dialogCloseEl"
                class="hex-dialog-close"
                type="button"
                aria-label="关闭卦象详情"
                @click="closeHex"
              >
                ×
              </button>
            </div>

            <div ref="dialogScrollEl" class="hex-dialog-scroll">
              <header class="hex-dialog-head">
                <div class="hex-dialog-figure">
                  <HexagramFigure :hex="selectedHex" large />
                  <div class="hex-dialog-trigrams">
                    <span>上卦 <b>{{ selectedHex.upperTrigram.name }}</b> {{ selectedHex.upperTrigram.symbol }} · {{ selectedHex.upperTrigram.nature }} · {{ selectedHex.upperTrigram.element }}</span>
                    <span>下卦 <b>{{ selectedHex.lowerTrigram.name }}</b> {{ selectedHex.lowerTrigram.symbol }} · {{ selectedHex.lowerTrigram.nature }} · {{ selectedHex.lowerTrigram.element }}</span>
                  </div>
                </div>
                <div class="hex-dialog-title">
                  <div class="hex-dialog-tags">
                    <span title="八宫归属与世次：本宫、一世至五世、游魂、归魂">{{ selectedHex.palace }} · {{ selectedHex.rank }}</span>
                    <span title="宫五行用于六爻纳甲定六亲：生我者父母、同我者兄弟、我生者子孙、我克者妻财、克我者官鬼">宫五行 {{ selectedHex.palaceElement }}</span>
                    <span title="安世应：本宫世在六爻，一世初爻、二世二爻……游魂四爻、归魂三爻；应爻与世爻中间隔两爻（位置相差三位）">世爻 {{ selectedShiLabel }} · 应爻 {{ selectedYingLabel }}</span>
                  </div>
                  <h2>{{ selectedHex.name }}</h2>
                  <div class="hex-dialog-keywords">
                    <span v-for="keyword in selectedHex.keywords" :key="keyword">{{ keyword }}</span>
                  </div>
                </div>
              </header>

              <div class="hex-dialog-body">
                <section v-if="selectedStudy" class="hex-dialog-block hex-dialog-structure">
                  <span class="hex-dialog-label">卦象结构 · 上下相成</span>
                  <p>{{ selectedStudy.structure }}</p>
                </section>
                <section class="hex-dialog-block">
                  <span class="hex-dialog-label">卦辞 · 总纲</span>
                  <div class="hex-dialog-copy">
                    <blockquote>{{ selectedHex.judgment }}</blockquote>
                    <p v-if="selectedStudy" class="hex-dialog-gloss">
                      <b>白话</b>{{ selectedStudy.gloss }}
                    </p>
                  </div>
                </section>
                <section v-if="selectedStudy" class="hex-dialog-block">
                  <span class="hex-dialog-label">大象辞 · 取象</span>
                  <div class="hex-dialog-copy">
                    <blockquote class="is-image">{{ selectedStudy.image }}</blockquote>
                    <p class="hex-dialog-gloss">
                      <b>白话</b>{{ selectedStudy.imageNote }}
                    </p>
                  </div>
                </section>
                <section class="hex-dialog-block">
                  <span class="hex-dialog-label">整体寓意</span>
                  <p>{{ selectedHex.meaning }}</p>
                </section>
                <section class="hex-dialog-block hex-dialog-advice">
                  <span class="hex-dialog-label">一句提醒</span>
                  <p>{{ selectedHex.advice }}</p>
                </section>

                <section v-if="selectedHex.domains" class="hex-dialog-block hex-dialog-domains">
                  <span class="hex-dialog-label">分域参考 · 传统取象</span>
                  <div class="hex-dialog-domain-grid">
                    <div class="hex-dialog-domain"><b>事业</b><span>{{ selectedHex.domains.career }}</span></div>
                    <div class="hex-dialog-domain"><b>感情</b><span>{{ selectedHex.domains.love }}</span></div>
                    <div class="hex-dialog-domain"><b>财运</b><span>{{ selectedHex.domains.wealth }}</span></div>
                    <div class="hex-dialog-domain"><b>应期</b><span>{{ selectedHex.domains.timing }}</span></div>
                  </div>
                  <p class="hex-dialog-domain-note">
                    以上为按卦义归纳的传统取象参考；实际断卦须与所问之事、用神旺衰与动变结合，不构成独立结论。
                  </p>
                </section>

                <section v-if="selectedStudy" class="hex-dialog-block hex-dialog-lines-block">
                  <div class="hex-dialog-label hex-dialog-label--stack">
                    <span>六爻爻辞</span>
                    <em>自下而上：初 → 上</em>
                  </div>
                  <div class="hex-dialog-lines">
                    <p class="hex-dialog-lines-hint">
                      九为阳爻，六为阴爻；标「世」为自己或主线，标「应」为对方或环境。
                    </p>
                    <ol class="hex-line-list">
                      <li
                        v-for="line in selectedStudy.lines"
                        :key="line.label"
                        class="hex-line-item"
                        :class="{ 'is-shi': line.position === selectedHex.shi, 'is-ying': line.position === selectedHex.ying }"
                      >
                        <div class="hex-line-head">
                          <span class="hex-line-glyph" :class="line.yang ? 'is-yang' : 'is-yin'" aria-hidden="true">
                            <i></i><i v-if="!line.yang"></i>
                          </span>
                          <b>{{ line.label }}</b>
                          <span class="hex-line-pos">{{ line.yang ? '阳爻' : '阴爻' }}</span>
                          <span v-if="line.position === selectedHex.shi" class="hex-line-badge is-shi">世</span>
                          <span v-if="line.position === selectedHex.ying" class="hex-line-badge is-ying">应</span>
                        </div>
                        <p class="hex-line-text">{{ line.text }}</p>
                        <p class="hex-line-note">{{ line.note }}</p>
                      </li>
                    </ol>
                    <div v-if="selectedStudy.extra" class="hex-line-extra">
                      <div class="hex-line-head">
                        <span
                          class="hex-line-glyph"
                          :class="selectedStudy.extra.yang ? 'is-yang' : 'is-yin'"
                          aria-hidden="true"
                        >
                          <i></i><i v-if="!selectedStudy.extra.yang"></i>
                        </span>
                        <b>{{ selectedStudy.extra.label }}</b>
                        <span class="hex-line-pos">六爻皆变时参看</span>
                      </div>
                      <p class="hex-line-text">{{ selectedStudy.extra.text }}</p>
                      <p class="hex-line-note">{{ selectedStudy.extra.note }}</p>
                    </div>
                  </div>
                </section>

                <section v-if="selectedStudy" class="hex-dialog-tip">
                  <span>读卦提示</span>
                  <p>{{ selectedStudy.tip }}</p>
                </section>

                <p class="hex-dialog-disclaimer">
                  卦辞、爻辞与大象辞为通行本原文；卦象结构、白话译解与爻辞象意为帮助入门的通行解读，不同注家说法略有差异。
                </p>
              </div>

              <footer v-if="filteredHexagrams.length > 1" class="hex-dialog-foot">
                <button type="button" class="hex-step" @click="stepHex(-1)">
                  <span>← 上一卦</span>
                  <em>{{ prevHex?.name || '—' }}</em>
                </button>
                <span class="hex-dialog-progress">{{ selectedIndex + 1 }} / {{ filteredHexagrams.length }}</span>
                <button type="button" class="hex-step is-next" @click="stepHex(1)">
                  <span>下一卦 →</span>
                  <em>{{ nextHex?.name || '—' }}</em>
                </button>
              </footer>
            </div>
          </article>
        </div>
      </Transition>
    </Teleport>
  </section>
</template>
<style scoped>
/* 去 DEMO 化第二波：教学页工具化 */
.academy-view {
  max-width: 1120px;
  margin: 0 auto;
  padding: 10px 0 40px;
  animation: none;
}

.academy-top {
  display: flex;
  align-items: flex-start;
  gap: 16px;
  padding: 8px 0 14px;
  border-bottom: 1px solid var(--line);
}

.academy-back {
  flex: none;
  border: 0;
  background: none;
  padding: 3px 0 0;
  font: inherit;
  font-size: 13px;
  color: var(--ink-2);
  cursor: pointer;
}

.academy-back:hover {
  color: var(--azure);
}

.academy-top-main {
  flex: 1;
  min-width: 0;
}

.academy-top-main h1 {
  margin: 0;
  font-family: inherit;
  font-size: 20px;
  font-weight: 600;
  letter-spacing: 0;
  color: var(--ink);
}

.academy-top-main p {
  margin: 4px 0 0;
  max-width: 640px;
  font-size: 12.5px;
  line-height: 1.7;
  color: var(--ink-2);
}

.academy-top-stats {
  display: flex;
  gap: 18px;
  padding-top: 4px;
  font-size: 12px;
  color: var(--ink-2);
  white-space: nowrap;
}

.academy-top-stats b {
  margin-right: 4px;
  font-size: 15px;
  font-weight: 600;
  color: var(--ink);
  font-variant-numeric: tabular-nums;
}

.academy-method-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 14px;
  padding: 6px;
  border: 1px solid var(--line);
  border-radius: 4px;
  background: var(--paper-2);
  box-shadow: none;
}

.academy-method-tab {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-height: 0;
  padding: 6px 12px;
  border: 0;
  border-radius: 3px;
  background: transparent;
}

.academy-method-tab:hover {
  background: var(--paper-hover);
}

.academy-method-tab.is-active {
  background: var(--fill-solid);
}

.academy-tab-no {
  position: static;
  font-family: inherit;
  font-size: 10px;
  letter-spacing: 0;
  color: var(--mute-text);
  font-variant-numeric: tabular-nums;
}

.academy-tab-copy {
  flex-direction: row;
  align-items: baseline;
  gap: 6px;
  margin-top: 0;
}

.academy-tab-copy b {
  font-size: 13px;
  font-weight: 600;
  color: var(--ink);
}

.academy-tab-copy em {
  font-size: 11px;
  font-style: normal;
  color: var(--mute-text);
}

.academy-method-tab.is-active .academy-tab-no,
.academy-method-tab.is-active .academy-tab-copy em {
  color: var(--mute-text);
}

.academy-method-tab.is-active .academy-tab-copy b {
  color: var(--azure);
}

.academy-panel {
  margin-top: 14px;
}

.academy-method-head {
  display: block;
  padding: 14px 0 16px;
  border: 0;
  border-bottom: 1px solid var(--line);
  background: transparent;
  box-shadow: none;
}

.academy-method-meta {
  gap: 8px;
  font-size: 11px;
  letter-spacing: 0;
  color: var(--mute-text);
}

.academy-method-meta i {
  width: 3px;
  height: 3px;
  border-radius: 50%;
  background: var(--line);
}

.academy-method-head h2 {
  margin: 4px 0 0;
  font-family: inherit;
  font-size: 22px;
  font-weight: 600;
  letter-spacing: 0;
}

.academy-method-tagline {
  margin: 4px 0 0;
  font-family: inherit;
  font-size: 13px;
  letter-spacing: 0;
  color: var(--azure);
}

.academy-method-intro {
  max-width: 760px;
  margin: 8px 0 0;
  font-size: 13px;
  line-height: 1.75;
  color: var(--ink-2);
}

.academy-method-actions {
  gap: 8px;
  margin-top: 12px;
}

.academy-cta,
.academy-ghost {
  gap: 6px;
  height: 34px;
  padding: 0 14px;
  border-radius: 3px;
  font-family: inherit;
  font-size: 13px;
  letter-spacing: 0;
}

.academy-cta {
  border: 1px solid var(--edge-strong);
  background: var(--fill-solid);
  color: var(--fill-solid-ink);
}

.academy-cta:hover {
  background: var(--fill-solid);
  filter: brightness(1.09);
}

.academy-ghost {
  border: 1px solid var(--line);
  background: var(--paper-2);
  color: var(--ink);
}

.academy-ghost:hover,
.academy-ghost.is-on {
  border-color: var(--ink);
  color: var(--ink);
}

.academy-body {
  grid-template-columns: 176px minmax(0, 1fr);
  gap: 32px;
  margin-top: 20px;
}

.academy-section {
  padding-bottom: 26px;
  margin-bottom: 26px;
}

.academy-section-head {
  gap: 10px;
  margin-bottom: 14px;
}

.academy-section-head h3 {
  font-size: 16px;
  letter-spacing: 0;
}

.academy-next {
  gap: 20px;
  margin-top: 18px;
  padding: 16px 18px;
  border: 1px solid var(--line);
  border-radius: 4px;
  background: var(--paper-2);
}

.academy-next b {
  font-size: 14px;
  font-weight: 600;
  color: var(--ink);
}

.academy-next p {
  margin: 4px 0 0;
  font-size: 12.5px;
  line-height: 1.7;
  color: var(--ink-2);
}

.academy-footnote {
  margin-top: 18px;
  padding-top: 12px;
  border-top: 1px solid var(--line-2);
  font-size: 12px;
  letter-spacing: 0;
}

@media (max-width: 900px) {
  .academy-top {
    flex-wrap: wrap;
  }

  .academy-top-stats {
    width: 100%;
    padding-top: 0;
  }

  .academy-body {
    grid-template-columns: minmax(0, 1fr);
    gap: 18px;
  }

  .academy-toc {
    position: static;
  }

  .academy-next {
    flex-direction: column;
    align-items: flex-start;
  }
}
</style>
