<!--
  Copyright (C) 2026 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import { NeBadgeV2 } from '@nethesis/vue-components'
import { computed } from 'vue'
import { getCertificationIssue, type Application } from '@/lib/applications/applications'

const props = defineProps<{
  application: Pick<Application, 'inventory_data' | 'instance_of' | 'source'>
}>()

const issue = computed(() => getCertificationIssue(props.application))
</script>

<template>
  <NeBadgeV2 v-if="issue" :kind="issue === 'unofficial_image' ? 'amber' : 'gray'" size="xs">
    {{ $t(`applications.${issue}`) }}
  </NeBadgeV2>
</template>
