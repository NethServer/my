<!--
  Copyright (C) 2026 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import { NeLink, NeTooltip } from '@nethesis/vue-components'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, type RouteLocationRaw } from 'vue-router'
import CounterCard from '@/components/common/CounterCard.vue'
import {
  getLicensesListRoute,
  LICENSED_PRODUCT_LOGOS,
  LICENSED_PRODUCT_NAMES,
  LICENSED_PRODUCTS,
  type LicensedProduct,
  type LicensesScope,
  type ProductCounts,
} from '@/lib/licenses'
import { LEGACY_SYSTEMS_URL } from '@/lib/systems/systems'

/**
 * One card per product with at least one license. A product with only current
 * or only legacy licenses shows just their counter; one with both shows the
 * total, with a row for each, and only the rows link. Current licenses link to
 * the list of what they count, legacy ones to the old my. While loading, one skeleton card per
 * product: a caller that does not want them mounts the cards once loaded.
 */
const {
  products = undefined,
  legacyProducts = undefined,
  loading = false,
  scope = undefined,
} = defineProps<{
  products?: ProductCounts
  legacyProducts?: ProductCounts
  loading?: boolean
  // the organization the counts belong to, for the links to the lists
  scope?: LicensesScope
}>()

const { t, locale } = useI18n()

interface LicenseRow {
  label: string
  count: number
  // where the current licenses are listed, if anywhere
  to?: RouteLocationRaw
  // the old my, for the legacy licenses
  href?: string
  tooltip: string
}

interface LicenseCard {
  product: LicensedProduct
  title: string
  counter: number
  onlyLegacy: boolean
  to?: RouteLocationRaw
  href?: string
  // both current and legacy licenses: one row for each, under the total
  rows: LicenseRow[]
}

const cards = computed((): LicenseCard[] =>
  LICENSED_PRODUCTS.flatMap((product): LicenseCard[] => {
    const name = LICENSED_PRODUCT_NAMES[product]
    const current = products?.[product] ?? 0
    const legacy = legacyProducts?.[product] ?? 0
    const to = getLicensesListRoute(product, scope)

    if (current === 0 && legacy === 0) {
      return []
    }

    if (current === 0) {
      return [
        {
          product,
          title: t('licenses.product_legacy_licenses', { product: name }),
          counter: legacy,
          onlyLegacy: true,
          href: LEGACY_SYSTEMS_URL,
          rows: [],
        },
      ]
    }

    const rows: LicenseRow[] =
      legacy === 0
        ? []
        : [
            {
              label: name,
              count: current,
              to,
              tooltip: t(
                product === 'nethsecurity'
                  ? 'licenses.go_to_product_systems'
                  : 'licenses.go_to_product_applications',
                { product: name },
              ),
            },
            {
              label: t('licenses.product_legacy', { product: name }),
              count: legacy,
              href: LEGACY_SYSTEMS_URL,
              tooltip: t('systems.open_legacy_my'),
            },
          ]

    return [
      {
        product,
        title: t('licenses.product_licenses', { product: name }),
        counter: current + legacy,
        onlyLegacy: false,
        // the total mixes current and legacy licenses, which no single place
        // lists: only the rows link
        to: rows.length ? undefined : to,
        rows,
      },
    ]
  }),
)

const formatCount = (count: number) => new Intl.NumberFormat(locale.value).format(count)
</script>

<template>
  <template v-if="loading">
    <CounterCard
      v-for="product in LICENSED_PRODUCTS"
      :key="product"
      :title="t('licenses.product_licenses', { product: LICENSED_PRODUCT_NAMES[product] })"
      :counter="0"
      loading
    >
      <template #icon>
        <img :src="LICENSED_PRODUCT_LOGOS[product]" alt="" class="size-8 shrink-0 rounded-md" />
      </template>
    </CounterCard>
  </template>
  <template v-else>
    <CounterCard
      v-for="card in cards"
      :key="card.product"
      :title="card.title"
      :counter="card.counter"
      :to="card.to"
      :href="card.href"
    >
      <template #icon>
        <img
          :src="LICENSED_PRODUCT_LOGOS[card.product]"
          alt=""
          class="size-8 shrink-0 rounded-md"
        />
      </template>
      <template #title-tooltip>
        <i18n-t v-if="card.onlyLegacy" keypath="licenses.legacy_tooltip" tag="span" scope="global">
          <template #url>
            <NeLink :href="LEGACY_SYSTEMS_URL" target="_blank" rel="noopener noreferrer">
              {{ LEGACY_SYSTEMS_URL }}
            </NeLink>
          </template>
        </i18n-t>
        <template v-else>
          {{ $t(`licenses.${card.product}_tooltip`) }}
        </template>
      </template>
      <ul v-if="card.rows.length" class="divide-y divide-gray-200 dark:divide-gray-700">
        <li
          v-for="row in card.rows"
          :key="row.label"
          class="flex items-center gap-3 py-3 first:pt-0 last:pb-0"
        >
          <span class="min-w-0 flex-1 truncate">
            <NeTooltip v-if="row.to || row.href" trigger-event="mouseenter focus" placement="top">
              <template #trigger>
                <RouterLink
                  v-if="row.to"
                  :to="row.to"
                  class="cursor-pointer font-medium hover:underline"
                >
                  {{ row.label }}
                </RouterLink>
                <a
                  v-else
                  :href="row.href"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="cursor-pointer font-medium hover:underline"
                >
                  {{ row.label }}
                  <span class="sr-only">{{ $t('common.opens_in_new_window') }}</span>
                </a>
              </template>
              <template #content>
                {{ row.tooltip }}
              </template>
            </NeTooltip>
            <span v-else class="font-medium">{{ row.label }}</span>
          </span>
          <RouterLink
            v-if="row.to"
            :to="row.to"
            :aria-label="`${row.label}, ${formatCount(row.count)}`"
            class="cursor-pointer tabular-nums hover:underline"
          >
            {{ formatCount(row.count) }}
          </RouterLink>
          <a
            v-else-if="row.href"
            :href="row.href"
            target="_blank"
            rel="noopener noreferrer"
            :aria-label="`${row.label}, ${formatCount(row.count)}, ${$t('common.opens_in_new_window')}`"
            class="cursor-pointer tabular-nums hover:underline"
          >
            {{ formatCount(row.count) }}
          </a>
          <span v-else class="tabular-nums">{{ formatCount(row.count) }}</span>
        </li>
      </ul>
    </CounterCard>
  </template>
</template>
