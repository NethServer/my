<!--
  Copyright (C) 2026 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import { NeMultiselectCombobox, type NeDropdownFilterV2Option } from '@nethesis/vue-components'
import { useI18n } from 'vue-i18n'
import { useSystemFilter } from '@/composables/systems/useSystemFilter'
import { useMultiselectComboboxLabels } from '@/composables/common/useMultiselectComboboxLabels'
import { OPTIONS_PAGE_SIZE } from '@/lib/common'

// the field form of SystemDropdownFilter, with the same values: for a filter in a drawer
const { label, idField = 'system_key' } = defineProps<{
  label?: string
  idField?: 'system_key' | 'id'
}>()

const model = defineModel<NeDropdownFilterV2Option[]>({ required: true })

const { t } = useI18n()
const comboboxLabels = useMultiselectComboboxLabels()
const { options, loading, onSearch } = useSystemFilter(idField)
</script>

<template>
  <NeMultiselectCombobox
    v-model="model"
    :label="label ?? t('systems.system')"
    :options="options"
    external-filter
    :loading-options="loading"
    :max-options-shown="OPTIONS_PAGE_SIZE"
    v-bind="comboboxLabels"
    :no-options-label="t('systems.no_systems')"
    @filter="onSearch"
  />
</template>
