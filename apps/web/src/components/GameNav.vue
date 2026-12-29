<script setup lang="ts">
import type { ViewName } from '../types'

const items: { key: ViewName; glyph: string; label: string; hint: string }[] = [
  { key: 'home', glyph: '案', label: '案头', hint: '工作台：问事起盘与待办' },
  { key: 'cast', glyph: '盘', label: '起盘', hint: '七术起盘与解读' },
  { key: 'archive', glyph: '册', label: '卦历', hint: '起盘记录与验案' },
  { key: 'codex', glyph: '典', label: '图鉴', hint: '卦象与术数词条' },
  { key: 'academy', glyph: '学', label: '教学', hint: '七术课程与研习' },
  { key: 'settings', glyph: '机', label: '模型', hint: '模型接入与运行状态' },
]

withDefaults(
  defineProps<{ current: ViewName; archiveCount: number; variant?: 'top' | 'bottom' }>(),
  { variant: 'bottom' }
)
defineEmits<{ (e: 'navigate', view: ViewName): void }>()
</script>

<template>
  <nav class="game-nav" :class="`game-nav--${variant}`" aria-label="主导航">
    <button
      v-for="item in items"
      :key="item.key"
      class="game-nav-item"
      :class="{ 'is-active': current === item.key }"
      :aria-current="current === item.key ? 'page' : undefined"
      :title="item.hint"
      @click="$emit('navigate', item.key)"
    >
      <i>{{ item.glyph }}</i>
      <span>{{ item.label }}</span>
      <em v-if="item.key === 'archive' && archiveCount">{{ archiveCount }}</em>
    </button>
  </nav>
</template>
