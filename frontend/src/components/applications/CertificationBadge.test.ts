//  Copyright (C) 2026 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import en from '@/i18n/en/translation.json'
import CertificationBadge from './CertificationBadge.vue'
import type { Application } from '@/lib/applications/applications'

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en } })

const mountBadge = (
  application: Pick<Application, 'certification' | 'certification_level'>,
  showCertified = false,
) =>
  mount(CertificationBadge, { props: { application, showCertified }, global: { plugins: [i18n] } })

// the text of the badge, and the text screen readers get in place of the tooltip
const texts = (wrapper: ReturnType<typeof mountBadge>) => ({
  badge: wrapper.find('button').text().replace(wrapper.find('.sr-only').text(), '').trim(),
  hidden: wrapper.find('.sr-only').text(),
})

describe('CertificationBadge', () => {
  it('shows nothing for a certified application in the table', () => {
    const wrapper = mountBadge({ certification: 'certified', certification_level: 5 })

    expect(wrapper.find('button').exists()).toBe(false)
  })

  it('shows the level of a certified application in the detail card', () => {
    const wrapper = mountBadge({ certification: 'certified', certification_level: 5 }, true)

    expect(texts(wrapper)).toEqual({
      badge: 'Level 5/5',
      hidden: 'Application developed, certified and supported by Nethesis',
    })
  })

  it('shows the level of a third-party application', () => {
    const wrapper = mountBadge({ certification: 'other', certification_level: 2 })

    expect(texts(wrapper)).toEqual({
      badge: 'Level 2/5',
      hidden: 'Application developed by third parties, certified by the NethServer 8 community',
    })
  })

  it('names the issue of our product, with its level for screen readers', () => {
    const wrapper = mountBadge({ certification: 'unofficial_repository', certification_level: 3 })

    expect(texts(wrapper)).toEqual({
      badge: 'Unofficial repository',
      hidden:
        'This application runs the official image, but it was installed from a repository that is not the official one. Level 3/5, Application developed by third parties, certified by Nethesis',
    })
  })

  it('says when the level is unknown', () => {
    const wrapper = mountBadge({ certification: 'other', certification_level: 0 })

    expect(texts(wrapper)).toEqual({ badge: 'Unknown level', hidden: '' })
  })
})
