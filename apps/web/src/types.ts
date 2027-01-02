export interface Term {
  name: string
  at: string
  is_jie: boolean
}

export interface MonthGeneral {
  zhi: string
  name: string
  after_term: string
}

export interface CalendarContext {
  solar_time: string
  true_solar_time: string
  lunar_date: string
  year_gz: string
  month_gz: string
  day_gz: string
  hour_gz: string
  xun_kong: [string, string]
  prev_term: Term
  next_term: Term
  month_general: MonthGeneral
  day_boundary: string
  true_solar_used: boolean
  warnings?: string[]
}

export type FactWeight = 'core' | 'normal' | 'minor'

export interface Fact {
  key: string
  label: string
  value: string
  anchor?: string
  weight: FactWeight
}

export interface ChangedLine {
  kind: string
  gan: string
  zhi: string
  wu_xing: string
  liu_qin: string
  relation?: string
}

export interface LinePayload {
  position: number
  kind: string
  yin_yang: '阴' | '阳'
  moving: boolean
  gan: string
  zhi: string
  wu_xing: string
  liu_qin: string
  liu_shen: string
  shi?: boolean
  ying?: boolean
  marks?: string[]
  change?: ChangedLine
}

export interface FuShen {
  under_position: number
  liu_qin: string
  gan: string
  zhi: string
  wu_xing: string
}

export interface UseShenCandidate {
  name: string
  positions?: number[]
  fu_positions?: number[]
}

export interface SurnameHint {
  position: number
  zhi: string
  animal: string
  surname?: string
  is_shi?: boolean
  is_ying?: boolean
}

export interface UseShenPlan {
  topic: string
  topic_label: string
  rule_id: string
  confidence: 'definite' | 'needs_gender' | 'open' | 'fuzzy' | string
  primary?: string[]
  secondary?: string[]
  taboo?: string[]
  rationale: string
  candidates?: UseShenCandidate[]
  surname_hints?: SurnameHint[]
}

export interface LiuYaoPayload {
  question?: string
  gua_name: string
  upper: string
  lower: string
  palace: string
  palace_wuxing: string
  rank: string
  shi_yao: number
  ying_yao: number
  lines: LinePayload[]
  changed_gua?: string
  changed_palace?: string
  fu_shen?: FuShen[]
  month_gz: string
  day_gz: string
  month_zhi: string
  day_zhi: string
  xun_kong: [string, string]
  use_shen?: UseShenPlan
}

export interface DaLiuRenTianPan {
  earth: string
  heaven: string
  heaven_wuxing: string
  liu_qin: string
  tian_jiang: string
  shen_sha?: string[]
}

export interface DaLiuRenSiKe {
  index: number
  name: string
  lower: string
  upper: string
  lower_wuxing: string
  upper_wuxing: string
  relation: string
}

export interface DaLiuRenChuan {
  index: number
  name: string
  branch: string
  palace: string
  tian_jiang: string
  liu_qin: string
}

export interface DaLiuRenShenSha {
  name: string
  zhi: string
  value: string
}

export interface DaLiuRenPayload {
  question?: string
  month_general: MonthGeneral
  hour_zhi: string
  day_gan: string
  day_zhi: string
  month_zhi: string
  xun_kong: [string, string]
  tian_pan: DaLiuRenTianPan[]
  si_ke: DaLiuRenSiKe[]
  san_chuan: DaLiuRenChuan[]
  ke_ti: string
  gate: string
  shen_sha?: DaLiuRenShenSha[]
  school?: Record<string, string>
}

export interface ZiWeiStar {
  name: string
  kind: string
  hua?: string
}

export interface ZiWeiSihua {
  gan: string
  star: string
  hua: string
}

export interface ZiWeiDaXian {
  index: number
  name: string
  branch: string
  start_age: number
  end_age: number
  range: string
}

export interface ZiWeiPalace {
  index: number
  branch: string
  stem: string
  stem_branch: string
  name: string
  is_ming?: boolean
  is_shen?: boolean
  major_stars?: ZiWeiStar[]
  minor_stars?: ZiWeiStar[]
  sihua?: string[]
  daxian_start?: number
  daxian_end?: number
  daxian_range?: string
}

