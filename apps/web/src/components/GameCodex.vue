<script setup lang="ts">
import type { AcademyMethodId } from '../data/academy'

const emit = defineEmits<{
  (e: 'cast', method: 'liuyao' | 'daliuren' | 'ziwei' | 'xiaoliuren' | 'meihua' | 'qimen' | 'bazi'): void
  (e: 'learn', method?: AcademyMethodId): void
  (e: 'home'): void
}>()

const volumes = [
  {
    no: '壹',
    label: '卷一',
    name: '六爻',
    glyph: '六',
    tag: '问事之卷',
    method: 'liuyao',
    desc: '以三枚铜钱起卦，装纳甲、六亲、六神与世应。盘面由 Go 引擎复算，AI 只负责把事实讲成人话。',
    facts: ['起卦 · 铜钱六摇 / 手动录入', '断卦 · 用神、旺衰、动变、应期', '输出 · 四段式解读，可离线兜底'],
  },
  {
    no: '贰',
    label: '卷二',
    name: '大六壬',
    glyph: '壬',
    tag: '起课之卷',
    method: 'daliuren',
    desc: '以时课起传，重四课三传与十二天将。它不靠铜钱，靠的是起课那一刻的时间与月将。',
    facts: ['起课 · 时间、月将、天地盘', '断课 · 三传、四课、天将', '输出 · 四段式解读，可同盘追问'],
  },
  {
    no: '叁',
    label: '卷三',
    name: '紫微斗数',
    glyph: '紫',
    tag: '看命之卷',
    method: 'ziwei',
    desc: '以出生时刻安十二宫，排星曜与四化。它更像一张命盘，而不是一次问答。',
    facts: ['起盘 · 生辰、性别、十二宫', '读盘 · 星曜、四化、大限', '输出 · 四段式解读，可同盘追问'],
  },
  {
    no: '肆',
    label: '卷四',
    name: '小六壬',
    glyph: '小',
    tag: '近事之卷',
    method: 'xiaoliuren',
    desc: '以农历月、日、时落大安、留连、速喜、赤口、小吉、空亡六宫。最适合近期一件可验证的事。',
    facts: ['起课 · 月日时、三宫落点', '断课 · 六宫属性、近期走向', '输出 · 四段式解读，可离线兜底'],
  },
  {
    no: '伍',
    label: '卷五',
    name: '梅花易数',
    glyph: '梅',
    tag: '断势之卷',
    method: 'meihua',
    desc: '时间起卦或报数起卦，看本卦、互卦、变卦与体用生克。盘面轻，适合快速判断一件事的走势。',
    facts: ['起卦 · 时间 / 报数、动爻', '断卦 · 本互变、体用生克', '输出 · 四段式解读，可离线兜底'],
  },
  {
    no: '陆',
    label: '卷六',
    name: '奇门遁甲',
    glyph: '奇',
    tag: '起局之卷',
    method: 'qimen',
    desc: '时家转盘奇门，按节气与符头定局，布九宫三奇六仪、值符值使、九星八门八神。当前只做基础盘，不含格局。',
    facts: ['起局 · 节气、三元、九宫', '断局 · 值符值使、用神宫、空亡马星', '输出 · 四段式解读，可同盘追问'],
  },
  {
    no: '柒',
    label: '卷七',
    name: '八字',
    glyph: '八',
    tag: '子平之卷',
    method: 'bazi',
    desc: '以立春换年、节令换月排四柱，配十神藏干、纳音与十二长生。旺衰、格局与用神取通行子平口径，大运顺逆按 gender 与年干阴阳起排。',
    facts: ['起盘 · 生辰、性别、真太阳时', '读盘 · 四柱十神、旺衰格局用神', '输出 · 大运流年，可同盘追问'],
  },
] as const
</script>

<template>
  <section class="codex-view">
    <span class="view-watermark" aria-hidden="true">典</span>
    <header class="scene-bar scene-bar--page">
      <button class="scene-back" @click="emit('home')">← 山门</button>
      <div class="scene-heading">
        <span>总卷</span>
        <h1>七术</h1>
      </div>
      <div class="codex-mark">典</div>
    </header>

    <div class="codex-intro-row">
      <p class="codex-intro">
        命云是一间可以走进去的术数书房。七术各有自己的盘与断法：六爻问事，大六壬起课，紫微斗数与八字看命；小六壬、梅花、奇门专门看近期一件具体事。
      </p>
      <button class="codex-learn" type="button" @click="emit('learn')">
        <span>研习卷</span>
        先读源流与六十四卦释义
        <i aria-hidden="true">→</i>
      </button>
    </div>

    <div class="codex-list">
      <div class="codex-head" aria-hidden="true">
        <span>卷次</span>
        <span>术数 · 提要</span>
        <span>起例</span>
        <span>入卷</span>
      </div>
      <article
        v-for="(volume, index) in volumes"
        :key="volume.method"
        class="codex-row"
        :style="{ '--i': index }"
      >
        <div class="codex-row-index">
          <span class="codex-row-no">{{ volume.no }}</span>
          <span class="codex-row-label">{{ volume.label }}</span>
        </div>
        <span class="codex-row-glyph" aria-hidden="true">{{ volume.glyph }}</span>
        <div class="codex-row-body">
          <div class="codex-row-title">
            <h2>{{ volume.name }}</h2>
            <em class="codex-row-tag">{{ volume.tag }}</em>
          </div>
          <p>{{ volume.desc }}</p>
        </div>
        <div class="codex-row-facts">
          <span v-for="fact in volume.facts" :key="fact">{{ fact }}</span>
        </div>
        <div class="codex-row-actions">
          <button
            class="codex-row-learn"
            type="button"
            :aria-label="`${volume.name} 新手教学`"
            @click="emit('learn', volume.method)"
          >
            <span>教学</span>
          </button>
          <button
            class="codex-row-enter"
            type="button"
            :aria-label="`进入${volume.label}${volume.name}`"
            @click="emit('cast', volume.method)"
          >
            <span>入卷</span>
            <i aria-hidden="true">→</i>
          </button>
        </div>
      </article>
    </div>

    <div class="codex-note">
      <span>当前版本</span>
      <p>七术链路已打通：确定性排盘、盘面 facts、AI SSE 解读、离线摘要、同盘追问与本机留档。小六壬只做月日时起课；梅花只做时间与两组报数；奇门只做拆补法基础转盘，不含超神接气、十干克应与格局；八字取扶抑格局与调候参考口径，从格只标注不裁决。未达专业金标准的部分已在文档标出。</p>
    </div>
  </section>
</template>