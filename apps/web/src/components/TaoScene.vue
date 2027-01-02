<script setup lang="ts">
/**
 * TaoScene —— 「夜观星象」的场景层，铺在整站内容之下（fixed，pointer-events none）。
 *
 * 五层，从远到近：玄天底 → 河汉 → 星野（含北斗 / 织女 / 河鼓 / 心宿 四组星官，
 * 手工坐标 + 题注） → 云气（两条极慢漂移的宽带） → 海岳剪影 + 月（月相按农历日推）。
 * 只用 transform / opacity 做动画，prefers-reduced-motion 下全部静止；
 * 星点是确定性伪随机（固定种子），每次渲染位置一致，不会闪跳。
 */
import { computed } from 'vue'
import { moonDiscPath, moonPhase } from '../moon'

const props = defineProps<{ lunarDate?: string }>()

/** 确定性 PRNG：同一 seed 永远得到同一批星点。 */
function makeRng(seed: number) {
  let s = seed >>> 0
  return () => {
    s = (s * 1664525 + 1013904223) >>> 0
    return s / 4294967296
  }
}

const stars = (() => {
  const rng = makeRng(20270102)
  const list: { x: number; y: number; r: number; o: number; tw: number }[] = []
  for (let i = 0; i < 118; i++) {
    const x = rng() * 1000
    // 上密下疏，靠近海岳处让位给山形
    const y = Math.pow(rng(), 0.72) * 545
    const r = 0.45 + rng() * 1.25
    const o = 0.22 + rng() * 0.62
    list.push({ x: +x.toFixed(1), y: +y.toFixed(1), r: +r.toFixed(2), o: +o.toFixed(2), tw: +(2.4 + rng() * 5.6).toFixed(2) })
  }
  return list
})()

/** 四组星官：连线 +  tiny 题注，取自三垣二十八宿的常见形象记法。 */
const asterisms = [
  {
    name: '北斗',
    points: [
      [122, 96],
      [168, 82],
      [214, 88],
      [258, 104],
      [302, 128],
      [356, 140],
      [398, 116]
    ],
    // 魁（1-2-3-4-1）与柄（4-5-6-7）
    links: [
      [0, 1],
      [1, 2],
      [2, 3],
      [3, 0],
      [3, 4],
      [4, 5],
      [5, 6]
    ],
    label: [250, 66]
  },
  {
    name: '织女',
    points: [
      [712, 118],
      [742, 142],
      [770, 168]
    ],
    links: [
      [0, 1],
      [1, 2]
    ],
    label: [742, 96]
  },
  {
    name: '河鼓',
    points: [
      [606, 286],
      [640, 300],
      [674, 314]
    ],
    links: [
      [0, 1],
      [1, 2]
    ],
    label: [640, 266]
  },
  {
    name: '心宿',
    points: [
      [818, 372],
      [826, 404],
      [816, 436]
    ],
    links: [
      [0, 1],
      [1, 2]
    ],
    label: [852, 396]
  }
]

const bright = computed(() =>
  asterisms.flatMap((a) => a.points.map((p) => ({ x: p[0], y: p[1] })))
)

const moon = computed(() => {
  const phase = moonPhase(props.lunarDate)
  return {
    path: phase ? moonDiscPath(phase, 17) : `M0 -17 A 17 17 0 1 0 0 17 A 17 17 0 1 0 0 -17`,
    name: phase?.name ?? ''
  }
})
</script>