export interface ZiWeiPayload {
  question?: string
  gender: string
  calendar_type: string
  birth_date: string
  birth_time: string
  is_leap_month: boolean
  leap_month_policy: string
  lunar_date: string
  solar_date: string
  year_gz: string
  ming_gong: string
  shen_gong: string
  wu_xing_ju: string
  ziwei_pos: string
  tianfu_pos: string
  palaces: ZiWeiPalace[]
  da_xian: ZiWeiDaXian[]
  sihua_year: ZiWeiSihua[]
  school?: Record<string, string>
}

export interface BaZiCangGan {
  gan: string
  wu_xing: string
  shi_shen: string
  tier: string
}

export interface BaZiPillar {
  label: string
  gan: string
  zhi: string
  gan_zhi: string
  gan_shi_shen: string
  zhi_shi_shen: string
  cang_gan?: BaZiCangGan[]
  nayin: string
  di_shi: string
}

export interface BaZiDaYun {
  index: number
  gan_zhi: string
  gan: string
  zhi: string
  gan_shi_shen: string
  zhi_shi_shen: string
  di_shi: string
  start_age: number
  start_year: number
  end_year: number
}

export interface BaZiShenSha {
  name: string
  zhi: string
  pillar: string
  kind: string
}

export interface BaZiPayload {
  question?: string
  gender: string
  calendar_type: string
  birth_date: string
  birth_time: string
  lunar_date: string
  solar_date: string
  true_solar_used?: boolean
  pillars: BaZiPillar[]
  day_master: string
  day_master_wu_xing: string
  wu_xing_count: Record<string, number>
  strength: { de_ling: boolean; de_di: number; de_shi: number; score: number; tier: string; basis?: string[] }
  ge_ju: { name: string; basis: string }
  yong_shen: { fuyi: string[]; tiaohou?: string; method: string }
  tai_yuan: string
  ming_gong: string
  shen_gong: string
  shen_sha?: BaZiShenSha[]
  qi_yun: { forward: boolean; base_term: string; days: string; start_age: number; start_year: number }
  da_yun: BaZiDaYun[]
  school?: Record<string, string>
}

export type ChartPayload =
  | LiuYaoPayload
  | DaLiuRenPayload
  | ZiWeiPayload
  | XiaoLiuRenPayload
  | MeiHuaPayload
  | QiMenPayload
  | BaZiPayload

export interface XiaoLiuRenPalace {
  index: number
  name: string
  element: string
  deity: string
  direction: string
  luck: string
  meaning: string
}

export interface XiaoLiuRenPayload {
  question?: string
  lunar_month: number
  lunar_day: number
  lunar_leap?: boolean
  hour_zhi: string
  month_palace: XiaoLiuRenPalace
  day_palace: XiaoLiuRenPalace
  final_palace: XiaoLiuRenPalace
  six_palaces: XiaoLiuRenPalace[]
  school?: Record<string, string>
}

export interface MeiHuaTrigram {
  name: string
  element: string
}

export interface MeiHuaHexagram {
  name: string
  upper: string
  lower: string
  /** 自下而上，true 为阳。 */
  lines: boolean[]
}

export interface MeiHuaPayload {
  question?: string
  mode: string
  numbers?: number[]
  year_zhi?: string
  lunar_date?: string
  hour_zhi?: string
  upper_number: number
  lower_number: number
  moving_number: number
  ben_gua: MeiHuaHexagram
  hu_gua: MeiHuaHexagram
  bian_gua: MeiHuaHexagram
  moving_line: number
  ti_gua: MeiHuaTrigram
  yong_gua: MeiHuaTrigram
  relation: string
  changed_relation: string
  school?: Record<string, string>
}

export interface QiMenPalace {
  index: number
  name: string
  gua: string
  direction: string
  earth_gan: string
  heaven_gan: string
  earth_wu_xing: string
  heaven_wu_xing: string
  star: string
  door: string
  god: string
  men_po?: boolean
  kong?: boolean
  horse?: boolean
  is_zhi_fu?: boolean
  is_zhi_shi?: boolean
}

