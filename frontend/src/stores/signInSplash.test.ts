//  Copyright (C) 2026 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { SIGN_IN_SPLASH_MAX_MS, SIGN_IN_SPLASH_MIN_MS, useSignInSplashStore } from './signInSplash'

const deferred = () => {
  let resolve: () => void = () => {}
  let reject: (error: Error) => void = () => {}
  const promise = new Promise<void>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

describe('sign-in splash', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('shows at once and stays for the animation when the app is ready earlier', async () => {
    const store = useSignInSplashStore()
    const done = store.showUntil(Promise.resolve())
    expect(store.visible).toBe(true)

    await vi.advanceTimersByTimeAsync(SIGN_IN_SPLASH_MIN_MS - 1)
    expect(store.visible).toBe(true)

    await vi.advanceTimersByTimeAsync(1)
    await done
    expect(store.visible).toBe(false)
  })

  it('stays until the app is ready', async () => {
    const store = useSignInSplashStore()
    const ready = deferred()
    const done = store.showUntil(ready.promise)

    await vi.advanceTimersByTimeAsync(SIGN_IN_SPLASH_MIN_MS + 500)
    expect(store.visible).toBe(true)

    ready.resolve()
    await done
    expect(store.visible).toBe(false)
  })

  it('never hides the manual link of the redirect page', async () => {
    const store = useSignInSplashStore()
    const done = store.showUntil(new Promise(() => {}))

    await vi.advanceTimersByTimeAsync(SIGN_IN_SPLASH_MAX_MS - 1)
    expect(store.visible).toBe(true)

    await vi.advanceTimersByTimeAsync(1)
    await done
    expect(store.visible).toBe(false)
  })

  it('hides after the animation when the sign-in fails', async () => {
    const store = useSignInSplashStore()
    const ready = deferred()
    const done = store.showUntil(ready.promise)

    ready.reject(new Error('exchange failed'))
    await vi.advanceTimersByTimeAsync(SIGN_IN_SPLASH_MIN_MS)
    await done
    expect(store.visible).toBe(false)
  })
})
