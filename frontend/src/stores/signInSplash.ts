//  Copyright (C) 2026 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import { defineStore } from 'pinia'
import { ref } from 'vue'

// long enough for the logo to be written (--duration-sign-in-reveal) and read
export const SIGN_IN_SPLASH_MIN_MS = 1100
// when the redirect page offers its manual link: the splash must not hide it
export const SIGN_IN_SPLASH_MAX_MS = 3000

const wait = (ms: number) => new Promise<void>((resolve) => setTimeout(resolve, ms))

/**
 * The product logo shown over the page after signing in, while the sign-in
 * completes: it stays for at least the time of its animation, until the app is
 * ready, and never longer than the redirect page takes to offer a manual link.
 */
export const useSignInSplashStore = defineStore('signInSplash', () => {
  const visible = ref(false)

  const showUntil = async (ready: Promise<unknown>) => {
    visible.value = true
    try {
      await Promise.race([
        Promise.all([ready.catch(() => undefined), wait(SIGN_IN_SPLASH_MIN_MS)]),
        wait(SIGN_IN_SPLASH_MAX_MS),
      ])
    } finally {
      visible.value = false
    }
  }

  return { visible, showUntil }
})
