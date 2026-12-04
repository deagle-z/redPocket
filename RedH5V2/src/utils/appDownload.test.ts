import { beforeEach, describe, expect, it, vi } from 'vitest'
import { getAppSysConfig } from '@/api/user'
import {
  APP_APK_URL_CONFIG_KEY,
  DEFAULT_ANDROID_APK_URL,
  detectRunningInApp,
  fetchAndroidApkUrl,
  resetAndroidApkUrlCache,
} from './appDownload'

vi.mock('@/api/user', () => ({
  getAppSysConfig: vi.fn(),
}))

const mockedGetAppSysConfig = vi.mocked(getAppSysConfig)

describe('appDownload', () => {
  beforeEach(() => {
    resetAndroidApkUrlCache()
    mockedGetAppSysConfig.mockReset()
  })

  it('fetches and caches the APK URL from sys_config', async () => {
    mockedGetAppSysConfig.mockResolvedValueOnce({
      configKey: APP_APK_URL_CONFIG_KEY,
      configValue: 'https://cdn.example.com/custom.apk',
    })

    const first = await fetchAndroidApkUrl()
    const second = await fetchAndroidApkUrl()

    expect(first).toBe('https://cdn.example.com/custom.apk')
    expect(second).toBe('https://cdn.example.com/custom.apk')
    expect(mockedGetAppSysConfig).toHaveBeenCalledTimes(1)
    expect(mockedGetAppSysConfig).toHaveBeenCalledWith(APP_APK_URL_CONFIG_KEY)
  })

  it('falls back to the default APK URL when sys_config request fails or is empty', async () => {
    mockedGetAppSysConfig.mockRejectedValueOnce(new Error('network'))
    await expect(fetchAndroidApkUrl()).resolves.toBe(DEFAULT_ANDROID_APK_URL)

    mockedGetAppSysConfig.mockResolvedValueOnce({
      configKey: APP_APK_URL_CONFIG_KEY,
      configValue: '   ',
    })
    await expect(fetchAndroidApkUrl({ force: true })).resolves.toBe(DEFAULT_ANDROID_APK_URL)
  })

  it('detects packaged Android WebView, standalone app, and explicit app flags', () => {
    expect(
      detectRunningInApp({
        userAgent:
          'Mozilla/5.0 (Linux; Android 13; SM-S918B Build/TP1A; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/120.0.0.0 Mobile Safari/537.36',
      }),
    ).toBe(true)

    expect(detectRunningInApp({ standalone: true })).toBe(true)
    expect(detectRunningInApp({ displayModeStandalone: true })).toBe(true)
    expect(detectRunningInApp({ hasNativeBridge: true })).toBe(true)
    expect(detectRunningInApp({ search: '?from=apk' })).toBe(true)
    expect(detectRunningInApp({ referrer: 'android-app://com.ppmx.app' })).toBe(true)
  })

  it('blocks normal mobile browsers and social in-app browsers', () => {
    expect(
      detectRunningInApp({
        userAgent:
          'Mozilla/5.0 (Linux; Android 13; SM-S918B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Mobile Safari/537.36',
      }),
    ).toBe(false)

    expect(
      detectRunningInApp({
        userAgent:
          'Mozilla/5.0 (Linux; Android 13; SM-S918B; wv) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Mobile Safari/537.36 [FBAN/EMA;FBAV/400.0.0.0;]',
      }),
    ).toBe(false)

    expect(
      detectRunningInApp({
        userAgent:
          'Mozilla/5.0 (iPhone; CPU iPhone OS 17_4 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.4 Mobile/15E148 Safari/604.1',
      }),
    ).toBe(false)

    expect(detectRunningInApp({ referrer: 'android-app://com.android.chrome' })).toBe(false)
  })
})
