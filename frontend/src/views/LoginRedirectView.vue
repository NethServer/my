<script setup lang="ts">
import { useHandleSignInCallback } from '@logto/vue'
import router from '@/router'
import { NeLink, NeSpinner } from '@nethesis/vue-components'
import { until } from '@vueuse/core'
import { ref } from 'vue'
import { useLoginStore } from '@/stores/login'
import { SIGN_IN_SPLASH_MAX_MS, useSignInSplashStore } from '@/stores/signInSplash'

const loginStore = useLoginStore()

// The product logo covers this page until the sign-in completes: the redirect
// below has run and the session token of the API has arrived, so the first page
// opens with its data rather than its skeletons
let signInCompleted: () => void = () => {}
useSignInSplashStore().showUntil(
  new Promise<void>((resolve) => {
    signInCompleted = resolve
  }),
)

useHandleSignInCallback(async () => {
  // Resume the deep link that triggered the login (saved by the router
  // guard), or fall back to the home page. Single consumer: restoring it
  // anywhere else would race with this push and land on the dashboard.
  const pathRequested = localStorage.getItem('pathRequested')
  if (pathRequested) {
    localStorage.removeItem('pathRequested')
    await router.push(JSON.parse(pathRequested))
  } else {
    await router.push('/')
  }
  await until(() => loginStore.jwtToken).toBeTruthy()
  signInCompleted()
})

const isRedirectMessageShown = ref(false)

setTimeout(() => {
  isRedirectMessageShown.value = true
}, SIGN_IN_SPLASH_MAX_MS)

const goToDashboard = () => {
  router.push({ name: 'dashboard' })
}
</script>

<template>
  <div class="flex flex-col items-start gap-6">
    <NeSpinner size="12" color="white" />
    <i18n-t
      v-if="isRedirectMessageShown"
      keypath="login.manual_redirect_to_dashboard"
      tag="p"
      scope="global"
    >
      <template #clickHereLink>
        <NeLink @click="goToDashboard">
          {{ $t('login.click_here') }}
        </NeLink>
      </template>
    </i18n-t>
  </div>
</template>

<style scoped></style>
