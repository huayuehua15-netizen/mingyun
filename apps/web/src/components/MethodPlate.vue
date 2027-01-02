<script setup lang="ts" generic="T extends string">
/**
 * MethodPlate —— 「式盘」选术器。
 *
 * 形制取自六壬式盘与罗盘：外盘双环 + 十二地支刻 + 八卦文，七术按方位环布在盘面上，
 * 中宫显示当前所选与用途。交互仍是普通的 radio 按钮（绝对定位到盘上），
 * 键盘可达、可读屏，不靠 SVG 热区。
 */
import { computed } from 'vue'

const props = defineProps<{
  options: { key: T; name: string; note: string }[]
  model: T
  /** 紧凑档：起盘案上用它择术，盘面收小、字号减半 */
  compact?: boolean
}>()

const emit = defineEmits<{ (e: 'update:model', value: T): void }>()

const EARTHLY = ['子', '丑', '寅', '卯', '辰', '巳', '午', '未', '申', '酉', '戌', '亥']
const TRIGRAMS = ['坎', '艮', '震', '巽', '离', '坤', '兑', '乾']

/** 盘上极坐标：0° 在正上方，顺时针。半径按百分比，中心 50%。 */
function polar(angleDeg: number, radiusPct: number) {
  const rad = ((angleDeg - 90) * Math.PI) / 180
  return { x: 50 + radiusPct * Math.cos(rad), y: 50 + radiusPct * Math.sin(rad) }
}

const ticks = computed(() =>
  EARTHLY.map((zhi, i) => {
    const a = (i * 360) / 12
    const outer = polar(a, 47.5)
    const inner = polar(a, 43)
    const label = polar(a, 40)
    return { zhi, a, outer, inner, label }
  })
)

const trigrams = computed(() =>
  TRIGRAMS.map((gua, i) => {
    const a = (i * 360) / 8 + 22.5
    return { gua, ...polar(a, 33.5) }
  })
)

const seats = computed(() =>
  props.options.map((m, i) => {
    const a = (i * 360) / props.options.length
    return { ...m, ...polar(a, 27.5), a }
  })
)

const active = computed(() => props.options.find((m) => m.key === props.model) ?? props.options[0])
</script>

