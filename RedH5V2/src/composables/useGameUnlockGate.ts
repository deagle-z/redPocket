import { fetchAndroidApkUrl, isRunningInApp } from '@/utils/appDownload'

/**
 * App/APK gate for launching games.
 *
 * Unlock conditions:
 * 1. Running inside the packaged Android APK WebView / installed App shell.
 * 2. Otherwise preloads the configured APK URL and shows the download modal.
 */
export function useGameUnlockGate() {
  const unlockOpen = ref(false)
  const checking = ref(false)

  async function ensureUnlocked(): Promise<boolean> {
    if (isRunningInApp()) return true

    void fetchAndroidApkUrl()
    unlockOpen.value = true
    return false
  }

  function closeUnlock() {
    unlockOpen.value = false
  }

  return { unlockOpen, checking, ensureUnlocked, closeUnlock }
}
