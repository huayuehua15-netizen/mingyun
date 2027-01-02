<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { LESSON_COURSES } from '../data/lessons'
import type { LessonCourse, LessonUnit } from '../data/lessons'
import { DRILLS } from '../data/drills'
import type { Drill } from '../data/drills'
import { LESSON_EXTRAS } from '../data/lessonExtras'
import type { AcademyMethodId } from '../data/academy'

const props = defineProps<{
  methodId: AcademyMethodId
}>()

const emit = defineEmits<{
  (e: 'cast', method: AcademyMethodId): void
  (e: 'reader'): void
}>()

const STORAGE_KEY = 'mingyun.lesson.v1'

const course = computed<LessonCourse>(() => LESSON_COURSES[props.methodId])

function loadDone(): Record<string, string[]> {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) return {}
    const parsed = JSON.parse(raw) as Record<string, unknown>
    return parsed && typeof parsed === 'object' ? (parsed as Record<string, string[]>) : {}
  } catch {
    return {}
  }
}

const doneMap = ref<Record<string, string[]>>(loadDone())

function persist() {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(doneMap.value))
  } catch {
    /* 存储不可用时降级为内存进度 */
  }
}

const doneIds = computed<string[]>(() => doneMap.value[props.methodId] ?? [])
const totalMinutes = computed(() => course.value.lessons.reduce((sum, l) => sum + l.minutes, 0))
const finished = computed(() => course.value.lessons.every((l) => doneIds.value.includes(l.id)))
const started = computed(() => doneIds.value.length > 0)
const mode = ref<'home' | 'lesson'>('home')
const activeIndex = ref(0)
const active = computed<LessonUnit>(() => course.value.lessons[activeIndex.value])
/** 原典补充：古籍原文引文（refs）与古籍卦例（classic），见 data/lessonExtras.ts。 */
const activeExtras = computed(() => LESSON_EXTRAS[active.value.id] ?? null)

watch(
  () => props.methodId,
  () => {
    mode.value = 'home'
    activeIndex.value = 0
    answers.value = {}
    reveal.value = {}
  },
)

// —— 自测 ——
const answers = ref<Record<string, number>>({})
const reveal = ref<Record<string, boolean>>({})

function answerKey(lessonId: string, qIndex: number) {
  return `${lessonId}:${qIndex}`
}

function pick(unit: LessonUnit, qIndex: number, optIndex: number) {
  answers.value[answerKey(unit.id, qIndex)] = optIndex
  reveal.value[answerKey(unit.id, qIndex)] = true
}

function answerFor(unit: LessonUnit, qIndex: number): number | undefined {
  return answers.value[answerKey(unit.id, qIndex)]
}

function revealed(unit: LessonUnit, qIndex: number): boolean {
  return !!reveal.value[answerKey(unit.id, qIndex)]
}

function lessonPassed(unit: LessonUnit): boolean {
  const quizOk = unit.quiz.every((q, i) => answerFor(unit, i) === q.answer)
  return quizOk && drillsAllDone(unit)
}

function resetQuiz() {
  answers.value = {}
  reveal.value = {}
  pickAnswer.value = {}
  pickReveal.value = {}
  orderSeq.value = {}
  locatePicked.value = {}
}

// —— 演练（盘上练一练） ——
const pickAnswer = ref<Record<string, number>>({})
const pickReveal = ref<Record<string, boolean>>({})
const orderSeq = ref<Record<string, number[]>>({})
const locatePicked = ref<Record<string, number[]>>({})

function drillsFor(lessonId: string): Drill[] {
  return DRILLS[lessonId] ?? []
}

function drillKey(lessonId: string, index: number) {
  return `${lessonId}:${index}`
}

function drillPickDone(lessonId: string, index: number, drill: Extract<Drill, { kind: 'pick' }>): boolean {
  const key = drillKey(lessonId, index)
  return pickReveal.value[key] === true && pickAnswer.value[key] === drill.answer
}

function drillOrderDone(lessonId: string, index: number, drill: Extract<Drill, { kind: 'order' }>): boolean {
  const seq = orderSeq.value[drillKey(lessonId, index)]
  if (!seq || seq.length !== drill.order.length) return false
  return seq.every((v, i) => v === drill.order[i])
}

