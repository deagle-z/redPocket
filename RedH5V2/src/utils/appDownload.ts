import { getAppSysConfig } from '@/api/user'

export const APP_APK_URL_CONFIG_KEY = 'app_apk_url'
export const DEFAULT_ANDROID_APK_URL = 'https://pub-93b0b439f98b49c4ba1db81844583907.r2.dev/PPMX.apk'

const IN_APP_SESSION_KEY = 'ppmx_in_app_session'

const SOCIAL_IN_APP_BROWSER_RE =
  /FBAN|FBAV|FB_IAB|FBIOS|Instagram|Messenger|Line\/|MicroMessenger|WeChat|Telegram|WhatsApp|TikTok|BytedanceWebview|Musical_ly|Twitter|Snapchat/i

const NON_APP_ANDROID_REFERRERS = [
  'android-app://com.android.chrome',
  'android-app://com.google.android.googlequicksearchbox',
  'android-app://com.facebook.',
  'android-app://com.instagram.',
  'android-app://org.telegram.',
  'android-app://com.whatsapp',
  'android-app://com.zhiliaoapp.musically',
  'android-app://com.ss.android.ugc.',
]

let cachedApkUrl = ''
let pendingApkUrlPromise: Promise<string> | null = null

export interface AppRuntimeEnv {
  userAgent?: string
  standalone?: boolean
  displayModeStandalone?: boolean
  referrer?: string
  search?: string
  hasNativeBridge?: boolean
  sessionMarkedInApp?: boolean
}

export function resetAndroidApkUrlCache() {
  cachedApkUrl = ''
  pendingApkUrlPromise = null
}

export async function fetchAndroidApkUrl(options?: { force?: boolean }): Promise<string> {
  if (!options?.force && cachedApkUrl) {
    return cachedApkUrl
  }
  if (!options?.force && pendingApkUrlPromise) {
    return pendingApkUrlPromise
  }

  pendingApkUrlPromise = getAppSysConfig(APP_APK_URL_CONFIG_KEY)
    .then((data) => {
      const value = String(data?.configValue ?? '').trim()
      if (value) {
        cachedApkUrl = value
        return value
      }
      return DEFAULT_ANDROID_APK_URL
    })
    .catch(() => DEFAULT_ANDROID_APK_URL)
    .finally(() => {
      pendingApkUrlPromise = null
    })

  return pendingApkUrlPromise
}

export async function triggerAndroidApkDownload(apkUrl?: string): Promise<string> {
  const targetUrl = String(apkUrl ?? '').trim() || (await fetchAndroidApkUrl())
  if (typeof window !== 'undefined' && targetUrl) {
    window.location.href = targetUrl
  }
  return targetUrl
}

function hasExplicitInAppQuery(search: string): boolean {
  if (!search) return false
  try {
    const params = new URLSearchParams(search)
    const inApp = (params.get('inApp') || params.get('isApp') || params.get('app') || '').trim().toLowerCase()
    if (inApp === '1' || inApp === 'true') return true
    const from = (params.get('from') || params.get('platform') || params.get('client') || '').trim().toLowerCase()
    return from === 'apk' || from === 'app' || from === 'android_app' || from === 'ios_app'
  } catch {
    return false
  }
}

function isAndroidAppReferrer(referrer: string): boolean {
  const normalized = referrer.trim().toLowerCase()
  if (!normalized.startsWith('android-app://')) return false
  return !NON_APP_ANDROID_REFERRERS.some((prefix) => normalized.startsWith(prefix))
}

function detectBrowserNativeBridge(): boolean {
  if (typeof window === 'undefined') return false
  const win = window as Window & {
    Capacitor?: { isNativePlatform?: () => boolean }
    cordova?: unknown
    flutter_inappwebview?: unknown
    Android?: unknown
    AndroidBridge?: unknown
    PPMXApp?: unknown
    webkit?: { messageHandlers?: Record<string, unknown> }
  }
  if (typeof win.Capacitor?.isNativePlatform === 'function' && win.Capacitor.isNativePlatform()) {
    return true
  }
  return Boolean(
    win.cordova
    || win.flutter_inappwebview
    || win.Android
    || win.AndroidBridge
    || win.PPMXApp
    || win.webkit?.messageHandlers?.PPMXApp,
  )
}

export function detectRunningInApp(env: AppRuntimeEnv): boolean {
  if (env.sessionMarkedInApp) return true
  if (hasExplicitInAppQuery(env.search ?? '')) return true
  if (env.hasNativeBridge) return true
  if (env.standalone || env.displayModeStandalone) return true
  if (isAndroidAppReferrer(env.referrer ?? '')) return true

  const ua = env.userAgent ?? ''
  if (!ua || SOCIAL_IN_APP_BROWSER_RE.test(ua)) {
    return false
  }

  // Standard Android WebView carries "; wv)" or "Version/x.y" alongside Android Chrome,
  // or a custom packaged app token (e.g. PPMXApp).
  if (/PPMXApp|PPMX\//i.test(ua)) {
    return true
  }
  if (/Android/i.test(ua) && (/;\s*wv\)/i.test(ua) || /\bVersion\/\d+\.\d+/i.test(ua))) {
    return true
  }

  return false
}

export function isRunningInApp(): boolean {
  if (typeof window === 'undefined' || typeof navigator === 'undefined') {
    return false
  }

  let sessionMarkedInApp = false
  try {
    sessionMarkedInApp = window.sessionStorage.getItem(IN_APP_SESSION_KEY) === '1'
  } catch {
    sessionMarkedInApp = false
  }

  const nav = navigator as Navigator & { standalone?: boolean }
  const displayModeStandalone =
    typeof window.matchMedia === 'function'
    && (window.matchMedia('(display-mode: standalone)').matches
      || window.matchMedia('(display-mode: fullscreen)').matches)

  const search = window.location?.search ?? ''
  const result = detectRunningInApp({
    userAgent: nav.userAgent ?? '',
    standalone: Boolean(nav.standalone),
    displayModeStandalone,
    referrer: typeof document !== 'undefined' ? document.referrer ?? '' : '',
    search,
    hasNativeBridge: detectBrowserNativeBridge(),
    sessionMarkedInApp,
  })

  if (result && hasExplicitInAppQuery(search)) {
    try {
      window.sessionStorage.setItem(IN_APP_SESSION_KEY, '1')
    } catch {
      // Ignore storage errors in restricted webviews.
    }
  }

  return result
}
