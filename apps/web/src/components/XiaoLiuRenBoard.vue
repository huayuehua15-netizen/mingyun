<script setup lang="ts">
import { computed } from 'vue'
import type { XiaoLiuRenPayload } from '../types'

const props = defineProps<{ payload: XiaoLiuRenPayload }>()

const stages = computed(() => [
  { label: '月 · 背景', palace: props.payload.month_palace },
  { label: '日 · 事体', palace: props.payload.day_palace },
  { label: '时 · 动向', palace: props.payload.final_palace }
])

function isFinal(index: number): boolean {
  return index === props.payload.final_palace.index
}

function isStage(index: number): boolean {
  return (
    index === props.payload.month_palace.index ||
    index === props.payload.day_palace.index ||
    index === props.payload.final_palace.index
  )
}
</script>

<template>
  <div class="xlr-board">
    <div class="xlr-path">
      <template v-for="(stage, i) in stages" :key="stage.label">
        <article class="xlr-stage" :class="{ 'is-final': i === 2 }" :style="{ '--i': i }">
          <span>{{ stage.label }}</span>
          <b>{{ stage.palace.name }}</b>
          <em>{{ stage.palace.element }} · {{ stage.palace.deity }} · {{ stage.palace.direction }}</em>
        </article>
        <div v-if="i < stages.length - 1" class="xlr-arrow" aria-hidden="true">→</div>
      </template>
    </div>

    <div class="xlr-grid">
      <article
        v-for="(palace, i) in payload.six_palaces"
        :key="palace.index"
        class="xlr-cell"
        :class="{ 'is-final': isFinal(palace.index), 'is-stage': isStage(palace.index) }"
        :style="{ '--i': i }"
      >
        <span class="xlr-index">0{{ palace.index + 1 }}</span>
        <b>{{ palace.name }}</b>
        <em>{{ palace.element }} · {{ palace.deity }} · {{ palace.direction }}</em>
        <small>{{ palace.meaning }}</small>
        <i class="xlr-luck" :class="palace.luck === '吉' ? 'is-good' : 'is-bad'">{{ palace.luck }}</i>
      </article>
    </div>

    <footer class="xlr-foot">
      <span>落宫 <b>{{ payload.final_palace.name }}</b></span>
      <span>月{{ payload.month_palace.name }} · 日{{ payload.day_palace.name }} · 时{{ payload.final_palace.name }}</span>
      <span>近事窗口 1—15 日</span>
    </footer>
  </div>
</template>

<style scoped>
.xlr-board {
  width: 100%;
  min-width: 520px;
  color: var(--b-ink);
}

.xlr-path {
  display: flex;
  align-items: stretch;
  gap: 8px;
  margin-bottom: 14px;
}

.xlr-stage {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 3px;
  padding: 10px 8px;
  border: 1px solid var(--b-line);
  background: var(--b-paper);
}

.xlr-stage.is-final {
  border-color: var(--cinnabar);
  background: var(--b-paper-hi);
}

.xlr-stage span {
  color: var(--b-mute);
  font-size: 11px;
  letter-spacing: 0.08em;
}

.xlr-stage b {
  font-family: 'Songti SC', 'STSong', 'SimSun', serif;
  font-size: 30px;
  font-weight: 500;
  color: var(--cinnabar);
  line-height: 1.05;
}

.xlr-stage em {
  color: var(--b-quiet);
  font-size: 10px;
  font-style: normal;
}

.xlr-arrow {
  align-self: center;
  color: var(--cinnabar);
  font-size: 16px;
  font-family: 'Songti SC', 'STSong', 'SimSun', serif;
}

.xlr-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  border: 1px solid var(--b-ink);
  background: var(--b-paper);
}

.xlr-cell {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 3px;
  min-height: 112px;
  padding: 12px 8px 10px;
  border-right: 1px solid var(--b-line);
  border-bottom: 1px solid var(--b-line);
  text-align: center;
  background: var(--b-paper);
}

.xlr-cell:nth-child(3n) {
  border-right: 0;
}

.xlr-cell:nth-child(n + 4) {
  border-bottom: 0;
}

.xlr-cell.is-stage {
  background: var(--b-paper-alt);
}

.xlr-cell.is-final {
  outline: 1px solid var(--cinnabar);
  outline-offset: -3px;
  background: var(--b-paper-hi);
}

.xlr-index {
  position: absolute;
  top: 5px;
  left: 7px;
  color: var(--b-mute);
  font-size: 10px;
  letter-spacing: 0.12em;
}

.xlr-cell b {
  font-family: 'Songti SC', 'STSong', 'SimSun', serif;
  font-size: 25px;
  font-weight: 500;
  color: var(--b-ink);
  line-height: 1.1;
}

.xlr-cell.is-final b {
  color: var(--cinnabar);
}

.xlr-cell em {
  color: var(--b-quiet);
  font-size: 10px;
  font-style: normal;
}

.xlr-cell small {
  color: var(--b-mute);
  font-size: 10px;
  line-height: 1.45;
}

.xlr-luck {
  position: absolute;
  top: 6px;
  right: 7px;
  padding: 1px 4px;
  border: 1px solid var(--b-line);
  color: var(--b-quiet);
  font-size: 9px;
  font-style: normal;
}

.xlr-luck.is-good {
  border-color: var(--cinnabar);
  color: var(--cinnabar);
}

.xlr-luck.is-bad {
  border-color: var(--b-mute);
  color: var(--b-ink-2);
}

.xlr-foot {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 16px;
  margin-top: 12px;
  color: var(--b-quiet);
  font-size: 11px;
}

.xlr-foot b {
  color: var(--cinnabar);
  font-weight: 500;
}

@media (max-width: 640px) {
  .xlr-board {
    min-width: 460px;
  }

  .xlr-stage b {
    font-size: 24px;
  }

  .xlr-cell b {
    font-size: 21px;
  }
}
/* 盘面内阿拉伯数字（宫序、大限岁数、日数、成数）统一等宽，避免列列错位 */
.xlr-board {
  font-variant-numeric: tabular-nums;
}
</style>
