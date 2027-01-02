<script setup lang="ts">
import type { AcademyMethodId } from '../data/academy'

const emit = defineEmits<{
  (e: 'cast', method: 'liuyao' | 'daliuren' | 'ziwei' | 'xiaoliuren' | 'meihua' | 'qimen' | 'bazi'): void
  (e: 'learn', method?: AcademyMethodId): void
  (e: 'home'): void
}>()

const volumes = [
  {
    name: '六爻',
    tag: '问事',
    method: 'liuyao',
    desc: '以三枚铜钱起卦，装纳甲、六亲、六神与世应。盘面由 Go 引擎复算，AI 只负责把事实讲成人话。',
    facts: ['起卦 · 铜钱六摇 / 手动录入', '断卦 · 用神、旺衰、动变、应期', '输出 · 四段式解读，可离线兜底'],
  },
  {
    name: '大六壬',
    tag: '起课',
    method: 'daliuren',
    desc: '以时课起传，重四课三传与十二天将。它不靠铜钱，靠的是起课那一刻的时间与月将。',
    facts: ['起课 · 时间、月将、天地盘', '断课 · 三传、四课、天将', '输出 · 四段式解读，可同盘追问'],
  },
  {
    name: '紫微斗数',
    tag: '看命',
    method: 'ziwei',
    desc: '以出生时刻安十二宫，排星曜与四化。它更像一张命盘，而不是一次问答。',
    facts: ['起盘 · 生辰、性别、十二宫', '读盘 · 星曜、四化、大限', '输出 · 四段式解读，可同盘追问'],
  },
  {
    name: '小六壬',
    tag: '近事',
    method: 'xiaoliuren',
    desc: '以农历月、日、时落大安、留连、速喜、赤口、小吉、空亡六宫。最适合近期一件可验证的事。',
    facts: ['起课 · 月日时、三宫落点', '断课 · 六宫属性、近期走向', '输出 · 四段式解读，可离线兜底'],
  },
  {
    name: '梅花易数',
    tag: '断势',
    method: 'meihua',
    desc: '时间起卦或报数起卦，看本卦、互卦、变卦与体用生克。盘面轻，适合快速判断一件事的走势。',
    facts: ['起卦 · 时间 / 报数、动爻', '断卦 · 本互变、体用生克', '输出 · 四段式解读，可离线兜底'],
  },
  {
    name: '奇门遁甲',
    tag: '起局',
    method: 'qimen',
    desc: '时家转盘奇门，按节气与符头定局，布九宫三奇六仪、值符值使、九星八门八神。当前只做基础盘，不含格局。',
    facts: ['起局 · 节气、三元、九宫', '断局 · 值符值使、用神宫、空亡马星', '输出 · 四段式解读，可同盘追问'],
  },
  {
    name: '八字',
    tag: '子平',
    method: 'bazi',
    desc: '以立春换年、节令换月排四柱，配十神藏干、纳音与十二长生。旺衰、格局与用神取通行子平口径，大运顺逆按性别与年干阴阳起排。',
    facts: ['起盘 · 生辰、性别、真太阳时', '读盘 · 四柱十神、旺衰格局用神', '输出 · 大运流年，可同盘追问'],
  },
] as const
</script>

<template>
  <section class="tk-page codex-page">
    <header class="tk-head">
      <button class="tk-back" type="button" @click="emit('home')">← 案头</button>
      <div class="tk-head-main">
        <h1>七术</h1>
        <p class="tk-sub">
          七种排盘方法各有自己的盘与断法：六爻问事，大六壬起课，紫微斗数与八字看命；小六壬、梅花、奇门专门看近期一件具体事。
        </p>
      </div>
      <button class="tk-btn" type="button" @click="emit('learn')">研习与教学 →</button>
    </header>

    <div class="codex-table">
      <div class="codex-th" aria-hidden="true">
        <span>#</span>
        <span>术数</span>
        <span>要点</span>
        <span>操作</span>
      </div>
      <article v-for="(volume, index) in volumes" :key="volume.method" class="codex-item">
        <span class="codex-idx">{{ String(index + 1).padStart(2, '0') }}</span>
        <div class="codex-body">
          <div class="codex-title">
            <h2>{{ volume.name }}</h2>
            <em>{{ volume.tag }}</em>
          </div>
          <p>{{ volume.desc }}</p>
        </div>
        <ul class="codex-facts">
          <li v-for="fact in volume.facts" :key="fact">{{ fact }}</li>
        </ul>
        <div class="codex-actions">
          <button class="tk-btn tk-btn--ghost" type="button" @click="emit('learn', volume.method)">教学</button>
          <button
            class="tk-btn tk-btn--primary"
            type="button"
            :aria-label="`用${volume.name}起盘`"
            @click="emit('cast', volume.method)"
          >
            起盘 →
          </button>
        </div>
      </article>
    </div>

    <p class="codex-version">
      当前版本：七术链路已打通——确定性排盘、盘面 facts、AI SSE 解读、离线摘要、同盘追问与卦历留档。小六壬只做月日时起课；梅花只做时间与两组报数；奇门只做拆补法基础转盘，不含超神接气、十干克应与格局；八字取扶抑格局与调候参考口径，从格只标注不裁决。未达专业金标准的部分已在文档标出。
    </p>
  </section>