<template>
  <div class="mp" :class="{ 'mp--compact': compact }">
    <svg class="mp-plate" viewBox="0 0 100 100" aria-hidden="true">
      <circle cx="50" cy="50" r="48.5" class="mp-rim" />
      <circle cx="50" cy="50" r="44.5" class="mp-rim mp-rim--thin" />
      <circle cx="50" cy="50" r="36" class="mp-ring" />
      <circle cx="50" cy="50" r="17.5" class="mp-ring mp-ring--core" />
      <g class="mp-ticks">
        <line v-for="t in ticks" :key="'t' + t.zhi" :x1="t.inner.x" :y1="t.inner.y" :x2="t.outer.x" :y2="t.outer.y" />
      </g>
      <g class="mp-zhi">
        <text v-for="t in ticks" :key="'z' + t.zhi" :x="t.label.x" :y="t.label.y + 1.2">{{ t.zhi }}</text>
      </g>
      <g class="mp-gua">
        <text v-for="g in trigrams" :key="g.gua" :x="g.x" :y="g.y + 1.4">{{ g.gua }}</text>
      </g>
      <g class="mp-spokes">
        <line
          v-for="s in seats"
          :key="'s' + s.key"
          x1="50"
          y1="50"
          :x2="polar(s.a, 33).x"
          :y2="polar(s.a, 33).y"
          :class="{ 'is-on': s.key === model }"
        />
      </g>
    </svg>

    <div class="mp-core">
      <b>{{ active.name }}</b>
      <span>{{ active.note }}</span>
    </div>

    <div class="mp-seats" role="radiogroup" aria-label="术数方法">
      <button
        v-for="s in seats"
        :key="s.key"
        type="button"
        class="mp-seat"
        :class="{ 'is-on': s.key === model }"
        role="radio"
        :aria-checked="s.key === model"
        :title="s.note"
        :style="{ left: s.x + '%', top: s.y + '%' }"
        @click="emit('update:model', s.key)"
      >
        {{ s.name }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.mp {
  position: relative;
  width: min(100%, 344px);
  aspect-ratio: 1;
  margin: 0 auto;
}

.mp--compact {
  width: min(100%, 268px);
}

.mp-plate {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  overflow: visible;
}

.mp-rim {
  fill: var(--mp-face);
  stroke: var(--mp-rim);
  stroke-width: 0.5;
}

.mp-rim--thin {
  fill: none;
  stroke: var(--mp-ring);
  stroke-width: 0.3;
}

.mp-ring {
  fill: none;
  stroke: var(--mp-ring);
  stroke-width: 0.3;
}

.mp-ring--core {
  fill: var(--mp-core-face);
  stroke: var(--mp-gold);
}

.mp-ticks line {
  stroke: var(--mp-rim);
  stroke-width: 0.35;
}

.mp-zhi text {
  fill: var(--mp-zhi);
  font-family: 'Songti SC', 'STSong', 'Noto Serif SC', serif;
  font-size: 3.1px;
  text-anchor: middle;
}

.mp-gua text {
  fill: var(--mp-gua);
  font-family: 'Songti SC', 'STSong', 'Noto Serif SC', serif;
  font-size: 3.4px;
  text-anchor: middle;
  letter-spacing: 0.1em;
}

.mp-spokes line {
  stroke: var(--mp-spoke);
  stroke-width: 0.3;
}

.mp-spokes line.is-on {
  stroke: var(--mp-gold-strong);
  stroke-width: 0.5;
}

.mp-core {
  position: absolute;
  left: 50%;
  top: 50%;
  transform: translate(-50%, -50%);
  width: 30%;
  text-align: center;
  pointer-events: none;
}

.mp-core b {
  display: block;
  font-family: 'Songti SC', 'STSong', 'Noto Serif SC', serif;
  font-size: 17px;
  font-weight: 400;
  letter-spacing: 0.12em;
  color: var(--ink);
}

.mp-core span {
  display: block;
  margin-top: 4px;
  font-size: 10.5px;
  line-height: 1.55;
  color: var(--mute-text);
}

.mp-seats {
  position: absolute;
  inset: 0;
}

.mp-seat {
  position: absolute;
  transform: translate(-50%, -50%);
  min-width: 54px;
  padding: 4px 8px;
  border: 1px solid var(--mp-seat-edge);
  border-radius: 2px;
  background: var(--mp-seat-face);
  font-family: 'Songti SC', 'STSong', 'Noto Serif SC', serif;
  font-size: 13px;
  letter-spacing: 0.08em;
  color: var(--mp-seat-ink);
  cursor: pointer;
  transition:
    color 0.16s ease,
    border-color 0.16s ease,
    background 0.16s ease;
}

.mp-seat:hover {
  color: var(--ink);
  border-color: var(--mp-hi);
}

.mp-seat.is-on {
  color: var(--fill-solid-ink);
  background: linear-gradient(180deg, var(--mp-hi) 0%, var(--fill-solid) 100%);
  border-color: var(--mp-hi);
  font-weight: 600;
}

.mp-seat:focus-visible {
  outline: 2px solid var(--azure);
  outline-offset: 2px;
}

/* 紧凑档：盘面缩小后同步收字号，避免钮与刻文互相压字 */
.mp--compact .mp-seat {
  min-width: 44px;
  padding: 3px 6px;
  font-size: 11.5px;
}

.mp--compact .mp-core b {
  font-size: 14px;
}

.mp--compact .mp-core span {
  display: none;
}

.mp--compact .mp-gua {
  display: none;
}

@media (max-width: 420px) {
  .mp-seat {
    min-width: 46px;
    padding: 3px 6px;
    font-size: 12px;
  }

  .mp-core b {
    font-size: 15px;
  }
}
</style>
