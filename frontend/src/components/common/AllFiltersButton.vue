<!--
  Copyright (C) 2026 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import { faFilter } from '@fortawesome/free-solid-svg-icons'
import { FontAwesomeIcon } from '@fortawesome/vue-fontawesome'
import { NeBadgeV2, NeButton } from '@nethesis/vue-components'

defineProps<{
  // the filters only the drawer shows that differ from their default
  activeCount: number
}>()
</script>

<template>
  <!-- opens the side drawer with every filter of the table -->
  <NeButton kind="secondary" aria-haspopup="dialog">
    <template #prefix>
      <FontAwesomeIcon :icon="faFilter" class="h-4 w-4" aria-hidden="true" />
    </template>
    {{ $t('common.all_filters') }}
    <template v-if="activeCount">
      <!-- the same count as the one of a filter with options selected -->
      <NeBadgeV2 size="xs" kind="indigo" class="ml-2" aria-hidden="true">
        {{ activeCount }}
      </NeBadgeV2>
      <span class="sr-only">{{ $t('common.more_active_filters_count', activeCount) }}</span>
    </template>
  </NeButton>
</template>