function drillLocateDone(lessonId: string, index: number, drill: Extract<Drill, { kind: 'locate' }>): boolean {
  const picked = locatePicked.value[drillKey(lessonId, index)]
  if (!picked) return false
  return drill.answers.length === picked.length && drill.answers.every((a) => picked.includes(a))
}

function drillCompleted(lessonId: string, index: number, drill: Drill): boolean {
  if (drill.kind === 'pick') return drillPickDone(lessonId, index, drill)
  if (drill.kind === 'order') return drillOrderDone(lessonId, index, drill)
  return drillLocateDone(lessonId, index, drill)
}

function drillsAllDone(unit: LessonUnit): boolean {
  const list = drillsFor(unit.id)
  return list.every((d, i) => drillCompleted(unit.id, i, d))
}

function pickDrill(lessonId: string, index: number, opt: number) {
  pickAnswer.value[drillKey(lessonId, index)] = opt
  pickReveal.value[drillKey(lessonId, index)] = true
}

function orderStep(lessonId: string, index: number, stepIdx: number, total: number) {
  const key = drillKey(lessonId, index)
  const seq = [...(orderSeq.value[key] ?? [])]
  if (seq.includes(stepIdx)) return
  if (seq.length >= total) return
  seq.push(stepIdx)
  orderSeq.value[key] = seq
}

function orderUndo(lessonId: string, index: number) {
  const key = drillKey(lessonId, index)
  const seq = [...(orderSeq.value[key] ?? [])]
  seq.pop()
  orderSeq.value[key] = seq
}

function locateCell(lessonId: string, index: number, cellIdx: number, answers: number[]) {
  const key = drillKey(lessonId, index)
  const picked = [...(locatePicked.value[key] ?? [])]
  const at = picked.indexOf(cellIdx)
  if (at >= 0) picked.splice(at, 1)
  else if (answers.includes(cellIdx) || picked.length < answers.length) picked.push(cellIdx)
  locatePicked.value[key] = picked
}

function locateWrongHint(lessonId: string, index: number, cellIdx: number, drill: Extract<Drill, { kind: 'locate' }>): string {
  const picked = locatePicked.value[drillKey(lessonId, index)] ?? []
  if (!picked.includes(cellIdx)) return ''
  if (drill.answers.includes(cellIdx)) return ''
  return drill.hints[cellIdx] ?? '这一格不对。'
}

function openLesson(index: number) {
  activeIndex.value = index
  resetQuiz()
  mode.value = 'lesson'
}

function go(delta: number) {
  const next = activeIndex.value + delta
  if (next < 0 || next >= course.value.lessons.length) return
  activeIndex.value = next
  resetQuiz()
}

function startOrResume() {
  if (!started.value) {
    openLesson(0)
    return
  }
  const idx = course.value.lessons.findIndex((l) => !doneIds.value.includes(l.id))
  openLesson(idx >= 0 ? idx : 0)
}

function toggleDone() {
  const list = [...doneIds.value]
  const idx = list.indexOf(active.value.id)
  if (idx >= 0) {
    list.splice(idx, 1)
  } else {
    if (!lessonPassed(active.value)) return
    list.push(active.value.id)
  }
  doneMap.value = { ...doneMap.value, [props.methodId]: list }
  persist()
}

function quizMark(unit: LessonUnit, qIndex: number, optIndex: number): string {
  const q = unit.quiz[qIndex]
  if (optIndex === q.answer) return '对'
  if (answerFor(unit, qIndex) === optIndex) return '误'
  return ''
}
</script>

