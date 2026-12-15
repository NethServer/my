//  Copyright (C) 2026 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import { onBeforeUnmount, ref, watch, type Ref } from 'vue'

// the --duration-loading-delay of main.css, which a timer cannot read
const LOADING_DELAY_MS = 500

// Whether to show that data on screen is updating: only after the delay, so a
// quick refresh shows nothing, and then for at least the delay, so it does
// not flash
export function useUpdatingIndicator(updating: () => boolean): Ref<boolean> {
  const isShown = ref(false)
  let shownAt = 0
  let timer: ReturnType<typeof setTimeout> | undefined

  function clearTimer() {
    clearTimeout(timer)
    timer = undefined
  }

  watch(
    updating,
    (isUpdating) => {
      clearTimer()
      if (isUpdating) {
        if (!isShown.value) {
          timer = setTimeout(() => {
            isShown.value = true
            shownAt = Date.now()
          }, LOADING_DELAY_MS)
        }
      } else if (isShown.value) {
        const remaining = LOADING_DELAY_MS - (Date.now() - shownAt)
        timer = setTimeout(
          () => {
            isShown.value = false
          },
          Math.max(0, remaining),
        )
      }
    },
    { immediate: true },
  )

  onBeforeUnmount(clearTimer)

  return isShown
}
