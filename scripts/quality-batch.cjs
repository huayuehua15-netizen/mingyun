// 批量解读雷同统计：忠实复刻服务端 ai.SimilarityRatio
// （截取「## 断语」及之后 → 只留汉字 → 3-gram 集合 → Dice 系数，阈值 0.62）。
// 每术起 4 张不同盘，跑一次真实解读，算术内两两相似度，看会不会模板化。

const BASE = process.env.MINGYUN_BASE || 'http://localhost:8083'
const THRESHOLD = 0.62

// —— 度量（与 Go 端一致）——
function argumentPart(text) {
  const i = text.indexOf('## 断语')
  return i >= 0 ? text.slice(i) : text
}
function hanOnly(text) {
  let out = ''
  for (const ch of text) if (ch >= '一' && ch <= '鿿') out += ch
  return out
}
function ngrams(text, n = 3) {
  const runes = Array.from(hanOnly(text))
  const set = new Set()
  if (runes.length < n) {
    if (runes.length) set.add(runes.join(''))
    return set
  }
  for (let i = 0; i + n <= runes.length; i++) set.add(runes.slice(i, i + n).join(''))
  return set
}
function dice(a, b) {
  const ga = ngrams(argumentPart(a))
  const gb = ngrams(argumentPart(b))
  if (!ga.size || !gb.size) return 0
  const [small, big] = ga.size > gb.size ? [gb, ga] : [ga, gb]
  let inter = 0
  for (const g of small) if (big.has(g)) inter++
  return (2 * inter) / (ga.size + gb.size)
}

// —— 起盘 + 解读 ——
async function cast(method, body) {
  const r = await fetch(`${BASE}/api/v1/charts/${method}/cast`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ lon: 113.39, use_true_solar_time: true, tz: 'Asia/Shanghai', ...body })
  })
  if (!r.ok) throw new Error(`${method} cast HTTP ${r.status}: ${await r.text()}`)
  const env = await r.json()
  if (env.code !== 0) throw new Error(`${method} cast code=${env.code}: ${env.message}`)
  return env.data
}

async function interpret(chartId, question) {
  const r = await fetch(`${BASE}/api/v1/charts/${encodeURIComponent(chartId)}/interpret`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ question, style: 'plain', force: true })
  })
  if (!r.ok) throw new Error(`interpret HTTP ${r.status}: ${await r.text()}`)
  const reader = r.body.getReader()
  const dec = new TextDecoder()
  let buf = ''
  let full = ''
  let mode = ''
  while (true) {
    const { value, done } = await reader.read()
    if (done) break
    buf += dec.decode(value, { stream: true })
    let idx
    while ((idx = buf.indexOf('\n')) >= 0) {
      const line = buf.slice(0, idx).replace(/\r$/, '')
      buf = buf.slice(idx + 1)
      if (line.startsWith('event:')) {
        mode = line.slice(6).trim()
      } else if (line.startsWith('data:')) {
        const payload = line.slice(5).trim()
        if (!payload) continue
        try {
          const obj = JSON.parse(payload)
          if (mode === 'delta' && obj.text) full += obj.text
        } catch { /* 忽略非 JSON 行 */ }
      }
    }
  }
  return full
}

