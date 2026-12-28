<script setup lang="ts">
import { computed } from 'vue'
import type { BaZiPayload } from '../types'

const props = defineProps<{ payload: BaZiPayload }>()

const wuXingOrder = ['木', '火', '土', '金', '水']
const wuXingMax = computed(() =>
  Math.max(1, ...wuXingOrder.map((w) => props.payload.wu_xing_count?.[w] ?? 0))
)

const tierGood = computed(() => ['身强', '偏旺'].includes(props.payload.strength.tier))

const currentYear = new Date().getFullYear()
const currentDaYun = computed(() =>
  props.payload.da_yun.find((d) => currentYear >= d.start_year && currentYear <= d.end_year)
)

function tierAbbrev(tier: string): string {
  return tier.replace('气', '')
}
</script>

<template>
  <div class="bz-board">
    <div class="bz-head">
      <span class="bz-title">{{ payload.gender === 'male' ? '乾造' : '坤造' }}</span>
      <span class="bz-birth">公历 {{ payload.solar_date }}</span>
      <span class="bz-birth">农历 {{ payload.lunar_date }}</span>
      <em v-if="payload.true_solar_used" class="bz-solar-tag">真太阳时</em>
    </div>

    <div class="bz-pillars">
      <div class="bz-pl bz-pl--label" aria-hidden="true"></div>
      <div v-for="p in payload.pillars" :key="p.label" class="bz-pl bz-pl--head">
        <b>{{ p.label }}</b>
        <em>{{ p.nayin }}</em>
      </div>

      <div class="bz-pl bz-pl--label">干神</div>
      <div
        v-for="(p, i) in payload.pillars"
        :key="'g' + p.label"
        class="bz-pl bz-pl--small"
        :class="{ 'is-day': i === 2 }"
      >
        {{ i === 2 ? '日主' : p.gan_shi_shen }}
      </div>

      <div class="bz-pl bz-pl--label">天干</div>
      <div v-for="p in payload.pillars" :key="'t' + p.label" class="bz-pl bz-pl--gz">{{ p.gan }}</div>

      <div class="bz-pl bz-pl--label">地支</div>
      <div v-for="p in payload.pillars" :key="'d' + p.label" class="bz-pl bz-pl--gz">
        {{ p.zhi }}
        <small>{{ p.zhi_shi_shen }}</small>
      </div>

      <div class="bz-pl bz-pl--label">藏干</div>
      <div v-for="p in payload.pillars" :key="'c' + p.label" class="bz-pl bz-pl--canggan">
        <span v-for="cg in p.cang_gan" :key="cg.gan">
          {{ cg.gan }}{{ cg.shi_shen }}<i>{{ tierAbbrev(cg.tier) }}</i>
        </span>
      </div>

      <div class="bz-pl bz-pl--label">长生</div>
      <div v-for="p in payload.pillars" :key="'s' + p.label" class="bz-pl bz-pl--small">
        {{ p.di_shi }}
      </div>
    </div>

    <div class="bz-analysis">
      <div class="bz-cell">
        <span class="bz-cell-k">日主</span>
        <b class="bz-cell-v">{{ payload.day_master }}{{ payload.day_master_wu_xing }}</b>
        <em>四柱 {{ payload.pillars.map((p) => p.gan_zhi).join(' ') }}</em>
      </div>
      <div class="bz-cell">
        <span class="bz-cell-k">强弱</span>
        <b class="bz-cell-v" :class="{ 'is-strong': tierGood }">{{ payload.strength.tier }}</b>
        <em>
          得令{{ payload.strength.de_ling ? '✓' : '✗' }} · 通根{{ payload.strength.de_di }}处 ·
          干帮{{ payload.strength.de_shi }}处（{{ payload.strength.score >= 0 ? '+' : '' }}{{ payload.strength.score }}）
        </em>
      </div>
      <div class="bz-cell">
        <span class="bz-cell-k">格局</span>
        <b class="bz-cell-v">{{ payload.ge_ju.name }}</b>
        <em>{{ payload.ge_ju.basis }}</em>
      </div>
      <div class="bz-cell">
        <span class="bz-cell-k">用神</span>
        <b class="bz-cell-v">{{ payload.yong_shen.fuyi.join('、') }}</b>
        <em>{{ payload.yong_shen.tiaohou || '扶抑口径，调候未显' }}</em>
      </div>
    </div>

    <div class="bz-wuxing">
      <span class="bz-wuxing-k">五行</span>
      <span v-for="w in wuXingOrder" :key="w" class="bz-wuxing-item">
        <b>{{ w }}</b>
        <i class="bz-wuxing-bar"><u :style="{ width: ((payload.wu_xing_count?.[w] ?? 0) / wuXingMax) * 100 + '%' }"></u></i>
        <em>{{ payload.wu_xing_count?.[w] ?? 0 }}</em>
      </span>
    </div>

    <div class="bz-extra">
      <span><b>胎元</b>{{ payload.tai_yuan }}</span>
      <span><b>命宫</b>{{ payload.ming_gong }}</span>
      <span><b>身宫</b>{{ payload.shen_gong }}</span>
      <template v-if="payload.shen_sha?.length">
        <span
          v-for="s in payload.shen_sha"
          :key="s.name + s.zhi + s.pillar"
          class="bz-shensha"
          :class="s.kind === '吉' ? 'is-good' : s.kind === '凶' ? 'is-bad' : ''"
        >
          <b>{{ s.name }}</b>{{ s.zhi }}·{{ s.pillar }}
        </span>
      </template>
    </div>

    <div class="bz-dayun">
      <header>
        <span>大运</span>
        <em>
          {{ payload.qi_yun.forward ? '顺行' : '逆行' }} ·
          {{ payload.qi_yun.days || '起运口径见盘' }} ·
          虚岁 {{ payload.qi_yun.start_age }} 交运（约 {{ payload.qi_yun.start_year }} 年）
        </em>
      </header>
      <div class="bz-dayun-track">
        <span
          v-for="d in payload.da_yun"
          :key="d.index"
          :class="{ 'is-now': currentDaYun?.index === d.index }"
        >
          <b>{{ d.gan_zhi }}</b>
          <i>{{ d.gan_shi_shen }}{{ d.zhi_shi_shen }}</i>
          <em>{{ d.start_age }}—{{ d.start_age + 9 }}</em>
          <small>{{ d.start_year }}—{{ d.end_year }}</small>
        </span>
      </div>
    </div>

    <div v-if="payload.strength.basis?.length" class="bz-basis">
      <span class="bz-basis-k">强弱依据</span>
      <ul>
        <li v-for="line in payload.strength.basis" :key="line">{{ line }}</li>
      </ul>
    </div>

    <footer class="bz-foot">
      <span>{{ payload.school?.['年界'] || '立春换年' }} · {{ payload.school?.['月界'] || '节换月' }}</span>
      <span>十神藏干依《渊海子平》通行表</span>
      <span v-if="payload.school?.['身强弱']">身强弱为粗算参考口径</span>
      <span v-if="payload.school?.['用神']">用神取扶抑，从格候选只标注</span>
    </footer>
  </div>
