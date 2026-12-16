<!--
  Copyright (C) 2026 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import { computed, useId } from 'vue'
import {
  NeCheckboxCards,
  NeFormItemLabel,
  type NeCheckboxCardsOption,
} from '@nethesis/vue-components'

// a filter of few options in the all filters drawer, as checkbox cards
const props = defineProps<{
  label: string
  options: NeCheckboxCardsOption[]
  // such as what selecting none of the options does
  helperText?: string
}>()

const model = defineModel<string[]>({ required: true })

const labelId = useId()
const helperTextId = useId()

// three options on one row, such as a scale of levels, not two plus one alone;
// the classes are written whole, for Tailwind to find them
const gridStyle = computed(() =>
  props.options.length === 3
    ? 'grid-cols-1 sm:grid-cols-3 gap-3'
    : 'grid-cols-1 sm:grid-cols-2 gap-3',
)
</script>

<template>
  <!-- the group carries the label and the helper text, which NeCheckboxCards has no
       prop for: screen readers read both when the focus enters the cards -->
  <div
    role="group"
    :aria-labelledby="labelId"
    :aria-describedby="helperText ? helperTextId : undefined"
  >
    <NeFormItemLabel :id="labelId">{{ label }}</NeFormItemLabel>
    <NeCheckboxCards v-model="model" :options="options" :grid-style="gridStyle" />
    <p v-if="helperText" :id="helperTextId" class="mt-2 text-sm text-gray-500 dark:text-gray-400">
      {{ helperText }}
    </p>
  </div>
</template>
