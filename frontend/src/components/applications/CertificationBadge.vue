<!--
  Copyright (C) 2026 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import { NeBadgeV2, NeTooltip } from '@nethesis/vue-components'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  getCertificationIssue,
  getCertificationLevel,
  type Application,
} from '@/lib/applications/applications'

// The certification of an application with the NethServer 8 level, as the
// cluster-admin shows it: our products on an unofficial image or repository say
// so, any other application shows its level
const props = defineProps<{
  application: Pick<Application, 'certification' | 'certification_level'>
  // also show the level of a certified application, which the table leaves out
  showCertified?: boolean
}>()

const { t } = useI18n()

const issue = computed(() => getCertificationIssue(props.application))
const level = computed(() => getCertificationLevel(props.application))
const isUnofficial = computed(
  () => issue.value === 'unofficial_image' || issue.value === 'unofficial_repository',
)
const isShown = computed(() => !!issue.value || props.showCertified)
// level 0: the cluster did not report it
const levelLabel = computed(() =>
  level.value ? t('applications.level_n', { level: level.value }) : t('applications.unknown_level'),
)
const label = computed(() =>
  isUnofficial.value ? t(`applications.${issue.value}`) : levelLabel.value,
)
const issueDescription = computed(() =>
  isUnofficial.value ? t(`applications.${issue.value}_tooltip`) : '',
)
const levelDescription = computed(() =>
  level.value ? t(`applications.level_${level.value}_description`) : '',
)
// the text of the tooltip that the badge does not show
const hiddenDescription = computed(() => {
  const level = [isUnofficial.value ? levelLabel.value : '', levelDescription.value]
    .filter(Boolean)
    .join(', ')
  return [issueDescription.value, level].filter(Boolean).join(' ')
})
</script>

<template>
  <NeTooltip v-if="isShown" trigger-event="mouseenter focus" placement="top">
    <template #trigger>
      <!-- a button, so that the keyboard reaches the tooltip -->
      <button
        type="button"
        class="focus-visible:ring-primary-500 dark:focus-visible:ring-primary-300 flex rounded-full focus-visible:ring-2 focus-visible:outline-hidden"
      >
        <NeBadgeV2 :kind="issue === 'unofficial_image' ? 'amber' : 'gray'" size="xs">
          {{ label }}
        </NeBadgeV2>
        <!-- the tooltip does not open from the keyboard yet: screen readers read its text
             here -->
        <span class="sr-only">{{ hiddenDescription }}</span>
      </button>
    </template>
    <template #content>
      <p v-if="issueDescription" class="mb-2">{{ issueDescription }}</p>
      <p class="font-medium">{{ levelLabel }}</p>
      <p v-if="levelDescription">{{ levelDescription }}</p>
    </template>
  </NeTooltip>
</template>
