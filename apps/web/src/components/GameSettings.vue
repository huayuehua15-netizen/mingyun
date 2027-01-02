<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import {
  clearAIFallback,
  clearAISettings,
  fetchAISettings,
  saveAIFallback,
  saveAISettings,
  testAIFallback,
  testAISettings
} from '../api'
import { currentAPIBase, setAPIBase } from '../api'
import type { AISettingsInput, AISettingsView, AIProviderPreset, AITestResult } from '../api'

const props = defineProps<{
  initial: AISettingsView | null
  initialError?: string
}>()

const emit = defineEmits<{
  (e: 'updated', value: AISettingsView): void
  (e: 'home'): void
}>()

const settings = ref<AISettingsView | null>(props.initial)
const loading = ref(false)
const saving = ref(false)
const testing = ref(false)
const clearing = ref(false)
const confirmingClear = ref(false)
const error = ref(props.initialError || '')
const localError = ref('')
const savedNotice = ref('')
const testResult = ref<AITestResult | null>(null)

const selectedProvider = ref('')
const baseURL = ref('')
const model = ref('')
const apiKey = ref('')
const temperature = ref(0.5)
const maxTokens = ref(1200)
const customBase = ref(false)
const showBase = ref(false)
const showAdvanced = ref(false)
const backupOpen = ref(false)

// 备用线路：主线路 429 / 超时 / 5xx 时自动切过去，界面独立于主线路表单。
const fbProvider = ref('')
const fbBaseURL = ref('')
const fbModel = ref('')
const fbKey = ref('')
const fbShowBase = ref(false)
const fbSaving = ref(false)
const fbTesting = ref(false)
const fbClearing = ref(false)
const fbConfirming = ref(false)
const fbError = ref('')
const fbNotice = ref('')
const fbTestResult = ref<AITestResult | null>(null)

const presets = computed(() => settings.value?.presets ?? [])

const groups = computed(() =>
  [
    { key: 'cn', label: '国内直连', items: presets.value.filter((p) => p.region === 'cn') },
    { key: 'global', label: '海外接口', items: presets.value.filter((p) => p.region === 'global') },
    { key: 'local', label: '本机与自建', items: presets.value.filter((p) => p.region === 'local') },
    { key: 'custom', label: '自定', items: presets.value.filter((p) => p.region === 'custom') }
  ].filter((group) => group.items.length)
)
const activePreset = computed(() => presets.value.find((p) => p.id === selectedProvider.value))
const modelOptions = computed(() => activePreset.value?.models ?? [])
const writable = computed(() => !!settings.value?.writable)
const lockedReason = computed(
  () =>
    settings.value?.readonly_reason?.trim() ||
    '服务端已锁定模型设置（MINGYUN_MODEL_SETTINGS=off），只能由环境变量配置。'
)
const fieldDisabled = computed(() => !writable.value || saving.value || clearing.value)
const statusText = computed(() => (settings.value?.enabled ? '在线' : '离线'))
const sourceLabel = computed(() => {
  if (!settings.value) return '—'
  if (settings.value.source === 'file') return '网页配置'
  if (settings.value.source === 'env') return '环境变量'
  return '尚未接入'
})
const statusLine = computed(() => {
  if (!settings.value) return '正在读取模型配置…'
  if (!settings.value.enabled) return '排盘与卦历照常可用；解读先走离线摘要。'
  return `${settings.value.provider_name} · ${settings.value.model}`
})
const localEndpoint = computed(() =>
  /^(https?:\/\/)?(localhost|127\.0\.0\.1|\[::1\]|0\.0\.0\.0|host\.docker\.internal)([:/]|$)/i.test(
    baseURL.value.trim()
  )
)
const keyPlaceholder = computed(() => {
  if (settings.value?.has_key && settings.value.provider_id === selectedProvider.value) {
    return `已保存 ${settings.value.key_hint}，留空保持不变`
  }
  return localEndpoint.value ? '粘贴 API Key；本地端点可留空' : '粘贴 API Key'
})
const canSubmit = computed(() => !!baseURL.value.trim() && !!model.value.trim())
const testTone = computed(() => {
  if (!testResult.value) return ''
  return testResult.value.ok ? 'is-ok' : 'is-bad'
})

const fallback = computed(() => settings.value?.fallback ?? null)