</template>

<style scoped>
.bz-board {
  width: 100%;
  min-width: 560px;
  color: var(--b-ink);
  font-variant-numeric: tabular-nums;
}

.bz-head {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 6px 14px;
  padding: 0 2px 10px;
}

.bz-title {
  font-family: 'Songti SC', 'STSong', 'SimSun', serif;
  font-size: 20px;
  font-weight: 500;
  letter-spacing: 0.18em;
}

.bz-birth {
  color: var(--b-quiet);
  font-size: 11px;
}

.bz-solar-tag {
  padding: 1px 6px;
  border: 1px solid var(--cinnabar);
  color: var(--cinnabar);
  font-size: 10px;
  font-style: normal;
}

/* ---- 四柱表 ---- */
.bz-pillars {
  display: grid;
  grid-template-columns: 52px repeat(4, minmax(0, 1fr));
  border: 1px solid var(--b-ink);
  background: var(--b-paper);
}

.bz-pl {
  padding: 6px 8px;
  border-right: 1px solid var(--b-line-2);
  border-bottom: 1px solid var(--b-line);
  text-align: center;
}

.bz-pl:nth-child(5n + 5) {
  border-right: 0;
}

.bz-pl--label {
  color: var(--b-mute);
  font-size: 10px;
  letter-spacing: 0.08em;
  text-align: left;
  background: var(--b-paper-alt);
}

.bz-pl--head {
  display: flex;
  flex-direction: column;
  gap: 1px;
  border-bottom: 1px solid var(--b-ink);
}

.bz-pl--head b {
  font-family: 'Songti SC', 'STSong', 'SimSun', serif;
  font-weight: 500;
  font-size: 14px;
  letter-spacing: 0.14em;
}

.bz-pl--head em {
  color: var(--b-mute);
  font-size: 10px;
  font-style: normal;
}

.bz-pl--small {
  color: var(--b-quiet);
  font-size: 11px;
}

.bz-pl--small.is-day {
  color: var(--cinnabar);
}

.bz-pl--gz {
  font-family: 'Songti SC', 'STSong', 'SimSun', serif;
  font-size: 26px;
  line-height: 1.35;
}

.bz-pl--gz small {
  margin-left: 5px;
  color: var(--b-mute);
  font-family: system-ui, sans-serif;
  font-size: 10px;
}

.bz-pl--canggan {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: 10px;
  line-height: 1.5;
}

.bz-pl--canggan i {
  margin-left: 2px;
  color: var(--b-mute);
  font-style: normal;
}

/* ---- 分析带 ---- */
.bz-analysis {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  border: 1px solid var(--b-line);
  border-top: 0;
  background: var(--b-paper);
}

.bz-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 8px 10px;
  border-right: 1px solid var(--b-line-2);
}

