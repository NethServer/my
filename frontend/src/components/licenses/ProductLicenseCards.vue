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
 * One card per product with at least one license: the title and the total, with
 * a row for the current licenses and one for the legacy ones, each shown only
 * when there are any. The total mixes both kinds, which no single place lists,
 * so only the rows link: current licenses to the list of what they count, legacy
 * ones to the old my. While loading, one skeleton card per product: a caller
 * that does not want them mounts the cards once loaded.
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
  legacy: boolean
}

interface LicenseCard {
  product: LicensedProduct
  counter: number
  rows: LicenseRow[]
}

const cards = computed((): LicenseCard[] =>
  LICENSED_PRODUCTS.flatMap((product): LicenseCard[] => {
    const name = LICENSED_PRODUCT_NAMES[product]
    const current = products?.[product] ?? 0
    const legacy = legacyProducts?.[product] ?? 0

    if (current === 0 && legacy === 0) {
      return []
    }

    const rows: LicenseRow[] = []

    if (current > 0) {
      rows.push({
        label: name,
        count: current,
        to: getLicensesListRoute(product, scope),
        legacy: false,
      })
    }

    if (legacy > 0) {
      rows.push({
        label: t('licenses.product_legacy', { product: name }),
        count: legacy,
        href: LEGACY_SYSTEMS_URL,
        legacy: true,
      })
    }

    return [{ product, counter: current + legacy, rows }]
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
      :title="t('licenses.product_licenses', { product: LICENSED_PRODUCT_NAMES[card.product] })"
      :counter="card.counter"
    >
      <template #icon>
        <img
          :src="LICENSED_PRODUCT_LOGOS[card.product]"
          alt=""
          class="size-8 shrink-0 rounded-md"
        />
      </template>
      <ul class="text-secondary-neutral divide-y divide-gray-200 dark:divide-gray-700">
        <li
          v-for="row in card.rows"
          :key="row.label"
          class="flex items-center gap-3 py-3 first:pt-0 last:pb-0"
        >
          <!-- each row explains only what it counts: the title carries no tooltip -->
          <span class="flex min-w-0 flex-1 items-center gap-2">
            <RouterLink v-if="row.to" :to="row.to" class="cursor-pointer truncate hover:underline">
              {{ row.label }}
            </RouterLink>
            <a
              v-else-if="row.href"
              :href="row.href"
              target="_blank"
              rel="noopener noreferrer"
              class="cursor-pointer truncate hover:underline"
            >
              {{ row.label }}
              <span class="sr-only">{{ $t('common.opens_in_new_window') }}</span>
            </a>
            <span v-else class="truncate">{{ row.label }}</span>
            <NeTooltip trigger-event="mouseenter focus" placement="auto" class="flex shrink-0">
              <template #content>
                <i18n-t
                  v-if="row.legacy"
                  keypath="licenses.legacy_tooltip"
                  tag="span"
                  scope="global"
                >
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
            </NeTooltip>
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