watch(
  () => fallback.value?.enabled,
  (enabled) => {
    if (enabled) backupOpen.value = true
  },
  { immediate: true }
)

function onBackupToggle(event: Event) {
  backupOpen.value = (event.target as HTMLDetailsElement).open
}
const fbActivePreset = computed(() => presets.value.find((p) => p.id === fbProvider.value))
const fbModelOptions = computed(() => fbActivePreset.value?.models ?? [])
const fbCustomBase = computed(() => {
  const preset = fbActivePreset.value
  if (!preset || !preset.base_url) return true
  return !!fbBaseURL.value && fbBaseURL.value !== preset.base_url
})
const fbEndpointLocal = computed(() =>
  /^(https?:\/\/)?(localhost|127\.0\.0\.1|\[::1\]|0\.0\.0\.0|host\.docker\.internal)([:/]|$)/i.test(
    fbBaseURL.value.trim()
  )
)
const fbKeyPlaceholder = computed(() => {
  const cur = fallback.value
  if (cur?.has_key && cur.provider_id === fbProvider.value) {
    return `已保存 ${cur.key_hint}，留空保持不变`
  }
  return fbEndpointLocal.value ? '粘贴 API Key；本地端点可留空' : '粘贴 API Key'
})
const fbCanSubmit = computed(() => !!fbBaseURL.value.trim() && !!fbModel.value.trim())
const fbFieldDisabled = computed(() => !writable.value || fbSaving.value || fbClearing.value)
const fbTone = computed(() => {
  if (!fbTestResult.value) return ''
  return fbTestResult.value.ok ? 'is-ok' : 'is-bad'
})
const fbSourceLabel = computed(() => {
  const cur = fallback.value
  if (!cur?.enabled) return '未设'
  if (cur.source === 'file') return '网页配置'
  if (cur.source === 'env') return '环境变量'
  return '—'
})

// 后端地址：网页端走同源反代保持为空；APP 里必须填，否则请求会打到
// https://localhost 上。改完直接 reload，比热替换 apiURL 的缓存简单可靠。
const apiBaseInput = ref(currentAPIBase())
const apiBaseEditing = ref(!currentAPIBase())
const apiBaseError = ref('')
const apiBaseNotice = ref('')

function useSameOrigin() {
  apiBaseError.value = ''
  apiBaseNotice.value = ''
  setAPIBase('')
  apiBaseInput.value = ''
  apiBaseEditing.value = false
  window.location.reload()
}

function applyAPIBase() {
  apiBaseError.value = ''
  apiBaseNotice.value = ''
  try {
    setAPIBase(apiBaseInput.value)
  } catch (e) {
    apiBaseError.value = e instanceof Error ? e.message : '地址不合法'
    return
  }
  apiBaseInput.value = currentAPIBase()
  apiBaseEditing.value = !apiBaseInput.value
  // 地址变了之后已有的 AI 配置、卦历都得按新后端重新拉一遍，直接刷新最稳。
  window.location.reload()
}

function applySettings(next: AISettingsView) {
  settings.value = next
  selectedProvider.value = next.provider_id || ''
  baseURL.value = next.base_url || ''
  model.value = next.model || ''
  temperature.value = next.temperature ?? 0.5
  maxTokens.value = next.max_tokens ?? 1200
  apiKey.value = ''
  customBase.value = next.provider_id === 'custom'
  const preset = next.presets.find((p) => p.id === next.provider_id)
  customBase.value = !preset || (!!next.base_url && next.base_url !== preset.base_url)
  showBase.value = customBase.value
  testResult.value = null
  savedNotice.value = ''
  error.value = ''
  localError.value = ''
  applyFallback(next)
}

function applyFallback(next: AISettingsView) {
  const cur = next.fallback
  fbProvider.value = cur?.provider_id || ''
  fbBaseURL.value = cur?.base_url || ''
  fbModel.value = cur?.model || ''
  fbKey.value = ''
  fbShowBase.value = false
  fbTestResult.value = null
  fbNotice.value = ''
  fbError.value = ''
  fbConfirming.value = false
}

function selectFallbackProvider(preset: AIProviderPreset) {
  if (fbProvider.value === preset.id) return
  fbProvider.value = preset.id
  fbBaseURL.value = preset.base_url
  fbModel.value = preset.default_model || ''
  fbKey.value = ''
  fbShowBase.value = !preset.base_url
  fbTestResult.value = null
  fbError.value = ''
}

