//  Copyright (C) 2026 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import { describe, expect, it } from 'vitest'
import { getApplicationsLinkFilters } from './applicationsLink'

describe('getApplicationsLinkFilters', () => {
  it('asks for no filter without the query of a link', () => {
    expect(getApplicationsLinkFilters({})).toBeUndefined()
    expect(
      getApplicationsLinkFilters({ certification: 'level_9', user_domain: 'x' }),
    ).toBeUndefined()
  })

  it('reads the NethVoice license link', () => {
    expect(
      getApplicationsLinkFilters({
        organization_id: 'org-1',
        organization_name: 'ACME',
        type: 'nethvoice',
        type_name: 'NethVoice',
        certification: 'all',
        user_domain: 'bound',
      }),
    ).toEqual({
      organization: { id: 'org-1', label: 'ACME' },
      parentOrganization: undefined,
      type: { id: 'nethvoice', label: 'NethVoice' },
      certifications: [],
      userDomains: ['bound'],
    })
  })

  it('reads a certification or a user domain alone', () => {
    expect(getApplicationsLinkFilters({ certification: 'all' })).toMatchObject({
      certifications: [],
      userDomains: [],
    })
    expect(getApplicationsLinkFilters({ certification: 'uncertified' })).toMatchObject({
      certifications: ['uncertified'],
    })
    expect(getApplicationsLinkFilters({ user_domain: 'unbound' })).toMatchObject({
      certifications: undefined,
      userDomains: ['unbound'],
    })
  })

  it('keeps the default level and shows every user domain when the link names neither', () => {
    expect(
      getApplicationsLinkFilters({
        parent_organization_id: 'dist-1',
        parent_organization_name: 'Distributor',
      }),
    ).toEqual({
      organization: undefined,
      parentOrganization: { id: 'dist-1', label: 'Distributor' },
      type: undefined,
      certifications: undefined,
      userDomains: [],
    })
  })

  it('ignores an id without its name', () => {
    expect(getApplicationsLinkFilters({ organization_id: 'org-1' })).toBeUndefined()
    expect(getApplicationsLinkFilters({ type: 'nethvoice', type_name: '' })).toBeUndefined()
  })
})
