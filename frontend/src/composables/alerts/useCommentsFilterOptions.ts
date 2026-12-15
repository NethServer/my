//  Copyright (C) 2026 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { NeDropdownFilterV2Option } from '@nethesis/vue-components'
import { WITH_COMMENTS_FILTER_ID, WITHOUT_COMMENTS_FILTER_ID } from '@/lib/alerts'

// the options of the Comments filter of the alerts, in a dropdown or in the all filters drawer
export function useCommentsFilterOptions() {
  const { t } = useI18n()

  return computed<NeDropdownFilterV2Option[]>(() => [
    { id: WITH_COMMENTS_FILTER_ID, label: t('alerts.with_comments') },
    { id: WITHOUT_COMMENTS_FILTER_ID, label: t('alerts.without_comments') },
  ])
}