.bz-cell:last-child {
  border-right: 0;
}

.bz-cell-k {
  color: var(--b-mute);
  font-size: 10px;
  letter-spacing: 0.12em;
}

.bz-cell-v {
  font-family: 'Songti SC', 'STSong', 'SimSun', serif;
  font-size: 17px;
  font-weight: 500;
}

.bz-cell-v.is-strong {
  color: var(--cinnabar);
}

.bz-cell em {
  color: var(--b-quiet);
  font-size: 10px;
  font-style: normal;
  line-height: 1.45;
}

/* ---- 五行分布 ---- */
.bz-wuxing {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 18px;
  margin-top: 12px;
  padding: 8px 10px;
  border: 1px solid var(--b-line);
  background: var(--b-paper);
}

.bz-wuxing-k {
  color: var(--b-mute);
  font-size: 10px;
  letter-spacing: 0.12em;
}

.bz-wuxing-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 11px;
}

.bz-wuxing-item b {
  font-family: 'Songti SC', 'STSong', 'SimSun', serif;
  font-weight: 500;
  font-size: 13px;
}

.bz-wuxing-bar {
  position: relative;
  display: inline-block;
  width: 64px;
  height: 7px;
  border: 1px solid var(--b-line);
  background: var(--b-paper-alt);
}

.bz-wuxing-bar u {
  position: absolute;
  inset: 0 auto 0 0;
  background: var(--b-ink);
  opacity: 0.55;
}

.bz-wuxing-item em {
  color: var(--b-quiet);
  font-style: normal;
}

/* ---- 胎元命宫身宫 / 神煞 ---- */
.bz-extra {
  display: flex;
  flex-wrap: wrap;
  gap: 5px 8px;
  margin-top: 8px;
  font-size: 11px;
}

.bz-extra > span {
  padding: 3px 8px;
  border: 1px solid var(--b-line);
  background: var(--b-paper);
  color: var(--b-quiet);
}

.bz-extra b {
  margin-right: 6px;
  color: var(--b-mute);
  font-weight: 400;
  letter-spacing: 0.06em;
}

.bz-shensha.is-good b {
  color: var(--cinnabar);
}

.bz-shensha.is-bad b {
  color: var(--b-ink);
  text-decoration: underline wavy var(--b-line);
}

/* ---- 大运 ---- */
.bz-dayun {
  margin-top: 14px;
  border: 1px solid var(--b-line);
  background: var(--b-paper);
}

.bz-dayun header {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  padding: 8px 10px;
  border-bottom: 1px solid var(--b-line);
}

.bz-dayun header span {
  font-family: 'Songti SC', 'STSong', 'SimSun', serif;
  font-size: 16px;
  letter-spacing: 0.16em;
}

.bz-dayun header em {
  color: var(--b-mute);
  font-size: 10px;
  font-style: normal;
}

.bz-dayun-track {
  display: flex;
  overflow-x: auto;
}

.bz-dayun-track span {
  flex: 0 0 auto;
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 88px;
  padding: 7px 9px;
  border-right: 1px solid var(--b-line-2);
  font-size: 10px;
}

.bz-dayun-track b {
  font-family: 'Songti SC', 'STSong', 'SimSun', serif;
  font-weight: 500;
  font-size: 15px;
  letter-spacing: 0.08em;
}

.bz-dayun-track i {
  color: var(--b-quiet);
  font-style: normal;
}

.bz-dayun-track em {
  color: var(--b-mute);
  font-style: normal;
}

.bz-dayun-track small {
  color: var(--b-mute);
}

.bz-dayun-track span.is-now {
  background: var(--b-paper-hi);
  box-shadow: inset 3px 0 0 var(--cinnabar);
}

.bz-dayun-track span.is-now b {
  color: var(--cinnabar);
}

/* ---- 强弱依据 ---- */
.bz-basis {
  display: flex;
  gap: 10px;
  margin-top: 10px;
  padding: 8px 10px;
  border: 1px dashed var(--b-line);
  background: var(--b-paper);
}

.bz-basis-k {
  flex: 0 0 auto;
  padding-top: 1px;
  color: var(--b-mute);
  font-size: 10px;
  letter-spacing: 0.12em;
}

.bz-basis ul {
  margin: 0;
  padding-left: 16px;
  color: var(--b-quiet);
  font-size: 11px;
  line-height: 1.6;
}

/* ---- 页脚 ---- */
.bz-foot {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 14px;
  margin-top: 10px;
  color: var(--b-mute);
  font-size: 10px;
}

@media (max-width: 640px) {
  .bz-board {
    min-width: 500px;
  }

  .bz-pl--gz {
    font-size: 22px;
  }

  .bz-analysis {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .bz-cell {
    border-bottom: 1px solid var(--b-line-2);
  }

  .bz-cell:nth-child(2n) {
    border-right: 0;
  }

  .bz-cell:nth-child(3),
  .bz-cell:nth-child(4) {
    border-bottom: 0;
  }
}
</style>