function buildFallbackInput(): AISettingsInput {
  const input: AISettingsInput = {
    provider_id: fbProvider.value,
    base_url: fbBaseURL.value.trim(),
    model: fbModel.value.trim()
  }
  const key = fbKey.value.trim()
  if (key) input.api_key = key
  return input
}

async function saveFallback() {
  if (!fbCanSubmit.value) {
    fbError.value = '备用线路要先选服务商，并填写模型名。'
    return
  }
  fbSaving.value = true
  fbError.value = ''
  try {
    const next = await saveAIFallback(buildFallbackInput())
    applySettings(next)
    fbNotice.value = `备炉已立：${next.fallback.provider_name} · ${next.fallback.model}。主线路 429 / 超时 / 5xx 时自动改走这条。`
    emit('updated', next)
  } catch (e) {
    fbError.value = e instanceof Error ? e.message : '备用线路保存失败'
  } finally {
    fbSaving.value = false
  }
}

async function testFallback() {
  if (!fbCanSubmit.value) {
    fbError.value = '备用线路要先选服务商，并填写模型名。'
    return
  }
  fbTesting.value = true
  fbError.value = ''
  fbNotice.value = ''
  fbTestResult.value = null
  try {
    fbTestResult.value = await testAIFallback(buildFallbackInput())
  } catch (e) {
    fbError.value = e instanceof Error ? e.message : '备用线路测试失败'
  } finally {
    fbTesting.value = false
  }
}

async function removeFallback() {
  if (!fbConfirming.value) {
    fbConfirming.value = true
    return
  }
  fbClearing.value = true
  fbError.value = ''
  try {
    const next = await clearAIFallback()
    applySettings(next)
    fbNotice.value = '备炉已撤，主线路故障时不再自动切换。'
    emit('updated', next)
    fbConfirming.value = false
  } catch (e) {
    fbError.value = e instanceof Error ? e.message : '移除备用线路失败'
  } finally {
    fbClearing.value = false
  }
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const next = await fetchAISettings()
    applySettings(next)
    emit('updated', next)
  } catch (e) {
    error.value = e instanceof Error ? e.message : '读取模型配置失败'
  } finally {
    loading.value = false
  }
}

function selectProvider(preset: AIProviderPreset) {
  const changed = selectedProvider.value !== preset.id
  if (!changed) return
  selectedProvider.value = preset.id
  customBase.value = !preset.base_url
  showBase.value = !preset.base_url
  baseURL.value = preset.base_url
  model.value = preset.default_model || ''
  apiKey.value = ''
  testResult.value = null
  localError.value = ''
}

function buildInput(): AISettingsInput {
  const input: AISettingsInput = {
    provider_id: selectedProvider.value,
    base_url: baseURL.value.trim(),
    model: model.value.trim(),
    temperature: temperature.value,
    max_tokens: maxTokens.value
  }
  const key = apiKey.value.trim()
  if (key) input.api_key = key
  return input
}

async function save() {
  if (!canSubmit.value) {
    localError.value = '先选服务商，并填写模型名。'
    return
  }
  saving.value = true
  localError.value = ''
  try {
    const next = await saveAISettings(buildInput())
    applySettings(next)
    savedNotice.value = `已封存：${next.provider_name} · ${next.model}。解读立即走这炉火。`
    emit('updated', next)
  } catch (e) {
    localError.value = e instanceof Error ? e.message : '保存失败'
  } finally {
    saving.value = false
  }
}

async function test() {
  if (!canSubmit.value) {
    localError.value = '先选服务商，并填写模型名。'
    return
  }
  testing.value = true
  localError.value = ''
  savedNotice.value = ''
  testResult.value = null
  try {
    testResult.value = await testAISettings(buildInput())
  } catch (e) {
    localError.value = e instanceof Error ? e.message : '测试失败'
  } finally {
    testing.value = false
  }
}

async function removeConfig() {
  if (!confirmingClear.value) {
    confirmingClear.value = true
    return
  }
  clearing.value = true
  localError.value = ''
  try {
    const next = await clearAISettings()
    applySettings(next)
    emit('updated', next)
    confirmingClear.value = false
  } catch (e) {
    localError.value = e instanceof Error ? e.message : '撤去失败'
  } finally {
    clearing.value = false
  }
}

