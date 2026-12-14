//  Copyright (C) 2026 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import { getUsers, type User } from '@/lib/users/users'
import { useLoginStore } from '@/stores/login'
import { useQuery } from '@pinia/colada'
import { useDebounceFn } from '@vueuse/core'
import { computed, ref, watch } from 'vue'
import type { NeDropdownFilterV2Option } from '@nethesis/vue-components'
import { OPTIONS_PAGE_SIZE } from '@/lib/common'
import { ANY_ASSIGNEE_FILTER_ID, UNASSIGNED_FILTER_ID } from '@/lib/alerts'
import { useI18n } from 'vue-i18n'
import { canReadUsers } from '@/lib/permissions'

const ASSIGNEES_SEARCH_KEY = 'assigneesSearch'

// Provides the assignee filter options from the first page of GET /users,
// with server-side (external) filtering driven by the dropdown search input.
export function useAssigneeFilter() {
  const loginStore = useLoginStore()
  const { t } = useI18n()
  const searchInput = ref('')
  const debouncedSearch = ref('')
  const currentSearch = computed(() => debouncedSearch.value)

  watch(
    () => searchInput.value,
    useDebounceFn(() => {
      debouncedSearch.value = searchInput.value
    }, 300),
  )

  const { state, asyncStatus } = useQuery({
    key: () => [ASSIGNEES_SEARCH_KEY, debouncedSearch.value],
    enabled: () => !!loginStore.jwtToken && canReadUsers(),
    query: () =>
      getUsers(1, OPTIONS_PAGE_SIZE, debouncedSearch.value, [], [], [], [], 'name', false),
  })

  // The backend stores the assignee id as the Logto id when available, so we
  // key options by logto_id and skip users that don't have one (they can't be
  // matched against alert assignments).
  const options = computed<NeDropdownFilterV2Option[]>(() => {
    const users = state.value.data?.users ?? []
    return users
      .filter((u: User) => !!u.logto_id)
      .map((u: User) => ({ id: u.logto_id as string, label: u.name }))
  })

  const unassignedLabel = computed(() => t('alerts.unassigned'))
  const someoneLabel = computed(() => t('alerts.assignee_someone'))
  const meId = computed(() => loginStore.userInfo?.logto_id ?? loginStore.userInfo?.id ?? '')
  const meLabel = computed(() => t('alerts.assignee_me', { name: loginStore.userDisplayName }))

  // the users found, after "Unassigned", "Someone" and the signed-in user, when they match
  // the search
  const filterOptions = computed<NeDropdownFilterV2Option[]>(() => {
    const search = currentSearch.value.toLowerCase()
    const result: NeDropdownFilterV2Option[] = []

    if (!search || unassignedLabel.value.toLowerCase().includes(search)) {
      result.push({ id: UNASSIGNED_FILTER_ID, label: unassignedLabel.value })
    }
    if (!search || someoneLabel.value.toLowerCase().includes(search)) {
      result.push({ id: ANY_ASSIGNEE_FILTER_ID, label: someoneLabel.value })
    }
    if (meId.value && (!search || meLabel.value.toLowerCase().includes(search))) {
      result.push({ id: meId.value, label: meLabel.value })
    }
    result.push(...options.value.filter((o) => o.id !== meId.value))

    return result
  })

  const loading = computed(() => asyncStatus.value === 'loading')

  function onSearch(query: string) {
    searchInput.value = query
  }

  return { options, filterOptions, loading, onSearch, currentSearch }
}
