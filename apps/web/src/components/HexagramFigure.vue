<script setup lang="ts">
import type { HexagramEntry } from '../data/hexagrams'

withDefaults(
  defineProps<{
    hex: HexagramEntry
    large?: boolean
  }>(),
  { large: false }
)
</script>

<template>
  <div
    class="hex-figure"
    :class="{ 'is-large': large }"
    role="img"
    :aria-label="`${hex.name}卦象：上${hex.upperTrigram.name}下${hex.lowerTrigram.name}`"
  >
    <span
      v-for="(yang, index) in [...hex.lines].reverse()"
      :key="index"
      class="hex-line"
      :class="yang ? 'is-yang' : 'is-yin'"
    >
      <i></i>
      <i v-if="!yang"></i>
    </span>
  </div>
</template>