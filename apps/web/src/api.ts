import type { CalendarContext, ChartView, Envelope } from './types'

/** 默认经度：中山，东经 113.39°。真太阳时与历法共用。 */
export const DEFAULT_LON = 113.39

/**
 * 接口根地址。
 *
 * 网页端走同源反代，默认为空串，请求仍是 `/api/v1/...`，行为与以前完全一致。
 * APP 版（Capacitor 套壳）里页面来源是 https://localhost，同源反代不存在，
 * 必须在设置页里填后端地址，存在 localStorage 的 `mingyun.api_base` 里。
 *
 * 优先级：本地覆盖（用户设置页填的）> 构建期 VITE_API_BASE > 空串（同源）。
 * 放在运行时解析而不是编译期常量，是因为 APP 装到手机上之后没法重新编译。
 */
const API_BASE_STORAGE_KEY = 'mingyun.api_base'
const API_BASE_BUILTIN = (import.meta.env.VITE_API_BASE ?? '').replace(/\/+$/, '')

function readStoredBase(): string {
  if (typeof localStorage === 'undefined') return ''
  try {
    return (localStorage.getItem(API_BASE_STORAGE_KEY) ?? '').trim().replace(/\/+$/, '')
  } catch {
    // 隐私模式下 localStorage 可能抛异常，退回构建期值。
    return ''
  }
}

/** 当前生效的接口根地址，设置页改完立即刷新页面缓存。 */
export function currentAPIBase(): string {
  return readStoredBase() || API_BASE_BUILTIN
}

/**
 * 写入后端的根地址；传空串表示清除本地覆盖，回到构建期默认（网页端即同源）。
 * 只做地址合法性校验，不负责探测可达性——那是设置页「测试」按钮的事。
 */
export function setAPIBase(base: string): void {
  const value = base.trim().replace(/\/+$/, '')
  if (!value) {
    localStorage.removeItem(API_BASE_STORAGE_KEY)
    return
  }
  if (!/^https?:\/\/[^\s]+$/i.test(value)) {
    throw new Error('地址必须以 http:// 或 https:// 开头')
  }
  localStorage.setItem(API_BASE_STORAGE_KEY, value)
}

/** 把 `/api/v1/...` 拼成完整地址；根地址为空时原样返回。 */
export function apiURL(path: string): string {
  const base = currentAPIBase()
  return base ? `${base}${path}` : path
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(apiURL(path), init)
  let body: Envelope<T>
  try {
    body = (await res.json()) as Envelope<T>
  } catch {
    throw new Error(`服务返回了非 JSON 响应（HTTP ${res.status}）`)
  }
  if (!res.ok || body.code !== 0) {
    throw new Error(body.message || `请求失败（HTTP ${res.status}）`)
  }
  return body.data
}

export function fetchCalendar(at?: string): Promise<CalendarContext> {
  const params = new URLSearchParams({ lon: String(DEFAULT_LON) })
  if (at) params.set('at', at)
  return request<CalendarContext>(`/api/v1/meta/calendar?${params.toString()}`)
}

export interface AIProviderPreset {
  id: string
  name: string
  region: string
  base_url: string
  default_model: string
  models: string[] | null
  key_hint?: string
  note?: string
  docs_url?: string
  custom?: boolean
}

export interface AISettingsFallbackView {
  enabled: boolean
  provider_id: string
  provider_name: string
  provider: string
  model: string
  base_url: string
  has_key: boolean
  key_hint?: string
  key_encrypted: boolean
  temperature: number
  max_tokens: number
  source: 'file' | 'env' | 'none' | string
  updated_at?: string
}

export interface AISettingsView {
  enabled: boolean
  provider_id: string
  provider_name: string
  provider: string
  model: string
  base_url: string
  has_key: boolean
  key_hint?: string
  key_encrypted: boolean
  temperature: number
  max_tokens: number
  timeout_seconds: number
  source: 'file' | 'env' | 'none' | string
  writable: boolean
  readonly_reason?: string
  updated_at?: string
  presets: AIProviderPreset[]
  fallback: AISettingsFallbackView
}

export interface AISettingsInput {
  provider_id?: string
  base_url?: string
  model?: string
  api_key?: string
  temperature?: number
  max_tokens?: number
}

