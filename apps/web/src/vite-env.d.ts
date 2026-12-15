/// <reference types="vite/client" />

declare module '*.vue' {
  import type { DefineComponent } from 'vue'
  const component: DefineComponent<{}, {}, any>
  export default component
}

interface ImportMetaEnv {
  /**
   * 接口根地址，例如 https://api.example.com。
   *
   * 网页端留空（走 Nginx 同源反代）；APP 版可以在这里写死一个默认值，
   * 但更推荐装好之后在「设置 · 后端地址」里填，存在 localStorage 里、
   * 优先级高于这里的构建期值——因为 APP 装到手机上没法重新编译。
   */
  readonly VITE_API_BASE?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}

/** Capacitor 注入的全局标记，只在原生套壳里存在。 */
interface Window {
  Capacitor?: {
    isNativePlatform?: () => boolean
    getPlatform?: () => string
  }
}
