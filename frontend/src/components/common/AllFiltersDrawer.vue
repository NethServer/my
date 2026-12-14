<!--
  Copyright (C) 2026 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import { NeButton, NeSideDrawer } from '@nethesis/vue-components'

defineProps<{
  isShown: boolean
  // the text filter of the toolbar: the drawer lacks it, but the results depend on it
  textFilter?: string
  // the label of the button that closes the drawer, with the number of results
  showResultsLabel: string
  // whether the results of the current filters are loading
  loading: boolean
}>()

const emit = defineEmits<{ close: []; reset: [] }>()
</script>

<template>
  <!-- every filter of a table, also those of its toolbar, except the text filter, which
       stays in sight there: they filter it at once, and the button of the footer shows
       how many results they give. Its reset, as the toolbar one, resets them all -->
  <NeSideDrawer
    :is-shown="isShown"
    :title="$t('common.all_filters')"
    :close-aria-label="$t('shell.close_side_drawer')"
    @close="emit('close')"
  >
    <!-- the spacing of the fields of a form in a drawer -->
    <div class="flex flex-col gap-6">
      <!-- explains the number of results when a text, out of sight, filters them too -->
      <p v-if="textFilter" class="text-sm text-gray-500 dark:text-gray-400">
        {{ $t('common.also_filtered_by_text', { text: textFilter }) }}
      </p>
      <slot />
    </div>
    <!-- footer -->
    <hr class="my-8" />
    <!-- stacked on phones, the primary button first -->
    <div class="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
      <NeButton kind="tertiary" size="lg" @click="emit('reset')">
        {{ $t('common.reset_filters') }}
      </NeButton>
      <NeButton kind="primary" size="lg" :loading="loading" @click="emit('close')">
        {{ showResultsLabel }}
      </NeButton>
    </div>
    <!-- announces the number of results as the filters change -->
    <span v-if="!loading" class="sr-only" aria-live="polite">{{ showResultsLabel }}</span>
  </NeSideDrawer>
</template>
