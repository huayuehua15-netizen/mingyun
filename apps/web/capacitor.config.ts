import type { CapacitorConfig } from '@capacitor/cli'

const config: CapacitorConfig = {
  appId: 'com.mingyun.app',
  appName: '命云',
  webDir: 'dist',
  android: {
    // 解读是流式的，某些 HTTP 场景下 WebView 会把 http 子资源当混合内容拦掉。
    allowMixedContent: true
  },
  server: {
    // 套壳页面的来源固定为 https://localhost，后端 CORS 白名单要放这一条：
    //   MINGYUN_CORS_ORIGINS=https://localhost
    androidScheme: 'https'
  }
}

export default config