watch([baseURL, model, apiKey], () => {
  testResult.value = null
})

watch([fbBaseURL, fbModel, fbKey], () => {
  fbTestResult.value = null
})

onMounted(() => {
  if (props.initial) applySettings(props.initial)
  else void load()
})
</script>

<template>
  <section class="scene-view settings-view">
    <header class="settings-head">
      <button class="settings-back" type="button" @click="$emit('home')">← 案头</button>
      <div class="settings-head-main">
        <h1>模型接入</h1>
        <p>配置解读与追问所用的 AI 模型；Key 只保存在本机服务端，保存后不再回显。</p>
      </div>
      <div class="settings-status" :class="{ 'is-online': settings?.enabled }">
        <i></i>
        <b>{{ statusText }}</b>
        <small>{{ sourceLabel }}</small>
      </div>
    </header>

    <div class="scene-body settings-body">
      <p v-if="error" class="settings-error">{{ error }}</p>

      <section class="settings-section settings-endpoint-card">
        <header class="settings-section-head">
          <h2>后端地址</h2>
          <p>网页版走同源反代，留空即可；装成 APP 后必须填服务端地址，否则连不上。</p>
        </header>
        <div class="settings-form">
          <label class="settings-field">
            <span>服务端根地址 <em>App 必填，网页版留空</em></span>
            <input
              v-if="apiBaseEditing"
              v-model="apiBaseInput"
              placeholder="https://api.example.com"
              autocomplete="off"
              autocapitalize="off"
              spellcheck="false"
            />
            <code v-else>{{ apiBaseInput || '同源（当前页面所在域名）' }}</code>
          </label>
          <div class="settings-actions">
            <button
              v-if="!apiBaseEditing"
              type="button"
              class="settings-btn settings-btn--test"
              @click="apiBaseEditing = true"
            >
              改
            </button>
            <button
              v-if="apiBaseEditing"
              type="button"
              class="settings-btn settings-btn--save"
              @click="applyAPIBase"
            >
              保存并重连
            </button>
            <button
              v-if="apiBaseEditing && apiBaseInput"
              type="button"
              class="settings-btn settings-btn--ghost"
              @click="useSameOrigin"
            >
              改回同源
            </button>
          </div>
          <p v-if="apiBaseError" class="settings-error-line">{{ apiBaseError }}</p>
          <p v-if="apiBaseNotice" class="settings-saved">{{ apiBaseNotice }}</p>
        </div>
      </section>

      <section v-if="settings" class="settings-current">
        <div class="settings-current-copy">
          <span class="settings-kicker">当前模型</span>
          <h2>{{ settings.enabled ? settings.provider_name : '尚未接入模型' }}</h2>
          <p>{{ statusLine }}</p>
          <p v-if="settings.enabled" class="settings-endpoint-line">{{ settings.base_url }}</p>
        </div>
        <dl class="settings-current-facts">
          <div><dt>来源</dt><dd>{{ sourceLabel }}</dd></div>
          <div><dt>Key</dt><dd>{{ settings.has_key ? settings.key_hint : '未保存' }}<em v-if="settings.key_encrypted" class="settings-key-flag">AES-GCM</em></dd></div>
          <div><dt>温度</dt><dd>{{ settings.temperature }}</dd></div>
          <div><dt>基础输出上限</dt><dd>{{ settings.max_tokens }}</dd></div>
        </dl>
      </section>

      <p v-if="loading" class="settings-loading">正在读取模型配置…</p>

      <template v-if="settings">
        <section class="settings-section">
          <header class="settings-section-head">
            <h2>服务商</h2>
            <p>选中后自动填好接口地址；模型名可以自由修改。</p>
          </header>
          <div v-for="group in groups" :key="group.key" class="provider-group">
            <h3>{{ group.label }}</h3>
            <div class="provider-grid">
              <button
                v-for="preset in group.items"
                :key="preset.id"
                type="button"
                class="provider-card"
                :class="{ 'is-active': selectedProvider === preset.id }"
                :disabled="!writable || saving"
                @click="selectProvider(preset)"
              >
                <b>{{ preset.name }}</b>
                <small>{{ preset.note || preset.id }}</small>
                <em v-if="preset.default_model">{{ preset.default_model }}</em>
              </button>
            </div>
          </div>
        </section>

        <section class="settings-section">
          <header class="settings-section-head">
            <h2>Key 与模型名</h2>
            <p>Key 只提交给本机服务端，保存后不再回显。</p>
          </header>
          <div class="settings-form settings-form--split">
            <label class="settings-field">
              <span>
                API Key
                <em v-if="settings.has_key && settings.provider_id === selectedProvider">已存 {{ settings.key_hint }}</em>
                <em v-else-if="settings.has_key">换服务商后不沿用旧 Key</em>
              </span>
              <input
                v-model="apiKey"
                type="password"
                autocomplete="new-password"
                :placeholder="keyPlaceholder"
                :disabled="fieldDisabled"
              />
            </label>

            <label class="settings-field">
              <span>模型名 <em>按服务商控制台填写</em></span>
              <input
                v-model="model"
                list="mingyun-model-options"
                placeholder="例如 deepseek-chat / qwen-plus / glm-5.3"
                :disabled="fieldDisabled"
              />
              <datalist id="mingyun-model-options">
                <option v-for="name in modelOptions" :key="name" :value="name" />
              </datalist>
            </label>

            <div class="settings-endpoint">
              <span>接口地址</span>
              <input
                v-if="customBase || showBase"
                v-model="baseURL"
                placeholder="https://api.example.com/v1"
                :disabled="fieldDisabled"
              />
              <code v-else>{{ baseURL || '—' }}</code>
              <button
                v-if="!customBase"
                type="button"
                class="text-btn"
                :disabled="fieldDisabled"
                @click="showBase = !showBase"
              >
                {{ showBase ? '收起' : '改' }}
              </button>
            </div>

            <button
              type="button"
              class="settings-more"
              :disabled="fieldDisabled"
              @click="showAdvanced = !showAdvanced"
            >
              {{ showAdvanced ? '收起高级参数' : '高级参数' }}
            </button>
            <div v-if="showAdvanced" class="settings-advanced">
              <label class="settings-field settings-field--short">
                <span>温度</span>
                <input v-model.number="temperature" type="number" min="0" max="2" step="0.1" :disabled="fieldDisabled" />
              </label>
              <label class="settings-field settings-field--short">
                <span>基础输出上限</span>
                <input v-model.number="maxTokens" type="number" min="200" max="8192" step="100" :disabled="fieldDisabled" />
              </label>
              <p class="settings-field-note">实际解读按术数抬到 3200–4800 tokens，追问 3600；这里只设基础请求值。</p>
            </div>

            <p v-if="!writable" class="settings-locked" :class="{ 'settings-locked--fault': settings?.readonly_reason }">
              {{ lockedReason }}
            </p>
            <p v-if="localError" class="settings-error-line">{{ localError }}</p>

            <div class="settings-actions">
              <button class="settings-btn settings-btn--test" type="button" :disabled="testing || !canSubmit" @click="test">
                {{ testing ? '测试中…' : '测试连接' }}
              </button>
              <button class="settings-btn settings-btn--save" type="button" :disabled="saving || !canSubmit || !writable" @click="save">
                {{ saving ? '保存中…' : '保存并启用' }}
              </button>
            </div>

            <div v-if="testResult" class="settings-test" :class="testTone">
              <b>{{ testResult.ok ? '接通' : '未通' }}</b>
              <span>{{ testResult.message }} · {{ testResult.latency_ms }}ms</span>
              <p v-if="testResult.preview">“{{ testResult.preview }}”</p>
            </div>
            <p v-if="savedNotice" class="settings-saved">{{ savedNotice }}</p>
          </div>
        </section>

        <section class="settings-section settings-backup">
          <header class="settings-section-head">
            <h2>备用线路</h2>
            <p>主线路返回 429、请求超时或 5xx 时，自动改走这一条，解读不中断；鉴权失败与请求本身有误不切换，只切一次。</p>
          </header>

          <div v-if="fallback?.enabled" class="settings-backup-current">
            <div>
              <b>{{ fallback.provider_name }} · {{ fallback.model }}</b>
              <small>{{ fallback.base_url }}</small>
            </div>
            <em>{{ fbSourceLabel }}</em>
            <em v-if="fallback.has_key">{{ fallback.key_hint }}<i v-if="fallback.key_encrypted" class="settings-key-flag">AES-GCM</i></em>
          </div>
          <p v-else class="settings-backup-empty">尚未设备用线路。主线路出问题时，页面上会直接报错，不会自动改走别家。</p>

          <details class="settings-backup-details" :open="backupOpen" @toggle="onBackupToggle">
            <summary>{{ fallback?.enabled ? '调整备用线路' : '配置备用线路（可选）' }}</summary>
            <div class="settings-form settings-form--split">
            <div class="settings-backup-chips">
              <button
                v-for="preset in presets"
                :key="preset.id"
                type="button"
                class="settings-backup-chip"
                :class="{ 'is-active': fbProvider === preset.id }"
                :disabled="fbFieldDisabled"
                @click="selectFallbackProvider(preset)"
              >
                {{ preset.name }}
              </button>
            </div>

            <label class="settings-field">
              <span>
                API Key
                <em v-if="fallback?.has_key && fallback.provider_id === fbProvider">已存 {{ fallback.key_hint }}</em>
                <em v-else-if="fallback?.has_key">换服务商后不沿用旧 Key</em>
              </span>
              <input
                v-model="fbKey"
                type="password"
                autocomplete="new-password"
                :placeholder="fbKeyPlaceholder"
                :disabled="fbFieldDisabled"
              />
            </label>

            <label class="settings-field">
              <span>模型名 <em>备用线路的模型可以比主线路更稳、更便宜</em></span>
              <input
                v-model="fbModel"
                list="mingyun-fallback-model-options"
                placeholder="例如 deepseek-chat / qwen-plus"
                :disabled="fbFieldDisabled"
              />
              <datalist id="mingyun-fallback-model-options">
                <option v-for="name in fbModelOptions" :key="name" :value="name" />
              </datalist>
            </label>

            <div class="settings-endpoint">
              <span>接口地址</span>
              <input
                v-if="fbCustomBase || fbShowBase"
                v-model="fbBaseURL"
                placeholder="https://api.example.com/v1"
                :disabled="fbFieldDisabled"
              />
              <code v-else>{{ fbBaseURL || '—' }}</code>
              <button
                v-if="!fbCustomBase"
                type="button"
                class="text-btn"
                :disabled="fbFieldDisabled"
                @click="fbShowBase = !fbShowBase"
              >
                {{ fbShowBase ? '收起' : '改' }}
              </button>
            </div>

            <p v-if="!writable" class="settings-locked" :class="{ 'settings-locked--fault': settings?.readonly_reason }">
              {{ lockedReason }}
            </p>
            <p v-if="fbError" class="settings-error-line">{{ fbError }}</p>

            <div class="settings-actions">
              <button class="settings-btn settings-btn--test" type="button" :disabled="fbTesting || !fbCanSubmit" @click="testFallback">
                {{ fbTesting ? '测试中…' : '测试备用线路' }}
              </button>
              <button class="settings-btn settings-btn--save" type="button" :disabled="fbSaving || !fbCanSubmit || !writable" @click="saveFallback">
                {{ fbSaving ? '保存中…' : fallback?.enabled ? '保存备用' : '设为备用' }}
              </button>
              <button
                v-if="fallback?.source === 'file'"
                type="button"
                class="settings-btn settings-btn--ghost"
                :disabled="fbClearing || !writable"
                @click="removeFallback"
              >
                {{ fbConfirming ? '再点一次确认移除' : '移除备用线路' }}
              </button>
              <button v-if="fbConfirming" type="button" class="text-btn" @click="fbConfirming = false">取消</button>
            </div>

            <div v-if="fbTestResult" class="settings-test" :class="fbTone">
              <b>{{ fbTestResult.ok ? '接通' : '未通' }}</b>
              <span>{{ fbTestResult.message }} · {{ fbTestResult.latency_ms }}ms</span>
              <p v-if="fbTestResult.preview">“{{ fbTestResult.preview }}”</p>
            </div>
            <p v-if="fbNotice" class="settings-saved">{{ fbNotice }}</p>
            </div>
          </details>
        </section>

        <aside class="settings-note">
          <span>说明</span>
          <p>网页保存的 Key 以 AES-GCM 加密落盘（0600），环境变量 Key 不落盘；页面只显示尾号。公开部署请加 HTTPS、反代鉴权与限流。</p>
          <p>网页配置优先于 <code>MINGYUN_AI_*</code> 环境变量；撤去后回落到环境变量。备用线路同理，对应 <code>MINGYUN_AI_FALLBACK_*</code>。</p>
          <div class="settings-danger" v-if="settings.source === 'file'">
            <button type="button" :disabled="clearing || !writable" @click="removeConfig">
              {{ confirmingClear ? '再点一次确认移除' : '移除网页配置' }}
            </button>
            <button v-if="confirmingClear" type="button" class="text-btn" @click="confirmingClear = false">取消</button>
          </div>
        </aside>
      </template>

      <p v-if="!settings && !loading && !error" class="settings-loading">模型设置不可用。</p>
    </div>
  </section>
