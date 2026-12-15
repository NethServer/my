<!--
  Copyright (C) 2026 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import { NeMultiselectCombobox, type NeDropdownFilterV2Option } from '@nethesis/vue-components'
import { useI18n } from 'vue-i18n'
import { useAssigneeFilter } from '@/composables/alerts/useAssigneeFilter'
import { useMultiselectComboboxLabels } from '@/composables/common/useMultiselectComboboxLabels'
import { OPTIONS_PAGE_SIZE } from '@/lib/common'

// the field form of AssigneeDropdownFilter, with the same values: for a filter in a drawer
const model = defineModel<NeDropdownFilterV2Option[]>({ required: true })

const { t } = useI18n()
const comboboxLabels = useMultiselectComboboxLabels()
const { filterOptions, loading, onSearch } = useAssigneeFilter()
</script>

<template>
  <NeMultiselectCombobox
    v-model="model"
    :label="t('alerts.assigned_to')"
    :options="filterOptions"
    external-filter
    :loading-options="loading"
    :max-options-shown="OPTIONS_PAGE_SIZE"
    v-bind="comboboxLabels"
    @filter="onSearch"
  />
</template>