export interface AITestResult {
  ok: boolean
  latency_ms: number
  message: string
  preview?: string
  provider?: string
  model?: string
}

export function fetchAISettings(): Promise<AISettingsView> {
  return request<AISettingsView>('/api/v1/settings/ai')
}

export function saveAISettings(input: AISettingsInput): Promise<AISettingsView> {
  return request<AISettingsView>('/api/v1/settings/ai', {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input)
  })
}

export function clearAISettings(): Promise<AISettingsView> {
  return request<AISettingsView>('/api/v1/settings/ai', { method: 'DELETE' })
}

export function testAISettings(input: AISettingsInput): Promise<AITestResult> {
  return request<AITestResult>('/api/v1/settings/ai/test', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input)
  })
}

export function saveAIFallback(input: AISettingsInput): Promise<AISettingsView> {
  return request<AISettingsView>('/api/v1/settings/ai/fallback', {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input)
  })
}

export function clearAIFallback(): Promise<AISettingsView> {
  return request<AISettingsView>('/api/v1/settings/ai/fallback', { method: 'DELETE' })
}

export function testAIFallback(input: AISettingsInput): Promise<AITestResult> {
  return request<AITestResult>('/api/v1/settings/ai/fallback/test', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input)
  })
}

export interface CastRequest {
  mode?: 'coin' | 'manual' | 'time' | 'numbers'
  question?: string
  topic?: string
  gender?: string
  at?: string
  lon?: number
  tz?: string
  use_true_solar_time?: boolean
  day_boundary?: 'zi_chu' | 'zi_zheng'
  lines?: string[]
  coins?: number[][]
  numbers?: number[]
  calendar_type?: 'solar' | 'lunar'
  birth_date?: string
  birth_time?: string
  is_leap_month?: boolean
  leap_month_policy?: 'as_this_month' | 'as_next_month'
}

export type CastMethod = 'liuyao' | 'daliuren' | 'ziwei' | 'xiaoliuren' | 'meihua' | 'qimen' | 'bazi'

export function castChart(method: CastMethod, req: CastRequest): Promise<ChartView> {
  return request<ChartView>(`/api/v1/charts/${method}/cast`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      lon: DEFAULT_LON,
      use_true_solar_time: true,
      ...req
    })
  })
}

export function castLiuYao(req: CastRequest): Promise<ChartView> {
  return castChart('liuyao', req)
}

export interface ChartSummary {
  chart_id: string
  method: CastMethod
  question?: string
  summary?: string
  created_at: string
}

export interface ChartList {
  items: ChartSummary[]
  total: number
  next_cursor?: string
}

export function fetchChartList(limit = 100): Promise<ChartList> {
  const params = new URLSearchParams({ limit: String(limit) })
  return request<ChartList>(`/api/v1/charts?${params.toString()}`)
}

export function fetchChart(chartId: string): Promise<ChartView> {
  return request<ChartView>(`/api/v1/charts/${encodeURIComponent(chartId)}`)
}

export interface ReviewPatch {
  outcome?: string
  outcome_note?: string
  notes?: string
}

export interface ReviewResult {
  chart_id: string
  review: {
    outcome?: string
    outcome_note?: string
    outcome_at?: string
    notes?: string
    notes_at?: string
  } | null
}

/** 保存应验结论、复盘笔记或本人批注（只覆盖传入的字段）。 */
export function patchChartReview(chartId: string, patch: ReviewPatch): Promise<ReviewResult> {
  return request<ReviewResult>(`/api/v1/charts/${encodeURIComponent(chartId)}/review`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(patch)
  })
}

/** 服务端保存的一条对话记录。 */
export interface MessageView {
  message_id: string
  role: 'user' | 'assistant'
  kind: 'reading' | 'followup'
  content: string
  mode?: string
  model?: string
  provider?: string
  prompt_tokens?: number
  output_tokens?: number
  created_at: string
}

export interface MessageList {
  chart_id: string
  items: MessageView[]
}

/**
 * 取一张盘在服务端保存的解读与追问。
 *
 * 存储不支持消息表（老部署用文件或内存后端）时后端返回空列表，
 * 调用方按「没有服务端历史」处理即可，不需要额外区分。
 */