</template>

<style scoped>
.tk-page {
  max-width: 1120px;
  margin: 0 auto;
  padding: 8px 0 48px;
}

.tk-head {
  display: flex;
  align-items: flex-start;
  gap: 16px;
  padding: 8px 0 16px;
  border-bottom: 1px solid var(--line);
}

.tk-back {
  flex: none;
  border: 0;
  background: none;
  padding: 3px 0 0;
  font: inherit;
  font-size: 13px;
  color: var(--ink-2);
  cursor: pointer;
  white-space: nowrap;
}

.tk-back:hover {
  color: var(--azure);
}

.tk-head-main {
  flex: 1;
  min-width: 0;
}

.tk-head h1 {
  margin: 0;
  font-family: inherit;
  font-size: 20px;
  font-weight: 600;
  letter-spacing: 0;
  line-height: 1.3;
}

.tk-sub {
  margin: 4px 0 0;
  font-size: 13px;
  line-height: 1.7;
  color: var(--ink-2);
  max-width: 720px;
}

.tk-btn {
  flex: none;
  border: 1px solid var(--line);
  border-radius: 3px;
  background: var(--paper-2);
  padding: 6px 12px;
  font: inherit;
  font-size: 13px;
  color: var(--ink);
  cursor: pointer;
  white-space: nowrap;
}

.tk-btn:hover {
  border-color: var(--ink-2);
}

.tk-btn--ghost {
  background: transparent;
  color: var(--ink-2);
}

.tk-btn--primary {
  border-color: var(--ink);
  background: var(--fill-solid);
  color: var(--paper-2);
  font-weight: 600;
}

.tk-btn--primary:hover {
  background: #33332e;
  border-color: #33332e;
}

.codex-table {
  margin-top: 4px;
}

.codex-th,
.codex-item {
  display: grid;
  grid-template-columns: 34px minmax(0, 1.25fr) minmax(0, 1fr) 156px;
  gap: 18px;
  align-items: start;
}

.codex-th {
  padding: 10px 0 8px;
  border-bottom: 1px solid var(--line);
  font-size: 11px;
  color: var(--mute-text);
}

.codex-item {
  padding: 16px 0;
  border-bottom: 1px solid var(--line-2);
}

.codex-idx {
  padding-top: 2px;
  font-size: 12px;
  color: var(--mute-text);
  font-variant-numeric: tabular-nums;
}

.codex-title {
  display: flex;
  align-items: baseline;
  gap: 8px;
}

.codex-title h2 {
  margin: 0;
  font-family: inherit;
  font-size: 16px;
  font-weight: 600;
  letter-spacing: 0;
  color: var(--ink);
}

.codex-title em {
  font-style: normal;
  font-size: 11px;
  color: var(--mute-text);
  border: 1px solid var(--line);
  border-radius: 2px;
  padding: 0 5px;
  line-height: 1.6;
}

.codex-body p {
  margin: 5px 0 0;
  font-size: 13px;
  line-height: 1.7;
  color: var(--ink-2);
}

.codex-facts {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  gap: 4px;
}

.codex-facts li {
  position: relative;
  padding-left: 12px;
  font-size: 12.5px;
  line-height: 1.65;
  color: var(--ink-2);
}

.codex-facts li::before {
  content: "";
  position: absolute;
  left: 0;
  top: 0.72em;
  width: 4px;
  height: 4px;
  background: var(--line);
}

.codex-actions {
  display: flex;
  justify-content: flex-end;
  gap: 6px;
}

.codex-version {
  margin: 18px 0 0;
  font-size: 12px;
  line-height: 1.75;
  color: var(--mute-text);
}

@media (max-width: 900px) {
  .codex-th {
    display: none;
  }

  .codex-item {
    grid-template-columns: 28px minmax(0, 1fr);
    gap: 10px 12px;
  }

  .codex-facts,
  .codex-actions {
    grid-column: 2;
  }

  .codex-actions {
    justify-content: flex-start;
  }
}
</style>
