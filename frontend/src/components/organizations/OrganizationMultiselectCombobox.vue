<!--
  Copyright (C) 2026 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import { NeMultiselectCombobox, type NeDropdownFilterV2Option } from '@nethesis/vue-components'
import { useI18n } from 'vue-i18n'
import { useOrganizationFilter } from '@/composables/organizations/useOrganizationFilter'
import { useMultiselectComboboxLabels } from '@/composables/common/useMultiselectComboboxLabels'
import { computed } from 'vue'
import { OPTIONS_PAGE_SIZE } from '@/lib/common'

// the field form of OrganizationDropdownFilter, with the same values: for a filter in a drawer
const {
  label,
  showNoCompanyOption = false,
  organizationTypes,
} = defineProps<{
  label?: string
  showNoCompanyOption?: boolean
  /**
   * Restricts the options to these company types (distributor, reseller,
   * customer), OR-ed. Omit to offer every company the user can see.
   */
  organizationTypes?: string[]
}>()

const model = defineModel<NeDropdownFilterV2Option[]>({ required: true })

const { t } = useI18n()
const comboboxLabels = useMultiselectComboboxLabels()
const { options, loading, onSearch, currentSearch } = useOrganizationFilter(
  undefined,
  () => organizationTypes,
)

const noCompanyLabel = computed(() => t('organizations.no_company'))

const finalOptions = computed<NeDropdownFilterV2Option[]>(() => {
  if (!showNoCompanyOption) return options.value
  const search = currentSearch.value.toLowerCase()
  const matches = !search || noCompanyLabel.value.toLowerCase().includes(search)
  if (matches) {
    return [{ id: 'no_org', label: noCompanyLabel.value }, ...options.value]
  }
  return options.value
})
</script>

<template>
  <NeMultiselectCombobox
    v-model="model"
    :label="label ?? t('organizations.organization')"
    :options="finalOptions"
    external-filter
    :loading-options="loading"
    :max-options-shown="OPTIONS_PAGE_SIZE"
    v-bind="comboboxLabels"
    @filter="onSearch"
  />
</template>
