<!--
  Copyright (C) 2026 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import { useId } from 'vue'

const { title } = defineProps<{
  title: string
}>()

const headingId = useId()
</script>

<template>
  <section :aria-labelledby="headingId">
    <!-- not NeHeading: its own text color would win over this one in the dark theme -->
    <h4 :id="headingId" class="mb-4 text-lg font-medium text-gray-500 uppercase dark:text-gray-400">
      {{ title }}
    </h4>
    <slot></slot>
  </section>
</template>
