<script setup lang="ts">
/**
 * 季节水墨题花：四时各一枝（春兰、夏荷、秋枫、冬梅）。
 * 纯 SVG 线条，作为页面角落的淡墨点缀；无渐变、无发光。
 */
import { computed } from 'vue'

const props = defineProps<{
  /** 公历月份 1—12 */
  month: number
}>()

const season = computed<'spring' | 'summer' | 'autumn' | 'winter'>(() => {
  const m = props.month
  if (m >= 2 && m <= 4) return 'spring'
  if (m >= 5 && m <= 7) return 'summer'
  if (m >= 8 && m <= 10) return 'autumn'
  return 'winter'
})

const label = computed(
  () =>
    ({
      spring: '春 · 兰',
      summer: '夏 · 荷',
      autumn: '秋 · 枫',
      winter: '冬 · 梅'
    })[season.value]
)
</script>

<template>
  <span class="seasonal-flower" :class="`is-${season}`" aria-hidden="true">
    <!-- 春兰：长叶三撇，一花两点 -->
    <svg v-if="season === 'spring'" viewBox="0 0 96 96">
      <path d="M46 88 C42 66 36 52 22 40" />
      <path d="M48 88 C48 62 50 46 44 26" />
      <path d="M50 88 C56 66 66 54 80 46" />
      <path d="M44 26 C38 20 30 18 24 20 C30 26 38 28 44 26 Z" />
      <path d="M44 26 C46 18 52 12 60 12 C56 20 50 26 44 26 Z" />
      <circle cx="44" cy="26" r="2.4" />
    </svg>
    <!-- 夏荷：半开一朵，茎上立叶 -->
    <svg v-else-if="season === 'summer'" viewBox="0 0 96 96">
      <path d="M48 90 C47 70 47 56 48 44" />
      <path d="M48 44 C40 40 34 30 36 20 C44 24 48 32 48 44 Z" />
      <path d="M48 44 C56 40 62 30 60 20 C52 24 48 32 48 44 Z" />
      <path d="M48 44 C48 34 48 26 48 18" />
      <path d="M66 66 C74 60 84 60 90 66 C82 72 72 72 66 66 Z" />
      <circle cx="48" cy="16" r="2.2" />
    </svg>
    <!-- 秋枫：一枝三叶，叶作掌形 -->
    <svg v-else-if="season === 'autumn'" viewBox="0 0 96 96">
      <path d="M20 88 C34 72 52 56 74 34" />
      <path d="M52 56 L44 44 M52 56 L58 42 M52 56 L64 52" />
      <path d="M44 44 l-6 -6 m6 6 l-8 0 m8 -6 l0 -8" />
      <path d="M74 34 L66 22 M74 34 L80 20 M74 34 L88 30" />
      <path d="M66 22 l-6 -6 m6 6 l-8 -1 m8 -5 l-1 -8" />
      <path d="M88 30 l4 -8 m-4 8 l8 1 m-8 -4 l2 -8" />
      <circle cx="40" cy="70" r="2" />
    </svg>
    <!-- 冬梅：横斜一枝，三点花 -->
    <svg v-else viewBox="0 0 96 96">
      <path d="M12 74 C34 66 58 54 86 30" />
      <path d="M44 60 C48 50 52 44 58 38" />
      <path d="M66 44 C72 42 78 38 82 32" />
      <circle cx="58" cy="38" r="3.2" />
      <circle cx="76" cy="34" r="2.6" />
      <circle cx="86" cy="28" r="2.2" />
    </svg>
    <em>{{ label }}</em>
  </span>
</template>
