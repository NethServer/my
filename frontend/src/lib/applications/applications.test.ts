//  Copyright (C) 2026 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import {
  getCertificationIssue,
  getQueryStringParams,
  getQueryStringParamsForExport,
} from './applications'
import { expect, it, describe } from 'vitest'

const parse = (queryString: string) => new URLSearchParams(queryString)

describe('applications Managed by filter', () => {
  it('sends it next to the assigned company on the list and on the export', () => {
    const list = parse(
      getQueryStringParams(1, 50, '', [], [], [], ['no_org'], 'display_name', false, [
        'eeex9cffzsd7',
      ]),
    )
    const exported = parse(
      getQueryStringParamsForExport('csv', '', [], [], [], ['no_org'], 'display_name', false, [
        'eeex9cffzsd7',
      ]),
    )

    for (const params of [list, exported]) {
      expect(params.getAll('organization_id')).toEqual(['no_org'])
      expect(params.getAll('parent_organization_id')).toEqual(['eeex9cffzsd7'])
      expect(params.has('include_hierarchy')).toBe(false)
    }
  })

  it('omits parent_organization_id when nothing is selected', () => {
    const params = parse(getQueryStringParams(1, 50, '', [], [], [], [], 'display_name', false))

    expect(params.has('parent_organization_id')).toBe(false)
  })
})

describe('applications certification and user domain filters', () => {
  it('sends them on the list and on the export', () => {
    const list = parse(
      getQueryStringParams(
        1,
        50,
        '',
        ['nethvoice'],
        [],
        [],
        [],
        'display_name',
        false,
        [],
        'all',
        'bound',
      ),
    )
    const exported = parse(
      getQueryStringParamsForExport(
        'csv',
        '',
        ['nethvoice'],
        [],
        [],
        [],
        'display_name',
        false,
        [],
        'uncertified',
        'unbound',
      ),
    )

    expect(list.get('certification')).toBe('all')
    expect(list.get('user_domain')).toBe('bound')
    expect(exported.get('certification')).toBe('uncertified')
    expect(exported.get('user_domain')).toBe('unbound')
  })

  it('omits them on the defaults, which the server applies', () => {
    const params = parse(getQueryStringParams(1, 50, '', [], [], [], [], 'display_name', false))

    expect(params.has('certification')).toBe(false)
    expect(params.has('user_domain')).toBe(false)
  })
})

describe('getCertificationIssue', () => {
  const app = (instance_of: string, source: string, level: number) => ({
    instance_of,
    source,
    inventory_data: { certification_level: level },
  })

  it('is undefined for certified applications', () => {
    expect(getCertificationIssue(app('nethvoice', 'ghcr.io/nethesis/nethvoice', 5))).toBeUndefined()
  })

  it('tells the official image installed from another repository', () => {
    expect(getCertificationIssue(app('nethvoice', 'ghcr.io/nethesis/nethvoice', 1))).toBe(
      'unofficial_repository',
    )
  })

  it('tells any other image, test builds under our namespace included', () => {
    expect(getCertificationIssue(app('nethvoice', 'ghcr.io/someone/nethvoice', 1))).toBe(
      'unofficial_image',
    )
    expect(getCertificationIssue(app('nethvoice', 'ghcr.io/nethesis/ghsa-pjp3/nethvoice', 1))).toBe(
      'unofficial_image',
    )
  })

  it('is undefined for applications of other products', () => {
    expect(getCertificationIssue(app('collabora', 'ghcr.io/someone/collabora', 1))).toBeUndefined()
  })
})
