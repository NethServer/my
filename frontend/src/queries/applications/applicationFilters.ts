//  Copyright (C) 2026 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import {
  APPLICATION_FILTERS_KEY,
  getApplicationFilters,
} from '@/lib/applications/applicationFilters'
import { useLoginStore } from '@/stores/login'
import { defineQuery, useQuery } from '@pinia/colada'
import { useApplications } from './applications'

export const useApplicationFilters = defineQuery(() => {
  const loginStore = useLoginStore()
  const { certifications } = useApplications()

  const { state, asyncStatus, ...rest } = useQuery({
    key: () => [APPLICATION_FILTERS_KEY, certifications.value],
    enabled: () => !!loginStore.jwtToken,
    // keep the current options while the ones of another certification load
    placeholderData: (previousData) => previousData,
    query: () => getApplicationFilters(certifications.value),
  })

  return {
    ...rest,
    state,
    asyncStatus,
  }
})
