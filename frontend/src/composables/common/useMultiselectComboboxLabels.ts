//  Copyright (C) 2026 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

/**
 * The texts that every NeMultiselectCombobox of a filter needs, translated: its defaults are English.
 */
export function useMultiselectComboboxLabels() {
  const { t } = useI18n()

  return computed(() => ({
    // an empty filter takes every value: an instruction such as "Choose one or more" makes it look
    // like a required field
    placeholder: t('common.any'),
    noResultsLabel: t('ne_combobox.no_results'),
    noOptionsLabel: t('ne_combobox.no_options_label'),
    limitedOptionsLabel: t('ne_combobox.limited_options_label'),
    userInputLabel: t('ne_combobox.user_input_label'),
    optionalLabel: t('common.optional'),
    removeLabel: t('common.remove'),
  }))
}