// —— 用例矩阵：每术 4 个明显不同的盘 ——
const CASES = {
  liuyao: [
    { question: '这次跳槽能否成功', mode: 'coin' },
    { question: '丢失的钱包能否找回', mode: 'coin' },
    { question: '本月考试能否通过', mode: 'coin' },
    { question: '这笔合作能否谈成', mode: 'coin' }
  ],
  daliuren: [
    { question: '这单生意能否成交', at: '2026-03-14T09:20:00+08:00' },
    { question: '近期出行是否顺利', at: '2026-07-02T15:40:00+08:00' },
    { question: '与合伙人会不会起争执', at: '2026-11-08T21:10:00+08:00' },
    { question: '求职面试结果如何', at: '2026-01-20T11:05:00+08:00' }
  ],
  xiaoliuren: [
    { question: '今天去谈合同顺利吗', at: '2026-02-09T10:00:00+08:00' },
    { question: '丢的东西能找到吗', at: '2026-05-18T14:30:00+08:00' },
    { question: '这周面试有戏吗', at: '2026-08-25T09:00:00+08:00' },
    { question: '近期会不会有口舌', at: '2026-12-30T16:20:00+08:00' }
  ],
  meihua: [
    { question: '项目能否如期上线', numbers: [7, 23] },
    { question: '这段感情能否长久', numbers: [15, 8] },
    { question: '今天出行顺不顺', numbers: [3, 29] },
    { question: '这笔投资会不会亏', numbers: [21, 12] }
  ],
  qimen: [
    { question: '这次谈判哪方占优', at: '2026-04-06T13:15:00+08:00' },
    { question: '近期事业走向如何', at: '2026-06-21T08:45:00+08:00' },
    { question: '诉讼能否胜诉', at: '2026-09-11T19:30:00+08:00' },
    { question: '该选哪个offer', at: '2026-12-02T10:50:00+08:00' }
  ],
  ziwei: [
    { question: '近年事业与财运走势', gender: 'male', calendar_type: 'solar', birth_date: '1992-06-15', birth_time: '07:30' },
    { question: '婚姻感情何时有着落', gender: 'female', calendar_type: 'solar', birth_date: '1998-11-03', birth_time: '22:10' },
    { question: '适合创业还是打工', gender: 'male', calendar_type: 'lunar', birth_date: '1985-03-20', birth_time: '13:00' },
    { question: '健康与精力状况', gender: 'female', calendar_type: 'solar', birth_date: '2000-01-28', birth_time: '04:45' }
  ],
  bazi: [
    { question: '近年事业财运走势', gender: 'male', calendar_type: 'solar', birth_date: '1990-05-15', birth_time: '10:30' },
    { question: '婚姻与感情何时稳定', gender: 'female', calendar_type: 'solar', birth_date: '1995-12-02', birth_time: '23:40' },
    { question: '适合什么发展方向', gender: 'male', calendar_type: 'lunar', birth_date: '1988-08-08', birth_time: '05:00' },
    { question: '今年健康要注意什么', gender: 'female', calendar_type: 'solar', birth_date: '1972-12-30', birth_time: '04:15' }
  ]
}

const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

async function main() {
  const rows = []
  const perArt = {}
  for (const [method, cases] of Object.entries(CASES)) {
    const readings = []
    for (const c of cases) {
      try {
        const chart = await cast(method, c)
        const text = await interpret(chart.chart_id, c.question)
        const verdictLen = argumentPart(text).length
        readings.push({ question: c.question, text, len: text.length, verdictLen })
        await sleep(1200)
      } catch (e) {
        readings.push({ question: c.question, error: String(e) })
      }
    }
    perArt[method] = readings
    const ok = readings.filter((r) => r.text)
    const pairs = []
    for (let i = 0; i < ok.length; i++)
      for (let j = i + 1; j < ok.length; j++) pairs.push(dice(ok[i].text, ok[j].text))
    const max = pairs.length ? Math.max(...pairs) : 0
    const mean = pairs.length ? pairs.reduce((a, b) => a + b, 0) / pairs.length : 0
    rows.push({
      method,
      n: ok.length,
      fail: readings.length - ok.length,
      avgLen: ok.length ? Math.round(ok.reduce((a, r) => a + r.len, 0) / ok.length) : 0,
      maxSim: max,
      meanSim: mean,
      over: max >= THRESHOLD
    })
    console.log(`${method}: ${ok.length}/4 成功，两两相似度 max=${(max * 100).toFixed(1)}% mean=${(mean * 100).toFixed(1)}% ${max >= THRESHOLD ? '⚠ 超阈' : 'OK'}`)
  }

  // 全局：跨术之间也应低相似（同一模型风格 vs 内容模板）
  console.log('\n=== 汇总 ===')
  console.table(rows.map((r) => ({
    术: r.method, 成功: r.n, 失败: r.fail, 平均字数: r.avgLen,
    最大相似度: (r.maxSim * 100).toFixed(1) + '%',
    平均相似度: (r.meanSim * 100).toFixed(1) + '%',
    判定: r.over ? '雷同超阈' : '通过'
  })))
  const anyOver = rows.some((r) => r.over)
  console.log(anyOver ? '\n结论：存在术内两两相似度 ≥ 62%，需复核。' : `\n结论：七术术内两两相似度均 < ${THRESHOLD * 100}%，未见模板化。`)
  require('fs').writeFileSync('quality_batch_result.json', JSON.stringify(perArt, null, 2))
}

main().catch((e) => { console.error(e); process.exit(1) })
