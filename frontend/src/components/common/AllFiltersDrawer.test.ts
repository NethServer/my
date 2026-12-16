//  Copyright (C) 2026 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import AllFiltersDrawer from './AllFiltersDrawer.vue'

const i18n = createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false })

const mountDrawer = (props: Partial<InstanceType<typeof AllFiltersDrawer>['$props']> = {}) =>
  mount(AllFiltersDrawer, {
    props: {
      isShown: true,
      showResultsLabel: 'Show 12 applications',
      showResultsUpdatingLabel: 'Show applications',
      loading: false,
      ...props,
    },
    global: {
      plugins: [i18n],
      // the drawer itself is the library's business: its content is what matters here
      stubs: { NeSideDrawer: { template: '<div><slot /></div>' } },
    },
  })

const primaryButton = (wrapper: ReturnType<typeof mountDrawer>) => wrapper.findAll('button').at(-1)

const liveRegion = (wrapper: ReturnType<typeof mountDrawer>) => wrapper.find('[aria-live="polite"]')

beforeEach(() => {
  vi.useFakeTimers()
})

afterEach(() => {
  vi.useRealTimers()
})

describe('AllFiltersDrawer', () => {
  it('shows and announces the number of results', () => {
    const wrapper = mountDrawer()

    expect(primaryButton(wrapper)?.text()).toBe('Show 12 applications')
    expect(liveRegion(wrapper).text()).toBe('Show 12 applications')
  })

  it('keeps the live region in the page while the results load', async () => {
    const wrapper = mountDrawer()

    await wrapper.setProps({ loading: true })

    expect(liveRegion(wrapper).exists()).toBe(true)
    expect(liveRegion(wrapper).text()).toBe('')
    // a quick refresh keeps the number
    expect(primaryButton(wrapper)?.text()).toBe('Show 12 applications')
  })

  it('drops the number when the load takes long', async () => {
    const wrapper = mountDrawer()

    await wrapper.setProps({ loading: true })
    await vi.advanceTimersByTimeAsync(600)

    expect(primaryButton(wrapper)?.text()).toBe('Show applications')
  })

  it('shows the error and drops the number when the results did not load', () => {
    const wrapper = mountDrawer({
      errorTitle: 'Cannot retrieve applications',
      errorDescription: 'Network error',
    })

    expect(wrapper.text()).toContain('Cannot retrieve applications')
    expect(primaryButton(wrapper)?.text()).toBe('Show applications')
    expect(liveRegion(wrapper).text()).toBe('')
  })
})
