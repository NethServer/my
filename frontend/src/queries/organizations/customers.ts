//  Copyright (C) 2025 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import { MIN_SEARCH_LENGTH } from '@/lib/common'
import {
  CUSTOMERS_KEY,
  CUSTOMERS_TABLE_ID,
  getCustomers,
  type CustomerSortBy,
  type CustomerStatus,
} from '@/lib/organizations/customers'
import { DEFAULT_PAGE_SIZE, loadPageSizeFromStorage } from '@/lib/tablePageSize'
import { useHideDeletedStatus } from '@/composables/common/useHideDeletedStatus'
import { useLoginStore } from '@/stores/login'
import { defineQuery, useQuery } from '@pinia/colada'
import { useDebounceFn } from '@vueuse/core'
import { computed, ref, watch } from 'vue'
import type { NeDropdownFilterV2Option } from '@nethesis/vue-components'

export const useCustomers = defineQuery(() => {
  const loginStore = useLoginStore()
  const pageNum = ref(1)
  const pageSize = ref(DEFAULT_PAGE_SIZE)
  const textFilter = ref('')
  const debouncedTextFilter = ref('')
  const statusFilter = ref<NeDropdownFilterV2Option[]>([
    { id: 'enabled', label: 'enabled' },
    { id: 'suspended', label: 'suspended' },
  ])
  // "Managed by": the customers anywhere in the subtree of these organizations
  const organizationFilter = ref<NeDropdownFilterV2Option[]>([])
  const sortBy = ref<CustomerSortBy>('name')
  const sortDescending = ref(false)

  const { state, asyncStatus, ...rest } = useQuery({
    key: () => [
      CUSTOMERS_KEY,
      {
        pageNum: pageNum.value,
        pageSize: pageSize.value,
        textFilter: debouncedTextFilter.value,
        statusFilter: statusFilter.value.map((o) => o.id),
        organizationFilter: organizationFilter.value.map((o) => o.id),
        sortBy: sortBy.value,
        sortDirection: sortDescending.value,
      },
    ],
    enabled: () => !!loginStore.jwtToken,
    // a filter, sort or page change keeps the current rows on screen until the
    // new ones arrive: the table shows its skeleton only on the first load
    placeholderData: (previousData) => previousData,
    query: () =>
      getCustomers(
        pageNum.value,
        pageSize.value,
        debouncedTextFilter.value,
        statusFilter.value.map((o) => o.id) as CustomerStatus[],
        [], // created by: not filtered from the tables
        organizationFilter.value.map((o) => o.id),
        sortBy.value,
        sortDescending.value,
      ),
  })

  const areDefaultFiltersApplied = computed(() => {
    return (
      !debouncedTextFilter.value &&
      statusFilter.value.length === 2 &&
      statusFilter.value.some((o) => o.id === 'enabled') &&
      statusFilter.value.some((o) => o.id === 'suspended') &&
      !statusFilter.value.some((o) => o.id === 'deleted') &&
      organizationFilter.value.length === 0
    )
  })

  // load table page size from storage
  watch(
    () => loginStore.userInfo?.email,
    (email) => {
      if (email) {
        pageSize.value = loadPageSizeFromStorage(CUSTOMERS_TABLE_ID)
      }
    },
    { immediate: true },
  )

  watch(
    () => textFilter.value,
    useDebounceFn(() => {
      // debounce and ignore if text filter is too short
      if (textFilter.value.length === 0 || textFilter.value.length >= MIN_SEARCH_LENGTH) {
        debouncedTextFilter.value = textFilter.value

        // reset to first page when filter changes
        pageNum.value = 1
      }
    }, 500),
  )

  // reset to first page when page size changes
  watch(
    () => pageSize.value,
    () => {
      pageNum.value = 1
    },
  )

  // reset to first page when status filter changes
  watch(
    () => statusFilter.value,
    () => {
      pageNum.value = 1
    },
  )

  // watch the selected org ids by value (not the array reference): reset to the
  // first page when the Managed by selection changes
  watch(
    () => organizationFilter.value.map((o) => o.id).join(','),
    () => {
      pageNum.value = 1
    },
  )

  const resetFilters = () => {
    textFilter.value = ''
    organizationFilter.value = []
    resetStatusFilter()
  }

  const resetStatusFilter = () => {
    statusFilter.value = [
      { id: 'enabled', label: 'enabled' },
      { id: 'suspended', label: 'suspended' },
    ]
  }

  useHideDeletedStatus(statusFilter, resetStatusFilter)

  return {
    ...rest,
    state,
    asyncStatus,
    pageNum,
    pageSize,
    textFilter,
    debouncedTextFilter,
    statusFilter,
    organizationFilter,
    sortBy,
    sortDescending,
    areDefaultFiltersApplied,
    resetFilters,
    resetStatusFilter,
  }
})
