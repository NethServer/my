<!--
  Copyright (C) 2026 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import { NeBadgeV2, NeTooltip } from '@nethesis/vue-components'
import { computed } from 'vue'
import { getCertificationIssue, type Application } from '@/lib/applications/applications'

const props = defineProps<{
  application: Pick<Application, 'certification'>
}>()

const issue = computed(() => getCertificationIssue(props.application))
</script>

<template>
  <NeTooltip
    v-if="issue === 'unofficial_image' || issue === 'unofficial_repository'"
    trigger-event="mouseenter focus"
    placement="top"
  >
    <template #trigger>
      <!-- a button, so that the keyboard reaches the tooltip -->
      <button
        type="button"
        class="focus-visible:ring-primary-500 dark:focus-visible:ring-primary-300 flex rounded-full focus-visible:ring-2 focus-visible:outline-hidden"
      >
        <NeBadgeV2 :kind="issue === 'unofficial_image' ? 'amber' : 'gray'" size="xs">
          {{ $t(`applications.${issue}`) }}
        </NeBadgeV2>
      </button>
    </template>
    <template #content>
      {{ $t(`applications.${issue}_tooltip`) }}
    </template>
  </NeTooltip>
  <NeBadgeV2 v-else-if="issue" kind="gray" size="xs">
    {{ $t(`applications.${issue}`) }}
  </NeBadgeV2>
</template>