<template>
  <div class="lesson-view">
    <!-- 课程总览 -->
    <section v-if="mode === 'home'" class="lesson-home">
      <header class="lesson-home-head">
        <div class="lesson-home-main">
          <span class="lesson-kicker">新手教学 · {{ course.name }}</span>
          <h2>{{ course.tagline }}</h2>
          <p class="lesson-summary">{{ course.intro }}</p>
        </div>
        <div class="lesson-home-side">
          <div class="lesson-hero-stat"><b>{{ course.lessons.length }}</b><span>课</span></div>
          <div class="lesson-hero-stat"><b>{{ totalMinutes }}</b><span>分钟</span></div>
          <button class="lesson-ghost" type="button" @click="emit('reader')">先翻读本 →</button>
        </div>
      </header>

      <ol class="lesson-list" aria-label="课程列表">
        <li v-for="(unit, index) in course.lessons" :key="unit.id">
          <button type="button" class="lesson-row" @click="openLesson(index)">
            <span class="lesson-row-no" :class="{ 'is-done': doneIds.includes(unit.id) }" aria-hidden="true">
              {{ doneIds.includes(unit.id) ? '✓' : '0' + (index + 1) }}
            </span>
            <span class="lesson-row-copy">
              <b>{{ unit.title }}</b>
              <em>{{ unit.summary }}</em>
            </span>
            <span class="lesson-row-meta">
              <em v-if="LESSON_EXTRAS[unit.id]" class="lesson-row-origin">原典</em>
              {{ unit.minutes }} 分钟
            </span>
          </button>
        </li>
      </ol>

      <footer class="lesson-home-foot">
        <button class="lesson-cta" type="button" @click="startOrResume">
          {{ finished ? '再读一遍' : started ? '继续学习' : '开始第一课' }}
          <i aria-hidden="true">→</i>
        </button>
        <div v-if="finished" class="lesson-seal" role="status" aria-label="已结业">
          <b>已结业</b>
          <span>{{ course.name }} · 六课全读</span>
        </div>
        <p v-else class="lesson-home-note">
          每课末尾有两道自测题，答对才计入完成；进度存在本机浏览器，随时可续。
        </p>
      </footer>
    </section>

    <!-- 单课视图 -->
    <template v-else>
      <header class="lesson-head">
        <div class="lesson-head-main">
          <span class="lesson-kicker">{{ course.name }} · 第 {{ activeIndex + 1 }} 课 · 约 {{ active.minutes }} 分钟</span>
          <h2>{{ active.title }}</h2>
          <p class="lesson-summary">{{ active.summary }}</p>
        </div>
        <div class="lesson-head-side">
          <div
            class="lesson-progress"
            role="status"
            :aria-label="`已完成 ${doneIds.length} 课`"
            :style="{ '--lesson-done': doneIds.length, '--lesson-total': course.lessons.length }"
          >
            <span><b>{{ doneIds.length }}</b>/{{ course.lessons.length }}</span>
            <i aria-hidden="true"></i>
          </div>
          <button class="lesson-ghost" type="button" @click="mode = 'home'">回总览</button>
        </div>
      </header>

      <nav class="lesson-steps" aria-label="课程导航">
        <button
          v-for="(unit, index) in course.lessons"
          :key="unit.id"
          type="button"
          class="lesson-step"
          :class="{ 'is-active': index === activeIndex, 'is-done': doneIds.includes(unit.id) }"
          @click="openLesson(index)"
        >
          <i aria-hidden="true">{{ doneIds.includes(unit.id) ? '✓' : String(index + 1) }}</i>
          <span>{{ unit.title }}</span>
        </button>
      </nav>

      <article class="lesson-body" :key="active.id">
        <template v-for="(block, bi) in active.blocks" :key="bi">
          <p v-if="block.kind === 'p'" class="lesson-p">{{ block.text }}</p>

          <section v-else-if="block.kind === 'terms'" class="lesson-terms">
            <h3 v-if="block.title">{{ block.title }}</h3>
            <dl>
              <div v-for="item in block.items" :key="item.term" class="lesson-term">
                <dt>{{ item.term }}</dt>
                <dd>{{ item.desc }}</dd>
              </div>
            </dl>
          </section>

          <section v-else-if="block.kind === 'points'" class="lesson-points">
            <h3 v-if="block.title">{{ block.title }}</h3>
            <ul>
              <li v-for="(item, pi) in block.items" :key="pi">{{ item }}</li>
            </ul>
          </section>

          <section v-else-if="block.kind === 'board'" class="lesson-board">
            <h3>{{ block.title }}</h3>
            <ol>
              <li v-for="row in block.rows" :key="row.label">
                <b>{{ row.label }}</b>
                <span>{{ row.text }}</span>
              </li>
            </ol>
          </section>

          <section v-else-if="block.kind === 'example'" class="lesson-example">
            <h3>{{ block.title }}</h3>
            <ul>
              <li v-for="(line, li) in block.lines" :key="li">{{ line }}</li>
            </ul>
            <p class="lesson-example-takeaway"><b>要领</b>{{ block.takeaway }}</p>
          </section>

          <aside v-else-if="block.kind === 'tip'" class="lesson-callout lesson-callout--tip">
            <span aria-hidden="true">诀</span>
            <p>{{ block.text }}</p>
          </aside>

          <aside v-else-if="block.kind === 'warn'" class="lesson-callout lesson-callout--warn">
            <span aria-hidden="true">戒</span>
            <p>{{ block.text }}</p>
          </aside>
        </template>

        <!-- 原典：古籍原文引文 -->
        <section v-if="activeExtras?.refs?.length" class="lesson-refs">
          <h3>原典引文</h3>
          <blockquote v-for="(item, ri) in activeExtras.refs" :key="ri" class="lesson-ref">
            <p>{{ item.text }}</p>
            <cite>——《{{ item.source }}》</cite>
          </blockquote>
        </section>

        <!-- 古籍卦例 -->
        <section v-if="activeExtras?.classic" class="lesson-classic">
          <header class="lesson-classic-head">
            <span class="lesson-classic-tag">古籍卦例</span>
            <h3>{{ activeExtras.classic.title }}</h3>
            <cite>——《{{ activeExtras.classic.source }}》</cite>
          </header>
          <p v-for="(line, li) in activeExtras.classic.lines" :key="li" class="lesson-classic-line">{{ line }}</p>
          <p class="lesson-classic-takeaway"><b>按</b>{{ activeExtras.classic.takeaway }}</p>
        </section>

        <!-- 盘上练一练 -->
        <section v-if="drillsFor(active.id).length" class="lesson-drill">
          <h3>盘上练一练</h3>
          <p class="lesson-quiz-note">演练全对 + 自测全对，本课才能记为已读；点错可以撤回重试。</p>
          <div v-for="(drill, di) in drillsFor(active.id)" :key="di" class="lesson-drill-item" :class="{ 'is-done': drillCompleted(active.id, di, drill) }">
            <h4>{{ di + 1 }}. {{ drill.prompt }}</h4>

            <!-- pick -->
            <div v-if="drill.kind === 'pick'" class="lesson-quiz-options">
              <button
                v-for="(opt, oi) in drill.options"
                :key="oi"
                type="button"
                class="lesson-quiz-opt"
                :class="{
                  'is-picked': pickAnswer[drillKey(active.id, di)] === oi,
                  'is-right': pickReveal[drillKey(active.id, di)] && oi === drill.answer,
                  'is-wrong': pickReveal[drillKey(active.id, di)] && pickAnswer[drillKey(active.id, di)] === oi && oi !== drill.answer,
                }"
                @click="pickDrill(active.id, di, oi)"
              >
                <i aria-hidden="true">{{ pickReveal[drillKey(active.id, di)] && oi === drill.answer ? '对' : pickReveal[drillKey(active.id, di)] && pickAnswer[drillKey(active.id, di)] === oi ? '误' : '' }}</i>
                <span>{{ opt }}</span>
              </button>
            </div>
            <p v-if="drill.kind === 'pick' && pickReveal[drillKey(active.id, di)]" class="lesson-quiz-explain">{{ drill.explain }}</p>

            <!-- order -->
            <template v-else-if="drill.kind === 'order'">
              <ol class="lesson-drill-order">
                <li v-for="(step, si) in drill.steps" :key="si">
                  <button
                    type="button"
                    class="lesson-order-step"
                    :class="{ 'is-chosen': (orderSeq[drillKey(active.id, di)] ?? []).includes(si) }"
                    @click="orderStep(active.id, di, si, drill.order.length)"
                  >
                    <i aria-hidden="true">{{ (orderSeq[drillKey(active.id, di)] ?? []).indexOf(si) >= 0 ? (orderSeq[drillKey(active.id, di)] ?? []).indexOf(si) + 1 : '+' }}</i>
                    <span>{{ step }}</span>
                  </button>
                </li>
              </ol>
              <div class="lesson-order-foot">
                <span>已点 {{ (orderSeq[drillKey(active.id, di)] ?? []).length }} / {{ drill.order.length }} 步</span>
                <button class="lesson-ghost" type="button" @click="orderUndo(active.id, di)">撤回一步</button>
              </div>
              <p v-if="drillOrderDone(active.id, di, drill)" class="lesson-quiz-explain">{{ drill.explain }}</p>
            </template>

            <!-- locate -->
            <template v-else-if="drill.kind === 'locate'">
              <div class="lesson-locate-grid" :style="{ '--locate-cols': drill.cols }">
                <button
                  v-for="(cell, ci) in drill.cells"
                  :key="ci"
                  type="button"
                  class="lesson-locate-cell"
                  :class="{
                    'is-picked': (locatePicked[drillKey(active.id, di)] ?? []).includes(ci),
                    'is-right': (locatePicked[drillKey(active.id, di)] ?? []).includes(ci) && drill.answers.includes(ci),
                    'is-wrong': (locatePicked[drillKey(active.id, di)] ?? []).includes(ci) && !drill.answers.includes(ci),
                  }"
                  @click="locateCell(active.id, di, ci, drill.answers)"
                >{{ cell }}</button>
              </div>
              <p class="lesson-locate-hint" role="status">
                {{ (locatePicked[drillKey(active.id, di)] ?? []).length ? ((locatePicked[drillKey(active.id, di)] ?? []).filter((c) => !drill.answers.includes(c)).map((c) => locateWrongHint(active.id, di, c, drill)).filter(Boolean)[0] ?? '有已选中的正确位置，继续补齐或撤掉错格。') : '在盘上点选你认为正确的位置。' }}
              </p>
              <p v-if="drillLocateDone(active.id, di, drill)" class="lesson-quiz-explain">{{ drill.explain }}</p>
            </template>
          </div>
        </section>

        <section class="lesson-quiz">
          <h3>课末自测</h3>
          <p class="lesson-quiz-note">答对全部题目，方可把本课记为已读。</p>
          <div v-for="(q, qi) in active.quiz" :key="qi" class="lesson-quiz-item">
            <h4>{{ qi + 1 }}. {{ q.q }}</h4>
            <div class="lesson-quiz-options">
              <button
                v-for="(opt, oi) in q.options"
                :key="oi"
                type="button"
                class="lesson-quiz-opt"
                :class="{
                  'is-picked': answerFor(active, qi) === oi,
                  'is-right': revealed(active, qi) && oi === q.answer,
                  'is-wrong': revealed(active, qi) && answerFor(active, qi) === oi && oi !== q.answer,
                }"
                @click="pick(active, qi, oi)"
              >
                <i aria-hidden="true">{{ quizMark(active, qi, oi) }}</i>
                <span>{{ opt }}</span>
              </button>
            </div>
            <p v-if="revealed(active, qi)" class="lesson-quiz-explain">{{ q.explain }}</p>
          </div>
        </section>

        <footer class="lesson-foot">
          <button class="lesson-ghost" type="button" :disabled="activeIndex === 0" @click="go(-1)">
            ← 上一课
          </button>
          <button
            class="lesson-done"
            type="button"
            :class="{ 'is-done': doneIds.includes(active.id) }"
            :disabled="!lessonPassed(active)"
            @click="toggleDone"
          >
            {{ doneIds.includes(active.id) ? '已读 · 点击撤回' : lessonPassed(active) ? '演练与自测通过 · 记为本课已读' : drillsAllDone(active) ? '演练已过 · 完成自测即可' : '先过演练与自测' }}
          </button>
          <button
            v-if="activeIndex < course.lessons.length - 1"
            class="lesson-next"
            type="button"
            @click="go(1)"
          >
            下一课 →
          </button>
          <button v-else class="lesson-next" type="button" @click="mode = 'home'">
            回总览 →
          </button>
        </footer>
      </article>
    </template>
  </div>