export interface QiMenPayload {
  question?: string
  dun: string
  ju: number
  yuan: string
  solar_term: string
  term_at: string
  year_gz: string
  month_gz: string
  day_gz: string
  hour_gz: string
  xun_shou: string
  instrument: string
  zhi_fu: string
  zhi_fu_palace: number
  zhi_shi: string
  zhi_shi_palace: number
  kong: [string, string]
  horse: string
  horse_palace: number
  palaces: QiMenPalace[]
  school?: Record<string, string>
}

export function isLiuYaoPayload(payload: ChartPayload): payload is LiuYaoPayload {
  return 'gua_name' in payload && 'lines' in payload
}

export function isDaLiuRenPayload(payload: ChartPayload): payload is DaLiuRenPayload {
  return 'tian_pan' in payload && 'san_chuan' in payload
}

export function isZiWeiPayload(payload: ChartPayload): payload is ZiWeiPayload {
  return 'palaces' in payload && 'ming_gong' in payload
}

export function isXiaoLiuRenPayload(payload: ChartPayload): payload is XiaoLiuRenPayload {
  return 'six_palaces' in payload && 'final_palace' in payload
}

export function isMeiHuaPayload(payload: ChartPayload): payload is MeiHuaPayload {
  return 'ben_gua' in payload && 'ti_gua' in payload
}

export function isQiMenPayload(payload: ChartPayload): payload is QiMenPayload {
  return 'palaces' in payload && 'zhi_fu' in payload
}

export function isBaZiPayload(payload: ChartPayload): payload is BaZiPayload {
  return 'pillars' in payload && 'day_master' in payload && 'da_yun' in payload
}

export interface Entropy {
  entropy_id: string
  backs: number[]
  entropy_proof: string
  source: string
  created_at: string
}

/** 验案闭环：应验结论四档 + 未标。 */
export type OutcomeKey = 'hit' | 'partial' | 'miss' | 'pending'

/** 服务端随盘面返回的复盘快照。 */
export interface ChartReview {
  outcome?: OutcomeKey | ''
  outcome_note?: string
  outcome_at?: string
  notes?: string
  notes_at?: string
}

export interface ChartView {
  chart_id: string
  method: string
  engine_version: string
  question?: string
  calendar: CalendarContext
  school?: Record<string, string>
  payload: ChartPayload
  facts: Fact[]
  warnings?: string[]
  entropy?: Entropy
  review?: ChartReview
  created_at: string
}

export interface Envelope<T> {
  code: number
  message: string
  data: T
  request_id: string
  server_time: string
}

export type ViewName = 'home' | 'cast' | 'archive' | 'codex' | 'academy' | 'settings'

export type ArchiveStatus = 'pending' | 'reading' | 'done' | 'error'

export type FollowupStatus = 'streaming' | 'done' | 'error'

/** 同一张盘内的一条追问对话，role 只允许 user / assistant。 */
export interface FollowupMessage {
  id: string
  role: 'user' | 'assistant'
  content: string
  created_at: string
  model?: string
  status?: FollowupStatus
  error?: string
}

/** 一份历史解读（重新解读后旧版留痕，最新一版在 ArchiveEntry.reading）。 */
export interface ReadingVersion {
  id: string
  created_at: string
  mode: 'ai' | 'offline' | ''
  model: string
  reading: string
}

/**
 * 卦历记录以浏览器本机为主，盘面与复盘字段同步保存到服务端（可按盘补回）。
 * chart 存完整盘面，便于从「卦历」直接翻回原盘。
 */
export interface ArchiveEntry {
  chart_id: string
  question: string
  /** 旧六爻记录字段；六术统一展示优先用 title / subtitle。 */
  gua_name?: string
  changed_gua?: string
  title?: string
  subtitle?: string
  method?: string
  saved_at: string
  cast_at?: string
  read_at?: string
  status?: ArchiveStatus
  topic_label?: string
  mode: 'ai' | 'offline' | ''
  model: string
  reading: string
  reading_error?: string
  followups?: FollowupMessage[]
  /** 验案复盘：应 / 半应 / 不应 / 未应；未标时为空。 */
  outcome?: OutcomeKey | ''
  outcome_note?: string
  outcome_at?: string
  /** 解读页本人批注。 */
  notes?: string
  notes_at?: string
  /** 重新解读留下的旧版（最多保留 5 版）。 */
  reading_versions?: ReadingVersion[]
  chart: ChartView
}