export function fetchMessages(chartId: string): Promise<MessageList> {
  return request<MessageList>(`/api/v1/charts/${encodeURIComponent(chartId)}/messages`)
}

export type InterpretMode = 'ai' | 'offline'

export interface InterpretMeta {
  message_id: string
  mode: InterpretMode
  model: string
  provider: string
  chart_id: string
  /** 主线路失败后切到备用线路时补发，Model / Provider 已是备用线路的。 */
  fallback?: boolean
  primary_model?: string
  /**
   * 命中服务端解读缓存。此时正文是先前同一张盘 + 同一个问题生成的那份，
   * 没有调用模型、也没有消耗额度；前端只用来提示“这份解读是复用已有结果”。
   */
  cached?: boolean
}

export interface InterpretUsage {
  prompt_tokens: number
  completion_tokens: number
  total_tokens?: number
}

export type InterpretEvent =
  | { event: 'meta'; data: InterpretMeta }
  | { event: 'delta'; data: { text: string } }
  | { event: 'usage'; data: InterpretUsage }
  | { event: 'done'; data: { message_id: string; finish_reason: string } }
  | { event: 'error'; data: { code: number; message: string } }

/**
 * SSE 帧解析器。
 *
 * 两种传输（fetch 流、XHR 进度）共用这一份解析逻辑，避免行为漂移。
 * 服务端约定 meta / delta / usage / done / error。
 */
class SSEFrameParser {
  private buffer = ''
  private readonly onEvent: (ev: InterpretEvent) => void

  constructor(onEvent: (ev: InterpretEvent) => void) {
    this.onEvent = onEvent
  }

  private dispatch(event: string, dataLines: string[]) {
    if (!dataLines.length) return
    let data: unknown
    try {
      data = JSON.parse(dataLines.join('\n'))
    } catch {
      return
    }
    this.onEvent({ event, data } as InterpretEvent)
  }

  private takeFrame(frame: string) {
    let event = 'message'
    const dataLines: string[] = []
    for (const line of frame.split('\n')) {
      if (!line || line.startsWith(':')) continue
      if (line.startsWith('event:')) event = line.slice(6).trim()
      else if (line.startsWith('data:')) dataLines.push(line.slice(5).replace(/^ /, ''))
    }
    this.dispatch(event, dataLines)
  }

  /** 喂一段新文本，尽可能吐出完整帧。 */
  push(text: string): void {
    this.buffer += text.replace(/\r\n/g, '\n')
    let sep = this.buffer.indexOf('\n\n')
    while (sep >= 0) {
      const frame = this.buffer.slice(0, sep)
      this.buffer = this.buffer.slice(sep + 2)
      this.takeFrame(frame)
      sep = this.buffer.indexOf('\n\n')
    }
  }

  /** 流结束时把残留的最后一帧也读出来。 */
  flush(): void {
    if (!this.buffer.trim()) return
    const frame = this.buffer
    this.buffer = ''
    this.takeFrame(frame)
  }
}

/**
 * iOS 的 WKWebView 会缓冲 `fetch()` 的响应体，等整段响应结束才交给
 * ReadableStream，流式解读会退化成「转很久然后一次性出现」。
 * XHR 的 progress 事件不受该限制，所以在原生 iOS 上默认走 XHR。
 */
function streamingSupported(): boolean {
  const cap = typeof window === 'undefined' ? undefined : window.Capacitor
  if (cap?.isNativePlatform?.() && cap?.getPlatform?.() === 'ios') return false
  return typeof ReadableStream !== 'undefined' && typeof TextDecoder !== 'undefined'
}