</template>

<style scoped>
/* 去 DEMO 化第二波：教学课页收平 */
.lesson-home,
.lesson-head,
.lesson-body {
  border-radius: 4px;
  box-shadow: none;
}

.lesson-home {
  gap: 12px;
  padding: 16px 18px 14px;
}

.lesson-home-head {
  gap: 16px;
}

.lesson-kicker {
  font-size: 11.5px;
  letter-spacing: 0;
  color: var(--mute-text);
}

.lesson-home-main h2 {
  margin: 6px 0 0;
  font-family: inherit;
  font-size: 19px;
  font-weight: 600;
  letter-spacing: 0;
}

.lesson-summary {
  margin: 6px 0 0;
  font-size: 13px;
  line-height: 1.75;
  color: var(--ink-2);
}

.lesson-home-side {
  flex-direction: row;
  align-items: center;
  gap: 14px;
}

.lesson-hero-stat b {
  font-size: 18px;
}

.lesson-seal {
  flex-direction: row;
  align-items: baseline;
  gap: 8px;
  padding: 6px 10px;
  border: 1px solid var(--line);
  border-radius: 3px;
  background: var(--paper-2);
  color: var(--ink);
  font-size: 12px;
  transform: none;
}

.lesson-seal b {
  font-size: 12px;
  font-weight: 600;
  color: var(--v-ok);
}

