//  Copyright (C) 2026 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import {
  getCertificationIssue,
  getCertificationLevel,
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
        ['certified', 'uncertified'],
        ['bound'],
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
        ['uncertified'],
        ['unbound'],
      ),
    )

    expect(list.getAll('certification')).toEqual(['certified', 'uncertified'])
    expect(list.get('user_domain')).toBe('bound')
    expect(exported.getAll('certification')).toEqual(['uncertified'])
    expect(exported.get('user_domain')).toBe('unbound')
  })

  it('omits them on the defaults, which the server applies', () => {
    const params = parse(getQueryStringParams(1, 50, '', [], [], [], [], 'display_name', false))

    expect(params.has('certification')).toBe(false)
    expect(params.has('user_domain')).toBe(false)
  })

  it('sends no user domain when both are selected', () => {
    const params = parse(
      getQueryStringParams(1, 50, '', [], [], [], [], 'display_name', false, [], undefined, [
        'bound',
        'unbound',
      ]),
    )

    expect(params.has('user_domain')).toBe(false)
  })

  it('asks for every application when no certification is selected', () => {
    const params = parse(
      getQueryStringParams(1, 50, '', [], [], [], [], 'display_name', false, [], []),
    )

    expect(params.getAll('certification')).toEqual(['all'])
  })
})

describe('getCertificationIssue', () => {
  it('is undefined for certified applications and when the backend sends none', () => {
    expect(getCertificationIssue({ certification: 'certified' })).toBeUndefined()
    expect(getCertificationIssue({})).toBeUndefined()
  })

  it('is the case the backend classified the application in', () => {
    expect(getCertificationIssue({ certification: 'unofficial_image' })).toBe('unofficial_image')
    expect(getCertificationIssue({ certification: 'other' })).toBe('other')
  })
})

describe('getCertificationLevel', () => {
  it('is the level the backend sends', () => {
    expect(getCertificationLevel({ certification_level: 3 })).toBe(3)
  })

  it('is 0 when unknown or out of range', () => {
    expect(getCertificationLevel({})).toBe(0)
    expect(getCertificationLevel({ certification_level: 9 })).toBe(0)
  })
})