</template>

<style scoped>
.settings-view {
  padding-top: 2px;
}

.settings-head {
  display: flex;
  align-items: flex-start;
  gap: 14px;
  padding: 12px 0 14px;
  border-bottom: 1px solid var(--line);
}

.settings-back {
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

.settings-back:hover {
  color: var(--cinnabar);
}

.settings-head-main {
  flex: 1;
  min-width: 0;
}

.settings-head h1 {
  margin: 0;
  font-family: inherit;
  font-size: 20px;
  font-weight: 600;
  letter-spacing: 0;
  line-height: 1.3;
}

.settings-head p {
  margin: 4px 0 0;
  font-size: 13px;
  line-height: 1.7;
  color: var(--ink-2);
}

.settings-head .settings-status {
  flex: none;
  margin-top: 4px;
}

.settings-view .settings-body {
  padding-bottom: 48px;
}

.settings-view .settings-section {
  margin-top: 26px;
  padding-top: 16px;
  border-top: 1px solid var(--line);
}

.settings-view .settings-section-head {
  display: block;
  margin-bottom: 12px;
}

.settings-view .settings-section-head h2 {
  margin: 0;
  font-family: inherit;
  font-size: 15px;
  font-weight: 600;
  letter-spacing: 0;
  color: var(--ink);
}

.settings-view .settings-section-head p {
  margin: 4px 0 0;
  font-size: 12.5px;
  line-height: 1.7;
  color: var(--mute-text);
}

.settings-view .settings-current {
  grid-template-columns: minmax(0, 1fr) auto;
  margin-top: 16px;
  gap: 16px;
  padding: 14px 16px;
  border: 1px solid var(--line);
  border-radius: 4px;
  box-shadow: none;
}

.settings-view .settings-current::after {
  display: none;
}

.settings-view .settings-kicker {
  font-size: 11px;
  letter-spacing: 0;
  color: var(--mute-text);
}

.settings-view .settings-current-copy h2 {
  margin: 2px 0 4px;
  font-family: inherit;
  font-size: 17px;
  font-weight: 600;
  letter-spacing: 0;
}

.settings-view .settings-current-facts {
  gap: 8px 18px;
  padding-left: 16px;
}

.settings-view .settings-current-facts dt {
  letter-spacing: 0;
}

.settings-view .settings-current-facts dd {
  font-family: inherit;
  font-size: 12.5px;
}

.settings-view .provider-group h3::before {
  display: none;
}

.settings-view .provider-card.is-active {
  outline: 1px solid var(--cinnabar);
  box-shadow: none;
}

.settings-view .settings-btn--save {
  box-shadow: none;
}

.settings-view .settings-btn--save:hover:not(:disabled) {
  box-shadow: none;
  transform: none;
}

.settings-view .settings-backup-seal {
  display: none;
}

.settings-view .settings-note {
  margin-top: 26px;
  padding: 14px 16px;
  border: 1px solid var(--line);
  border-radius: 4px;
  background: var(--paper);
}

.settings-view .settings-note > span {
  color: var(--ink-2);
  letter-spacing: 0;
  font-size: 12px;
  font-weight: 600;
}

.settings-view .settings-note > p {
  margin: 6px 0 0;
  font-size: 12.5px;
  line-height: 1.7;
  color: var(--ink-2);
}

@media (max-width: 760px) {
  .settings-head {
    flex-wrap: wrap;
  }

  .settings-head .settings-status {
    margin-top: 0;
  }

  .settings-view .settings-current {
    grid-template-columns: minmax(0, 1fr);
  }

  .settings-view .settings-current-facts {
    padding-left: 0;
    border-left: 0;
  }
}
</style>