.lesson-cta {
  border-radius: 3px;
  letter-spacing: 0;
}

.lesson-head {
  padding: 14px 16px 12px;
}

.lesson-head h2 {
  font-family: inherit;
  font-size: 19px;
  font-weight: 600;
  letter-spacing: 0;
}

.lesson-body {
  gap: 14px;
  padding: 18px 20px 16px;
}

@media (max-width: 760px) {
  .lesson-home-head {
    flex-direction: column;
  }

  .lesson-home-side {
    flex-wrap: wrap;
  }
}

.lesson-row-origin {
  display: inline-block;
  margin-right: 6px;
  padding: 0 5px;
  border: 1px solid var(--line);
  border-radius: 2px;
  font-size: 10.5px;
  font-style: normal;
  color: var(--stone);
  vertical-align: 1px;
}

/* 原典引文：古籍原文 + 出处 */
.lesson-refs {
  padding-top: 12px;
  border-top: 1px solid var(--line);
}

.lesson-refs h3 {
  margin: 0 0 8px;
  font-size: 14px;
  font-weight: 600;
  color: var(--ink);
}

.lesson-ref {
  margin: 0 0 10px;
  padding: 8px 12px;
  border-left: 2px solid var(--line);
  background: var(--paper);
}

.lesson-ref:last-child {
  margin-bottom: 0;
}

