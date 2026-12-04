<!--
  Copyright (C) 2026 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import { computed } from 'vue'
import LogoLight from '@/assets/logo_light.svg'
import LogoDark from '@/assets/logo_dark.svg'
import { PRODUCT_NAME } from '@/lib/config'
import { useSignInSplashStore } from '@/stores/signInSplash'
import { useThemeStore } from '@/stores/theme'

const splashStore = useSignInSplashStore()
const themeStore = useThemeStore()

const logo = computed(() => (themeStore.isLight ? LogoLight : LogoDark))
</script>

<template>
  <!-- over the whole app, so the page completing the sign-in stays hidden -->
  <Transition
    leave-active-class="transition-opacity duration-(--duration-large-leave) ease-out"
    leave-to-class="opacity-0"
  >
    <div
      v-if="splashStore.visible"
      class="elevation-0 fixed inset-0 z-100 flex items-center justify-center px-4"
      aria-busy="true"
      data-testid="sign-in-splash"
    >
      <img
        :src="logo"
        :alt="$t('shell.product_logo', { product: PRODUCT_NAME })"
        class="sign-in-splash-logo w-90 max-w-full"
      />
    </div>
  </Transition>
</template>

<style scoped>
/* the logo is written from left to right */
.sign-in-splash-logo {
  clip-path: inset(0 100% 0 0);
  animation: sign-in-splash-reveal var(--duration-sign-in-reveal) ease-in-out forwards;
}

@keyframes sign-in-splash-reveal {
  to {
    clip-path: inset(0);
  }
}

@media (prefers-reduced-motion: reduce) {
  .sign-in-splash-logo {
    clip-path: none;
    animation: none;
  }
}
</style>
