import type { CalendarContext, ChartView, Envelope } from './types'

/** 默认经度：中山，东经 113.39°。真太阳时与历法共用。 */
export const DEFAULT_LON = 113.39

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, init)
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

export type CastMethod = 'liuyao' | 'daliuren' | 'ziwei' | 'xiaoliuren' | 'meihua' | 'qimen'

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
 * 消费解读接口的 SSE 流。
 *
 * EventSource 不支持 POST，这里用 fetch + ReadableStream 手工解析
 * `event:` / `data:` 帧。服务端约定 meta / delta / usage / done / error。
 */
async function streamSSE(
  path: string,
  payload: unknown,
  onEvent: (ev: InterpretEvent) => void,
  signal?: AbortSignal
): Promise<void> {
  const res = await fetch(path, {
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
  let buffer = ''

  const dispatch = (event: string, dataLines: string[]) => {
    if (!dataLines.length) return
    const raw = dataLines.join('\n')
    let data: unknown
    try {
      data = JSON.parse(raw)
    } catch {
      return
    }
    onEvent({ event, data } as InterpretEvent)
  }

  const consume = (text: string) => {
    buffer += text.replace(/\r\n/g, '\n')
    let sep = buffer.indexOf('\n\n')
    while (sep >= 0) {
      const frame = buffer.slice(0, sep)
      buffer = buffer.slice(sep + 2)
      let event = 'message'
      const dataLines: string[] = []
      for (const line of frame.split('\n')) {
        if (!line || line.startsWith(':')) continue
        if (line.startsWith('event:')) event = line.slice(6).trim()
        else if (line.startsWith('data:')) dataLines.push(line.slice(5).replace(/^ /, ''))
      }
      dispatch(event, dataLines)
      sep = buffer.indexOf('\n\n')
    }
  }

  try {
    while (true) {
      const { value, done } = await reader.read()
      if (done) break
      consume(decoder.decode(value, { stream: true }))
    }
    consume(decoder.decode())
    if (buffer.trim()) {
      // 流被直接关闭时，尽量把最后一帧也读出来。
      const frame = buffer
      let event = 'message'
      const dataLines: string[] = []
      for (const line of frame.split('\n')) {
        if (!line || line.startsWith(':')) continue
        if (line.startsWith('event:')) event = line.slice(6).trim()
        else if (line.startsWith('data:')) dataLines.push(line.slice(5).replace(/^ /, ''))
      }
      dispatch(event, dataLines)
    }
  } finally {
    reader.releaseLock()
  }
}

export function streamInterpret(
  chartId: string,
  question: string,
  onEvent: (ev: InterpretEvent) => void,
  signal?: AbortSignal
): Promise<void> {
  return streamSSE(
    `/api/v1/charts/${encodeURIComponent(chartId)}/interpret`,
    { question, style: 'plain' },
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
