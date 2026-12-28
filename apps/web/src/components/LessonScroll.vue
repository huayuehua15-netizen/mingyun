<script setup lang="ts">
/**
 * 教学卷首水墨：远山、云纹、淡墨大字与朱砂角章。
 * 传入 art 时使用生成的实景水墨图（SVG 退场），否则保留手绘 SVG 版本。
 * 无渐变、无发光、无 3D，遵守纸墨约束。
 */
const props = defineProps<{
  glyph: string
  name: string
  art?: string
}>()

const ridges = [
  'M0,96 C60,78 120,88 190,72 C250,60 300,74 360,64 C430,52 500,68 560,60 C620,52 680,66 760,58 C820,52 900,64 960,58 L960,120 L0,120 Z',
  'M0,108 C80,94 150,104 230,92 C320,80 380,96 470,88 C560,80 640,94 730,86 C820,78 880,92 960,84 L960,130 L0,130 Z',
  'M0,122 C90,112 170,118 260,108 C350,98 440,110 530,102 C620,94 700,106 790,100 C860,96 920,102 960,98 L960,140 L0,140 Z'
]

const clouds = [
  'M40,42 q18,-12 36,0 q18,12 36,0',
  'M700,50 q16,-10 32,0 q16,10 32,0',
  'M380,26 q14,-9 28,0 q14,9 28,0'
]

const birds = [
  'M520,36 q8,-6 16,0 q8,-6 16,0',
  'M566,28 q7,-5 14,0 q7,-5 14,0'
]
</script>

<template>
  <div class="lesson-scroll" aria-hidden="true">
    <img v-if="props.art" :src="props.art" alt="" class="lesson-scroll-art" draggable="false" loading="lazy" />
    <svg v-else viewBox="0 0 960 140" preserveAspectRatio="xMidYMax slice" class="lesson-scroll-svg">
      <g class="lesson-scroll-ink">
        <path v-for="(d, i) in ridges" :key="i" :d="d" :class="`is-ridge-${i + 1}`" />
      </g>
      <circle cx="836" cy="34" r="20" class="lesson-scroll-sun" />
      <path v-for="(d, i) in clouds" :key="`c${i}`" :d="d" class="lesson-scroll-cloud" fill="none" />
      <path v-for="(d, i) in birds" :key="`b${i}`" :d="d" class="lesson-scroll-bird" fill="none" />
    </svg>
    <span v-if="!props.art" class="lesson-scroll-glyph">{{ glyph }}</span>
    <span class="lesson-scroll-seal">{{ name }}</span>
  </div>
</template>
