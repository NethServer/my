<!--
  Copyright (C) 2026 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import { NeButton, NeInlineNotification, NeSideDrawer } from '@nethesis/vue-components'
import UpdatingSpinner from '@/components/common/UpdatingSpinner.vue'
import { useUpdatingIndicator } from '@/composables/common/useUpdatingIndicator'

const props = defineProps<{
  isShown: boolean
  // the text filter of the toolbar: the drawer lacks it, but the results depend on it
  textFilter?: string
  // the label of the button that closes the drawer, with the number of results
  showResultsLabel: string
  // the same label without the number, while the results load
  showResultsUpdatingLabel: string
  // whether the results of the current filters are loading
  loading: boolean
  // the error of the table, set when the results of the current filters did not load:
  // the notification of the table is behind the drawer
  errorTitle?: string
  errorDescription?: string
}>()

const emit = defineEmits<{ close: []; reset: [] }>()

// a refresh, not an action of the buttons: they stay as they are, and the number
// of results, no longer right, goes away only when the load takes long enough
const isUpdatingShown = useUpdatingIndicator(() => props.loading)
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
      <NeInlineNotification
        v-if="errorTitle"
        kind="error"
        :title="errorTitle"
        :description="errorDescription"
      />
      <!-- explains the number of results when a text, out of sight, filters them too -->
      <p v-if="textFilter" class="text-sm text-gray-500 dark:text-gray-400">
        {{ $t('common.also_filtered_by_text', { text: textFilter }) }}
      </p>
      <slot />
    </div>
    <!-- footer -->
    <hr class="my-8" />
    <div class="flex items-center gap-3">
      <!-- beside the buttons, so that none of them looks busy; not on phones, where it
           would push the stacked buttons down -->
      <div class="hidden sm:block">
        <UpdatingSpinner :updating="loading" />
      </div>
      <!-- stacked on phones, the primary button first -->
      <div class="flex grow flex-col-reverse gap-3 sm:ml-auto sm:grow-0 sm:flex-row">
        <NeButton kind="tertiary" size="lg" @click="emit('reset')">
          {{ $t('common.reset_filters') }}
        </NeButton>
        <NeButton kind="primary" size="lg" @click="emit('close')">
          {{ isUpdatingShown || errorTitle ? showResultsUpdatingLabel : showResultsLabel }}
        </NeButton>
      </div>
    </div>
    <!-- announces the number of results as the filters change: always in the page, as
         screen readers ignore a live region added with its text already in it -->
    <span class="sr-only" aria-live="polite">{{
      loading || errorTitle ? '' : showResultsLabel
    }}</span>
  </NeSideDrawer>
</template>