async function streamViaFetch(
  path: string,
  payload: unknown,
  parser: SSEFrameParser,
  signal?: AbortSignal
): Promise<void> {
  const res = await fetch(apiURL(path), {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Accept: 'text/event-stream'
    },
    body: JSON.stringify(payload),
    signal
  })

  if (!res.ok) {
    let message = `请求失败（HTTP ${res.status}）`
    try {
      const body = (await res.json()) as Envelope<unknown>
      if (body?.message) message = body.message
    } catch {
      // 非 JSON 错误体，保留状态码提示。
    }
    throw new Error(message)
  }
  if (!res.body) throw new Error('接口没有返回流')

  const reader = res.body.getReader()
  const decoder = new TextDecoder()
  try {
    while (true) {
      const { value, done } = await reader.read()
      if (done) break
      parser.push(decoder.decode(value, { stream: true }))
    }
    parser.push(decoder.decode())
    parser.flush()
  } finally {
    reader.releaseLock()
  }
}

function streamViaXHR(
  path: string,
  payload: unknown,
  parser: SSEFrameParser,
  signal?: AbortSignal
): Promise<void> {
  return new Promise<void>((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    let consumed = 0
    let settled = false

    const finish = (err?: Error) => {
      if (settled) return
      settled = true
      signal?.removeEventListener('abort', onAbort)
      if (err) reject(err)
      else resolve()
    }

    const onAbort = () => {
      xhr.abort()
      finish(new DOMException('解读已取消', 'AbortError'))
    }

    xhr.open('POST', apiURL(path), true)
    xhr.setRequestHeader('Content-Type', 'application/json')
    xhr.setRequestHeader('Accept', 'text/event-stream')

    xhr.onprogress = () => {
      // responseText 是累计的，只把新增部分喂给解析器。
      const text = xhr.responseText
      if (text.length > consumed) {
        parser.push(text.slice(consumed))
        consumed = text.length
      }
    }

    xhr.onload = () => {
      if (xhr.status < 200 || xhr.status >= 300) {
        let message = `请求失败（HTTP ${xhr.status}）`
        try {
          const body = JSON.parse(xhr.responseText) as Envelope<unknown>
          if (body?.message) message = body.message
        } catch {
          // 非 JSON 错误体，保留状态码提示。
        }
        finish(new Error(message))
        return
      }
      const text = xhr.responseText
      if (text.length > consumed) parser.push(text.slice(consumed))
      parser.flush()
      finish()
    }

    xhr.onerror = () => finish(new Error('网络连接中断，未能收到解读'))
    xhr.ontimeout = () => finish(new Error('解读请求超时'))

    if (signal) {
      if (signal.aborted) {
        finish(new DOMException('解读已取消', 'AbortError'))
        return
      }
      signal.addEventListener('abort', onAbort, { once: true })
    }

    xhr.send(JSON.stringify(payload))
  })
}

/** 消费解读接口的 SSE 流：能流式就用 fetch，否则退回 XHR 进度。 */
function streamSSE(
  path: string,
  payload: unknown,
  onEvent: (ev: InterpretEvent) => void,
  signal?: AbortSignal
): Promise<void> {
  const parser = new SSEFrameParser(onEvent)
  if (streamingSupported()) {
    return streamViaFetch(path, payload, parser, signal)
  }
  if (typeof XMLHttpRequest === 'undefined') {
    return streamViaFetch(path, payload, parser, signal)
  }
  return streamViaXHR(path, payload, parser, signal)
}

export function streamInterpret(
  chartId: string,
  question: string,
  onEvent: (ev: InterpretEvent) => void,
  signal?: AbortSignal,
  force = false
): Promise<void> {
  const payload: Record<string, unknown> = { question, style: 'plain' }
  if (force) payload.force = true
  return streamSSE(
    `/api/v1/charts/${encodeURIComponent(chartId)}/interpret`,
    payload,
    onEvent,
    signal
  )
}

export interface FollowupHistoryTurn {
  role: 'user' | 'assistant'
  content: string
}

/**
 * 同一张盘内的追问。请求体额外携带本地 chart 快照：API 重启后旧盘不在
 * 服务端内存时，仍能按原盘事实回答，而不是凭空重起一卦。
 */
export function streamFollowup(
  chart: ChartView,
  message: string,
  history: FollowupHistoryTurn[],
  onEvent: (ev: InterpretEvent) => void,
  signal?: AbortSignal
): Promise<void> {
  return streamSSE(
    `/api/v1/charts/${encodeURIComponent(chart.chart_id)}/messages`,
    { message, history, style: 'plain', chart },
    onEvent,
    signal
  )
}
