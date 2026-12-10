//  Copyright (C) 2026 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import { MIN_SEARCH_LENGTH } from '@/lib/common'
import { DEFAULT_PAGE_SIZE, loadPageSizeFromStorage } from '@/lib/tablePageSize'
import { useLoginStore } from '@/stores/login'
import { defineQuery, useQuery } from '@pinia/colada'
import { useDebounceFn } from '@vueuse/core'
import { computed, ref, watch } from 'vue'
import type { NeDropdownFilterV2Option } from '@nethesis/vue-components'
import {
  APPLICATIONS_KEY,
  APPLICATIONS_TABLE_ID,
  DEFAULT_CERTIFICATIONS,
  DEFAULT_USER_DOMAINS,
  getApplications,
  isApplicationCertification,
  isApplicationUserDomain,
  type Application,
  type ApplicationCertification,
  type ApplicationUserDomain,
} from '@/lib/applications/applications'

export const useApplications = defineQuery(() => {
  const loginStore = useLoginStore()
  const pageNum = ref(1)
  const pageSize = ref(DEFAULT_PAGE_SIZE)
  const textFilter = ref('')
  const debouncedTextFilter = ref('')
  const typeFilter = ref<NeDropdownFilterV2Option[]>([])
  const versionFilter = ref<NeDropdownFilterV2Option[]>([])
  const systemFilter = ref<NeDropdownFilterV2Option[]>([])
  const organizationFilter = ref<NeDropdownFilterV2Option[]>([])
  // "Managed by": the applications whose company sits anywhere in the subtree
  // of these organizations (ANDed with organizationFilter)
  const parentOrganizationFilter = ref<NeDropdownFilterV2Option[]>([])
  // the labels shown come from the options of the table. None or both
  // selected means every application
  const certificationFilter = ref<NeDropdownFilterV2Option[]>(
    DEFAULT_CERTIFICATIONS.map((id) => ({ id, label: id })),
  )
  const userDomainFilter = ref<NeDropdownFilterV2Option[]>(
    DEFAULT_USER_DOMAINS.map((id) => ({ id, label: id })),
  )
  const certifications = computed<ApplicationCertification[]>(() =>
    certificationFilter.value.map((o) => o.id).filter(isApplicationCertification),
  )
  const userDomains = computed<ApplicationUserDomain[]>(() =>
    userDomainFilter.value.map((o) => o.id).filter(isApplicationUserDomain),
  )
  const sortBy = ref<keyof Application>('display_name')
  const sortDescending = ref(false)

  const { state, asyncStatus, ...rest } = useQuery({
    key: () => [
      APPLICATIONS_KEY,
      {
        pageNum: pageNum.value,
        pageSize: pageSize.value,
        textFilter: debouncedTextFilter.value,
        typeFilter: typeFilter.value.map((o) => o.id),
        versionFilter: versionFilter.value.map((o) => o.id),
        systemFilter: systemFilter.value.map((o) => o.id),
        organizationFilter: organizationFilter.value.map((o) => o.id),
        parentOrganizationFilter: parentOrganizationFilter.value.map((o) => o.id),
        certifications: certifications.value,
        userDomains: userDomains.value,
        sortBy: sortBy.value,
        sortDirection: sortDescending.value,
      },
    ],
    enabled: () => !!loginStore.jwtToken,
    // a filter, sort or page change keeps the current rows on screen until the
    // new ones arrive: the table shows its skeleton only on the first load
    placeholderData: (previousData) => previousData,
    query: () =>
      getApplications(
        pageNum.value,
        pageSize.value,
        debouncedTextFilter.value,
        typeFilter.value.map((o) => o.id),
        versionFilter.value.map((o) => o.id),
        systemFilter.value.map((o) => o.id),
        organizationFilter.value.map((o) => o.id),
        sortBy.value,
        sortDescending.value,
        parentOrganizationFilter.value.map((o) => o.id),
        certifications.value,
        userDomains.value,
      ),
  })

  // load table page size from storage
  watch(
    () => loginStore.userInfo?.email,
    (email) => {
      if (email) {
        pageSize.value = loadPageSizeFromStorage(APPLICATIONS_TABLE_ID)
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

  // reset to first page when type filter changes
  watch(
    () => typeFilter.value,
    () => {
      pageNum.value = 1
    },
  )

  // reset to first page when version filter changes
  watch(
    () => versionFilter.value,
    () => {
      pageNum.value = 1
    },
  )

  // reset to first page when system filter changes
  watch(
    () => systemFilter.value,
    () => {
      pageNum.value = 1
    },
  )

  // watch the selected org ids by value (not the array reference): reset to the
  // first page when the assigned company selection changes
  watch(
    () => organizationFilter.value.map((o) => o.id).join(','),
    () => {
      pageNum.value = 1
    },
  )

  // reset to first page when Managed by filter changes
  watch(
    () => parentOrganizationFilter.value,
    () => {
      pageNum.value = 1
    },
  )

  // reset to first page when the certification or user domain filter changes
  watch([() => certifications.value.join(','), () => userDomains.value.join(',')], () => {
    pageNum.value = 1
  })

  const setCertificationFilter = (values: ApplicationCertification[]) => {
    certificationFilter.value = values.map((id) => ({ id, label: id }))
  }

  const setUserDomainFilter = (values: ApplicationUserDomain[]) => {
    userDomainFilter.value = values.map((id) => ({ id, label: id }))
  }

  const resetCertificationFilter = () => {
    setCertificationFilter(DEFAULT_CERTIFICATIONS)
  }

  const clearFilters = () => {
    textFilter.value = ''
    typeFilter.value = []
    versionFilter.value = []
    systemFilter.value = []
    organizationFilter.value = []
    parentOrganizationFilter.value = []
    resetCertificationFilter()
    setUserDomainFilter(DEFAULT_USER_DOMAINS)
  }

  return {
    ...rest,
    state,
    asyncStatus,
    pageNum,
    pageSize,
    textFilter,
    typeFilter,
    versionFilter,
    systemFilter,
    organizationFilter,
    parentOrganizationFilter,
    certificationFilter,
    userDomainFilter,
    certifications,
    userDomains,
    setCertificationFilter,
    setUserDomainFilter,
    resetCertificationFilter,
    debouncedTextFilter,
    sortBy,
    sortDescending,
    clearFilters,
  }
})
