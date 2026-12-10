<!--
  Copyright (C) 2025 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import { NeCard, NeHeading, NeSkeleton, NeTooltip } from '@nethesis/vue-components'
import { type IconDefinition } from '@fortawesome/free-solid-svg-icons'
import { FontAwesomeIcon } from '@fortawesome/vue-fontawesome'
import { computed, useAttrs } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, type RouteLocationRaw } from 'vue-router'
import { abbreviateNumber } from '@/lib/common'

// The counter number carries the interactivity, not the card: `to` renders it
// as a RouterLink, `href` as a link to another site, opened in a new window,
// and a `@counter-click` listener renders it as a button.
// inheritAttrs is off so that listener lands on the number, while layout attrs
// (class, etc.) are forwarded to NeCard via containerAttrs.
defineOptions({ inheritAttrs: false })

const {
  title,
  counter,
  icon = undefined,
  loading = false,
  skeletonLines = 2,
  colorClasses = undefined,
  to = undefined,
  href = undefined,
  abbreviateCounter = true,
} = defineProps<{
  title: string
  counter: number
  icon?: IconDefinition
  loading?: boolean
  skeletonLines?: number
  colorClasses?: string
  to?: RouteLocationRaw
  href?: string
  abbreviateCounter?: boolean
}>()

const attrs = useAttrs()

const isClickable = computed(() => typeof attrs.onCounterClick === 'function')
const isInteractive = computed(() => to != null || href != null || isClickable.value)

const containerAttrs = computed(() => {
  const rest: Record<string, unknown> = { ...attrs }
  delete rest.onCounterClick
  return rest
})

const { t, locale } = useI18n()

const externalLinkAttrs = computed(() => ({ href, target: '_blank', rel: 'noopener noreferrer' }))

const counterTag = computed(() =>
  to != null ? RouterLink : href != null ? 'a' : isClickable.value ? 'button' : 'div',
)

const counterAttrs = computed(() => {
  if (to != null) {
    return { to, 'aria-label': title }
  }
  if (href != null) {
    return {
      ...externalLinkAttrs.value,
      'aria-label': `${title}, ${t('common.opens_in_new_window')}`,
    }
  }
  if (isClickable.value) {
    return { type: 'button', 'aria-label': title, onClick: attrs.onCounterClick }
  }
  return {}
})

// The title mirrors the counter's interactivity: a RouterLink when `to` is set,
// a button when `@counter-click` is listened to, a plain heading otherwise.
const titleTag = computed(() =>
  to != null ? RouterLink : href != null ? 'a' : isClickable.value ? 'button' : 'div',
)

const titleAttrs = computed(() => {
  if (to != null) {
    return { to }
  }
  if (href != null) {
    return externalLinkAttrs.value
  }
  if (isClickable.value) {
    return { type: 'button', onClick: attrs.onCounterClick }
  }
  return {}
})

const ABBREVIATION_THRESHOLD = 10_000

const abbreviatedCounter = computed(() => {
  if (abbreviateCounter) {
    return abbreviateNumber(counter, locale.value, ABBREVIATION_THRESHOLD)
  }
  return counter
})

const formattedCounter = computed(() => {
  return new Intl.NumberFormat(locale.value).format(counter)
})
</script>

<template>
  <!-- a column, so the content row takes the height the grid row gives the card
       and a slot can push its last item to the bottom -->
  <NeCard v-bind="containerAttrs" class="flex flex-col">
    <template #title>
      <!-- an image in the icon slot, such as a product logo, is taller than the
           title: centered on it, as in the application card -->
      <div :class="['flex gap-3', $slots.icon ? 'items-center' : 'items-start']">
        <slot name="icon">
          <!-- as tall as one line of the title, so the icon stays centered on its first line
               in the compact density too, where the icon shrinks with the spacing and the
               title does not; text-base gives the title's line height to 1lh -->
          <span v-if="icon" class="flex h-lh shrink-0 items-center text-base">
            <FontAwesomeIcon :icon="icon" class="text-secondary-neutral size-5" />
          </span>
        </slot>
        <!--
          The title and its tooltip flow as one line of text, so the tooltip
          follows the last word even when the title wraps: as a separate flex
          item it sat at the far edge of a box as wide as the free space. The
          wrapper's nowrap forbids a break between the two, while the title
          itself keeps wrapping between its own words.
        -->
        <div class="min-w-0 whitespace-nowrap">
          <component
            :is="titleTag"
            v-bind="titleAttrs"
            :class="[
              'text-secondary-neutral inline whitespace-normal',
              isInteractive && 'cursor-pointer hover:underline',
            ]"
          >
            <NeHeading tag="h6" class="inline text-inherit">
              {{ title }}
            </NeHeading>
            <span v-if="href != null" class="sr-only">
              {{ $t('common.opens_in_new_window') }}
            </span>
          </component>
          <NeTooltip
            v-if="$slots['title-tooltip']"
            trigger-event="mouseenter focus"
            placement="auto"
            class="ml-2 align-middle"
          >
            <template #content>
              <slot name="title-tooltip"></slot>
            </template>
          </NeTooltip>
        </div>
      </div>
    </template>
    <template #topRight>
      <component
        :is="counterTag"
        v-bind="counterAttrs"
        :class="[
          'text-4xl font-medium',
          isInteractive && 'cursor-pointer',
          colorClasses ?? 'text-indigo-700 dark:text-indigo-500',
        ]"
      >
        <NeTooltip
          v-if="counter >= ABBREVIATION_THRESHOLD"
          trigger-event="mouseenter focus"
          placement="auto"
        >
          <template #trigger>
            <span> {{ abbreviatedCounter }} </span>
          </template>
          <template #content>
            {{ formattedCounter }}
          </template>
        </NeTooltip>
        <span v-else> {{ abbreviatedCounter }} </span>
      </component>
    </template>
    <NeSkeleton v-if="loading" :lines="skeletonLines" class="w-full" />
    <!-- `empty:hidden` drops the spacing when the slot renders nothing; padding
         rather than margin, so the full height does not overflow the card -->
    <div v-else class="flex h-full flex-col pt-2 empty:hidden">
      <slot></slot>
    </div>
  </NeCard>
</template>
