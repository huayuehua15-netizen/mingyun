/**
 * 月相：历法条上的「朔望」标记。
 *
 * 农历日以朔日（初一）为月相起点，故月龄 ≈ 农历日 - 1，不需要再查朔的时刻：
 * 这对排盘场景足够（同一天内月相不变），也避免引入天文历表依赖。
 * 接口回传的 `lunar_date` 是「腊月廿二」这类中文串，这里做纯解析，取不到就返回 null
 * 让调用方省略月相，不做任何猜测。
 */

const DAY_MAP: Record<string, number> = {
  一: 1,
  二: 2,
  三: 3,
  四: 4,
  五: 5,
  六: 6,
  七: 7,
  八: 8,
  九: 9,
  十: 10
}

const SYNODIC = 29.530588853

/** 「腊月廿二」→ 22；解析失败返回 null。 */
export function lunarDayIndex(lunarDate?: string): number | null {
  if (!lunarDate) return null
  const at = lunarDate.lastIndexOf('月')
  if (at < 0) return null
  const d = lunarDate.slice(at + 1).trim()
  if (!d) return null
  if (d.startsWith('初')) return DAY_MAP[d.slice(1)] ?? null
  if (d === '十') return 10
  if (d.startsWith('二十')) return 20 + (DAY_MAP[d.slice(2)] ?? 0)
  if (d === '二十') return 20
  if (d.startsWith('廿')) return 20 + (DAY_MAP[d.slice(1)] ?? 0)
  if (d === '卅' || d === '三十') return 30
  if (d.startsWith('十')) return 10 + (DAY_MAP[d[1]] ?? 0)
  return null
}

export interface MoonPhase {
  /** 月龄（天，0 = 朔） */
  age: number
  /** 0–1 可视亮度比例 */
  illum: number
  /** 朔 / 蛾眉月 / 上弦 / 盈凸月 / 望 / 亏凸月 / 下弦 / 残月 */
  name: string
  /** 朔望为 true，历法条上会加重显示 */
  key: boolean
}

export function moonPhase(lunarDate?: string): MoonPhase | null {
  const day = lunarDayIndex(lunarDate)
  if (!day || day < 1 || day > 30) return null
  const age = day - 1
  const illum = (1 - Math.cos((2 * Math.PI * age) / SYNODIC)) / 2
  let name: string
  let key = false
  if (day === 1) {
    name = '朔'
    key = true
  } else if (day === 15 || day === 16) {
    name = '望'
    key = true
  } else if (day === 8) {
    name = '上弦'
    key = true
  } else if (day === 23) {
    name = '下弦'
    key = true
  } else if (day < 8) name = '蛾眉月'
  else if (day < 15) name = '盈凸月'
  else if (day < 23) name = '亏凸月'
  else name = '残月'
  return { age, illum, name, key }
}

/**
 * 月相盘的 SVG path（半径 r 的圆，右半边固定为亮/暗边界）。
 * k = cos(2π·age/周期)：+1 朔（全暗），-1 望（全亮）。
 * 返回一个可直接 fill 的路径字符串；上半段走外圆、下半段走 terminator 椭圆。
 */
export function moonDiscPath(phase: MoonPhase, r: number): string {
  const k = Math.cos((2 * Math.PI * phase.age) / SYNODIC)
  const rx = Math.abs(k) * r
  // 朔前（k>0）亮面朝右；望后（k<0）亮面朝左
  const litRight = phase.age < SYNODIC / 2
  const outerSweep = litRight ? 1 : 0
  const innerSweep = k > 0 ? (litRight ? 0 : 1) : litRight ? 1 : 0
  if (rx < 0.35) {
    // 接近弦月：半盘
    return `M0 ${-r} A ${r} ${r} 0 0 ${outerSweep} 0 ${r} Z`
  }
  return `M0 ${-r} A ${r} ${r} 0 0 ${outerSweep} 0 ${r} A ${rx} ${r} 0 0 ${innerSweep} 0 ${-r} Z`
}
