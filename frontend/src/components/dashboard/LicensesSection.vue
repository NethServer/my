<!--
  Copyright (C) 2026 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import { useQuery } from '@pinia/colada'
import { computed } from 'vue'
import DashboardSection from '@/components/dashboard/DashboardSection.vue'
import ProductLicenseCards from '@/components/licenses/ProductLicenseCards.vue'
import { hasLicenses } from '@/lib/licenses'
import { getSystemsTotal, SYSTEMS_TOTAL_KEY } from '@/lib/systems/systems'
import { useLoginStore } from '@/stores/login'

const loginStore = useLoginStore()

const { state: systemsTotal } = useQuery({
  key: [SYSTEMS_TOTAL_KEY],
  enabled: () => !!loginStore.jwtToken,
  query: getSystemsTotal,
})

const isLoading = computed(() => systemsTotal.value.status === 'pending')

// a company with no licenses yet, such as a new partner, has no section at all
const isShown = computed(
  () =>
    isLoading.value ||
    hasLicenses(systemsTotal.value.data?.products, systemsTotal.value.data?.legacy_products),
)
</script>

<template>
  <DashboardSection v-if="isShown" :title="$t('dashboard.licenses')">
    <div class="grid grid-cols-1 gap-x-6 gap-y-6 sm:grid-cols-2 2xl:grid-cols-4">
      <ProductLicenseCards
        :products="systemsTotal.data?.products"
        :legacy-products="systemsTotal.data?.legacy_products"
        :loading="isLoading"
      />
    </div>
  </DashboardSection>
</template>