<template>
  <div class="tao-scene" aria-hidden="true">
    <!-- 河汉 -->
    <div class="ts-milkyway"></div>

    <svg class="ts-svg" viewBox="0 0 1000 620" preserveAspectRatio="xMidYMin slice">
      <defs>
        <radialGradient id="ts-halo" cx="50%" cy="50%" r="50%">
          <stop offset="0%" stop-color="rgba(226,244,246,0.34)" />
          <stop offset="62%" stop-color="rgba(226,244,246,0.05)" />
          <stop offset="100%" stop-color="rgba(226,244,246,0)" />
        </radialGradient>
        <linearGradient id="ts-hill-a" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="rgba(9,22,28,0.72)" />
          <stop offset="100%" stop-color="rgba(7,17,22,0.96)" />
        </linearGradient>
        <linearGradient id="ts-hill-b" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="rgba(13,32,40,0.5)" />
          <stop offset="100%" stop-color="rgba(9,24,30,0.78)" />
        </linearGradient>
      </defs>

      <!-- 星野 -->
      <g class="ts-stars">
        <circle
          v-for="(s, i) in stars"
          :key="i"
          :cx="s.x"
          :cy="s.y"
          :r="s.r"
          :opacity="s.o"
          :style="{ animationDuration: s.tw + 's', animationDelay: (i % 9) * 0.7 + 's' }"
        />
      </g>

      <!-- 星官连线与题注 -->
      <g class="ts-asterisms">
        <template v-for="a in asterisms" :key="a.name">
          <path
            v-for="(l, li) in a.links"
            :key="li"
            :d="`M${a.points[l[0]][0]} ${a.points[l[0]][1]} L${a.points[l[1]][0]} ${a.points[l[1]][1]}`"
          />
          <text :x="a.label[0]" :y="a.label[1]">{{ a.name }}</text>
        </template>
        <circle v-for="(p, pi) in bright" :key="'b' + pi" :cx="p.x" :cy="p.y" r="1.9" class="ts-bright" />
      </g>

      <!-- 云气 -->
      <g class="ts-cloud">
        <path d="M-40 250c120-46 226-30 336 6 104 34 214 44 330 12 96-27 190-40 314-18" />
        <path d="M-40 300c140-30 246-6 352 26 96 29 196 36 300 14 92-19 176-26 288-8" />
        <path d="M-40 178c98 30 176 26 258-4 86-32 172-38 268-12 92 25 184 30 306 6" />
      </g>

      <!-- 雾带：把星点遮住一半，飘渺靠遮挡而不是靠提亮 -->
      <g class="ts-mist">
        <ellipse cx="250" cy="205" rx="330" ry="52" />
        <ellipse cx="760" cy="330" rx="300" ry="44" />
        <ellipse cx="520" cy="470" rx="420" ry="58" />
      </g>

      <!-- 月 -->
      <g class="ts-moon" transform="translate(886 92)">
        <circle r="46" fill="url(#ts-halo)" />
        <circle r="17" class="ts-moon-ring" />
        <path :d="moon.path" class="ts-moon-disc" />
      </g>

      <!-- 海岳 -->
      <path
        class="ts-hill ts-hill--far"
        d="M0 620V520c58-14 96-42 148-40 46 2 74 30 118 32 52 2 86-34 140-40 52-6 86 26 132 30 56 4 92-32 152-34 58-2 96 30 150 34 44 3 76-16 110-26v144z"
      />
      <path
        class="ts-hill ts-hill--near"
        d="M0 620v-72c70 6 116-26 176-24 62 2 100 34 164 34 62 0 100-30 164-28 66 2 104 34 172 30 52-3 92-22 160-18v78z"
      />
    </svg>
  </div>
</template>

<style scoped>
.tao-scene {
  position: fixed;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  overflow: hidden;
}

.ts-svg {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
}

/* 河汉：一道斜向淡带 */
.ts-milkyway {
  position: absolute;
  left: -20%;
  top: -10%;
  width: 150%;
  height: 130%;
  background: linear-gradient(
    104deg,
    rgba(255, 255, 255, 0) 34%,
    rgba(198, 232, 240, 0.075) 44%,
    rgba(226, 214, 255, 0.06) 52%,
    rgba(255, 255, 255, 0) 64%
  );
  transform: rotate(-8deg);
}

.ts-stars circle {
  fill: #dff2f6;
  animation: ts-twinkle ease-in-out infinite alternate;
}

.ts-asterisms path {
  fill: none;
  stroke: rgba(186, 228, 238, 0.2);
  stroke-width: 0.7;
}

.ts-asterisms text {
  fill: rgba(186, 228, 238, 0.34);
  font-family: 'Songti SC', 'STSong', 'Noto Serif SC', serif;
  font-size: 9px;
  letter-spacing: 0.18em;
}

.ts-bright {
  fill: #eafaff;
}

.ts-cloud path {
  fill: none;
  stroke: rgba(206, 240, 246, 0.085);
  stroke-width: 1.1;
  stroke-linecap: round;
  animation: ts-drift 46s ease-in-out infinite alternate;
}

.ts-cloud path:nth-child(2) {
  stroke: rgba(206, 240, 246, 0.06);
  animation-duration: 64s;
}

.ts-cloud path:nth-child(3) {
  stroke: rgba(214, 224, 255, 0.05);
  animation-duration: 78s;
  animation-direction: alternate-reverse;
}

/* 雾带：整组模糊，边缘完全化开；比云线更实，用来遮星 */
.ts-mist {
  filter: blur(34px);
  opacity: 0.62;
}

.ts-mist ellipse {
  fill: rgba(11, 28, 36, 0.62);
  animation: ts-drift 92s ease-in-out infinite alternate;
}

.ts-mist ellipse:nth-child(2) {
  fill: rgba(15, 34, 44, 0.5);
  animation-duration: 118s;
  animation-direction: alternate-reverse;
}

.ts-mist ellipse:nth-child(3) {
  fill: rgba(9, 24, 31, 0.56);
  animation-duration: 140s;
}

.ts-moon-ring {
  fill: none;
  stroke: rgba(224, 187, 116, 0.34);
  stroke-width: 0.8;
}

.ts-moon-disc {
  fill: rgba(238, 226, 198, 0.92);
}

.ts-hill--far {
  fill: url(#ts-hill-b);
}

.ts-hill--near {
  fill: url(#ts-hill-a);
}

@keyframes ts-twinkle {
  from {
    opacity: 0.24;
  }
  to {
    opacity: 0.86;
  }
}

@keyframes ts-drift {
  from {
    transform: translate3d(-2.5%, 0, 0);
  }
  to {
    transform: translate3d(2.5%, -1%, 0);
  }
}

@media (prefers-reduced-motion: reduce) {
  .ts-stars circle,
  .ts-cloud path,
  .ts-mist ellipse {
    animation: none;
  }
}

@media (max-width: 760px) {
  /* 窄屏把星野整体上移，避免山形压住内容区 */
  .ts-svg {
    transform: translateY(-4%);
  }
}
</style>
