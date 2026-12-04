//  Copyright (C) 2025 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import { useLoginStore } from '@/stores/login'
import axios, { type InternalAxiosRequestConfig } from 'axios'
import { API_URL } from './config'
import { getBackendErrorMessage, isValidationErrorCode } from './validation'
import { useNotificationsStore } from '@/stores/notifications'
import router from '@/router'

const AUTH_EXCHANGE_URL = `${API_URL}/auth/exchange`
const AUTH_REFRESH_URL = `${API_URL}/auth/refresh`

// marks a request already replayed once after a token refresh, so a second 401
// gives up instead of looping, and records the session identity it was sent
// under (loginStore.sessionEpoch)
type RetriableRequestConfig = InternalAxiosRequestConfig & {
  retriedAfterRefresh?: boolean
  retriedWithCurrentToken?: boolean
  sessionEpoch?: number
}

// requests whose Bearer token is the backend JWT: our API only, excluding the
// endpoints that mint the JWT itself. Calls to other hosts (e.g. a third-party
// app's info_url, which carries the Logto ID token) must keep the
// Authorization header the caller built.
const carriesBackendJwt = (config: InternalAxiosRequestConfig): boolean => {
  const url = config.url ?? ''
  return (
    Boolean(config.headers?.Authorization) &&
    url.startsWith(API_URL) &&
    url !== AUTH_EXCHANGE_URL &&
    url !== AUTH_REFRESH_URL
  )
}

export const configureAxios = () => {
  const loginStore = useLoginStore()
  const notificationsStore = useNotificationsStore()
  axios.defaults.headers.post['Content-Type'] = 'application/json'

  // request interceptor
  axios.interceptors.request.use(
    async function (config: RetriableRequestConfig) {
      if (carriesBackendJwt(config)) {
        if (loginStore.shouldRefreshToken()) {
          // the access token is short-lived: sending the request with a stale
          // one would 401
          await loginStore.doRefreshToken()
        } else {
          // a rotation started elsewhere (visibility change, a parallel
          // request) may be replacing the token right now: wait it out
          await loginStore.pendingRefresh()
        }

        // the Authorization header was built by the caller: swap in the
        // current token so the request never leaves with a stale one
        if (loginStore.jwtToken) {
          config.headers.Authorization = `Bearer ${loginStore.jwtToken}`
        }
        config.sessionEpoch ??= loginStore.sessionEpoch
      }
      return config
    },
    function (error) {
      return Promise.reject(error)
    },
  )

  // response interceptor
  axios.interceptors.response.use(
    function (response) {
      return response
    },
    async function (error) {
      console.error('[interceptor]', error)

      // a binary download (responseType blob) carries its error body as a
      // Blob: read it back as JSON so the checks below and the caller see the
      // code and message the backend sent
      if (error.response?.data instanceof Blob && error.response.data.type.includes('json')) {
        try {
          error.response.data = JSON.parse(await error.response.data.text())
        } catch {
          // not JSON after all: leave the body as it is
        }
      }

      // the forms show error.message, which axios leaves as "Request failed
      // with status code N" or "Network Error": give them a text the user can
      // read instead (see getBackendErrorMessage)
      if (error.response?.data?.message) {
        console.error('[interceptor]', error.response.data.message)
      }
      error.message = getBackendErrorMessage(error)

      const config = error.config as RetriableRequestConfig | undefined

      // A 401 on the refresh endpoint means the custom refresh chain is dead;
      // doRefreshToken handles it (it falls back to a silent Logto re-exchange),
      // so don't log out or toast here — that would pre-empt the self-heal.
      if (config?.url === AUTH_REFRESH_URL) {
        return Promise.reject(error)
      }

      // TEMP PR #282, remove before merging: no toast for alerts and backups
      // of a system, whose services the QA previews lack
      if (/\/systems\/[^/]+\/(alerts|backups)/.test(config?.url ?? '')) {
        return Promise.reject(error)
      }

      if (error.response?.status == 401) {
        const url = config?.url ?? ''

        // a third-party endpoint rejecting its own credential says nothing
        // about our session
        if (!url.startsWith(API_URL)) {
          return Promise.reject(error)
        }

        // the Logto access token got rejected at exchange time: only a fresh
        // sign-in can mint a new one (silent while the Logto session is alive)
        if (url === AUTH_EXCHANGE_URL) {
          loginStore.forceReauth()
          return Promise.reject(error)
        }

        // a request sent before an impersonation started or ended was meant
        // for the identity of that time: replaying it, or refreshing the token
        // for it, would run it as someone else (an impersonator's own account
        // after the exit). Give it up, and leave the session alone.
        if (config?.sessionEpoch !== undefined && config.sessionEpoch !== loginStore.sessionEpoch) {
          return Promise.reject(error)
        }

        // a request sent with a token that has been replaced since within the
        // same identity (an extended impersonation, a refresh) was refused for
        // that old token only: replay it once with the current one
        const sentToken = String(config?.headers?.Authorization ?? '').replace(/^Bearer /, '')
        if (
          config &&
          !config.retriedWithCurrentToken &&
          loginStore.jwtToken &&
          sentToken &&
          sentToken !== loginStore.jwtToken
        ) {
          config.retriedWithCurrentToken = true
          config.headers.Authorization = `Bearer ${loginStore.jwtToken}`
          return axios(config)
        }

        // a 401 can be transient (a request that raced a token rotation, a
        // token that expired in flight): refresh once and replay the request
        // before giving up on the session
        if (config && !config.retriedAfterRefresh) {
          config.retriedAfterRefresh = true
          const refreshed = await loginStore.doRefreshToken()
          if (refreshed && loginStore.jwtToken) {
            config.headers.Authorization = `Bearer ${loginStore.jwtToken}`
            return axios(config)
          }
        }

        // the session is beyond repair: re-enter the sign-in flow; the Logto
        // SSO session stays alive so the redirect is silent whenever possible
        console.warn('[interceptor]', 'Unrecoverable 401, re-authenticating')
        loginStore.forceReauth()
      } else if (error.response?.status == 403) {
        if (error.response?.data?.data?.reason === 'impersonation_active') {
          return Promise.reject(error)
        }

        // A refused read means the page itself is off limits. A refused save
        // must not navigate away: the form would close and lose what the user
        // typed, so stay and let the form show why.
        const method = config?.method?.toLowerCase() ?? 'get'
        if (method === 'get' || method === 'head') {
          router.push({ name: 'forbidden' })
        } else {
          notificationsStore.createNotificationFromAxiosError(error)
        }
      } else if (!isValidationErrorCode(error.response?.data?.code)) {
        // show error notification if it's not a validation error
        notificationsStore.createNotificationFromAxiosError(error)
      }

      return Promise.reject(error)
    },
  )
}