.lesson-ref p {
  margin: 0;
  font-size: 13.5px;
  line-height: 1.85;
  color: var(--ink);
}

.lesson-ref cite {
  display: block;
  margin-top: 4px;
  font-style: normal;
  font-size: 11.5px;
  color: var(--mute-text);
  text-align: right;
}

/* 古籍卦例：原典案例块 */
.lesson-classic {
  padding: 12px 14px;
  border: 1px solid var(--line);
  border-radius: 4px;
  background: var(--paper);
}

.lesson-classic-head {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 4px 10px;
  margin-bottom: 8px;
}

.lesson-classic-tag {
  flex: none;
  padding: 1px 6px;
  border: 1px solid var(--v-partial);
  border-radius: 2px;
  font-size: 11px;
  color: var(--v-partial);
}

.lesson-classic-head h3 {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
  color: var(--ink);
}

.lesson-classic-head cite {
  font-style: normal;
  font-size: 11.5px;
  color: var(--mute-text);
}

.lesson-classic-line {
  margin: 0 0 8px;
  font-size: 13.5px;
  line-height: 1.85;
  color: var(--ink);
}

.lesson-classic-takeaway {
  margin: 8px 0 0;
  padding-top: 8px;
  border-top: 1px dashed var(--line);
  font-size: 13px;
  line-height: 1.75;
  color: var(--ink-2);
}

.lesson-classic-takeaway b {
  display: inline-block;
  margin-right: 8px;
  font-weight: 600;
  color: var(--v-partial);
}
</style>
