//  Copyright (C) 2026 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { defineComponent, h, nextTick } from 'vue'
import { createPinia } from 'pinia'
import { PiniaColada } from '@pinia/colada'
import { useApplications } from '@/queries/applications/applications'
import { useSystems } from '@/queries/systems/systems'

// no token: the queries stay disabled, the tests drive their filters only
vi.mock('@/stores/login', () => ({
  useLoginStore: () => ({ jwtToken: '', userInfo: undefined }),
}))

vi.mock('@/lib/permissions', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/permissions')>()),
  canSeeDeletedObjects: () => true,
}))

// defineQuery needs a component and the Pinia Colada plugin
function mountQuery<T>(useQueryFn: () => T): T {
  let result!: T
  mount(
    defineComponent({
      setup() {
        result = useQueryFn()
        return () => h('div')
      },
    }),
    { global: { plugins: [createPinia(), PiniaColada] } },
  )
  return result
}

const option = (id: string) => ({ id, label: id })

describe('page of the applications list', () => {
  it('stays when a filter gets an equal copy of its selection', async () => {
    const { pageNum, typeFilter, versionFilter, systemFilter, parentOrganizationFilter } =
      mountQuery(useApplications)
    typeFilter.value = [option('nethvoice')]
    versionFilter.value = [option('1.4.4')]
    systemFilter.value = [option('sys-1')]
    parentOrganizationFilter.value = [option('dist-1')]
    await nextTick()
    pageNum.value = 3

    // as the comboboxes of the all filters drawer do when they mount
    typeFilter.value = [option('nethvoice')]
    versionFilter.value = [option('1.4.4')]
    systemFilter.value = [option('sys-1')]
    parentOrganizationFilter.value = [option('dist-1')]
    await nextTick()

    expect(pageNum.value).toBe(3)
  })

  it('goes back to the first page when a filter changes', async () => {
    const { pageNum, typeFilter, setCertificationFilter } = mountQuery(useApplications)
    pageNum.value = 3
    typeFilter.value = [option('mail')]
    await nextTick()

    expect(pageNum.value).toBe(1)

    pageNum.value = 3
    setCertificationFilter([])
    await nextTick()

    expect(pageNum.value).toBe(1)
  })
})

describe('page of the systems list', () => {
  it('stays when a filter gets an equal copy of its selection', async () => {
    const { pageNum, productFilter, versionFilter, addonFilter, statusFilter } =
      mountQuery(useSystems)
    productFilter.value = [option('nsec')]
    versionFilter.value = [option('8.7')]
    addonFilter.value = [option('nethvoice')]
    await nextTick()
    pageNum.value = 3

    productFilter.value = [option('nsec')]
    versionFilter.value = [option('8.7')]
    addonFilter.value = [option('nethvoice')]
    statusFilter.value = statusFilter.value.map((o) => ({ ...o }))
    await nextTick()

    expect(pageNum.value).toBe(3)
  })

  it('goes back to the first page when a filter changes', async () => {
    const { pageNum, productFilter } = mountQuery(useSystems)
    pageNum.value = 3
    productFilter.value = [option('ns8')]
    await nextTick()

    expect(pageNum.value).toBe(1)
  })
})
