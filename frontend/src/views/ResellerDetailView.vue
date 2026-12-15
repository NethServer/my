<!--
  Copyright (C) 2026 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import { NeBadgeV2, NeHeading, NeInlineNotification, NeSkeleton } from '@nethesis/vue-components'
import { faServer, faBuilding } from '@fortawesome/free-solid-svg-icons'
import PageBreadcrumb from '@/components/common/PageBreadcrumb.vue'
import { useIsOwnCompany } from '@/composables/organizations/useIsOwnCompany'
import { useResellerDetail } from '@/queries/organizations/resellerDetail'
import ResellerInfoCard from '@/components/resellers/ResellerInfoCard.vue'
import OrganizationContactsCard from '@/components/organizations/OrganizationContactsCard.vue'
import LegacySystemsCard from '@/components/systems/LegacySystemsCard.vue'
import CounterCard from '@/components/common/CounterCard.vue'
import ProductLicenseCards from '@/components/licenses/ProductLicenseCards.vue'
import { hasLicenses, type LicensesScope } from '@/lib/licenses'
import { useResellerStats } from '@/queries/organizations/resellerStats'
import { faGridOne } from '@nethesis/nethesis-solid-svg-icons'
import { canReadResellers } from '@/lib/permissions'
import { computed } from 'vue'

const { state: resellerDetail } = useResellerDetail()
const isOwnCompany = useIsOwnCompany()
const { state: resellerStats } = useResellerStats()

// link to the Customers page filtered by Managed by = this reseller
const customersRoute = computed(() => {
  if (!resellerDetail.value.data) {
    return undefined
  }

  return {
    name: 'customers',
    query: {
      organization_id: resellerDetail.value.data.logto_id,
      organization_name: resellerDetail.value.data.name,
    },
  }
})

// link to the Systems page filtered by Managed by = this reseller: the
// whole subtree, the set the counter counts
const hierarchySystemsRoute = computed(() => {
  if (!resellerDetail.value.data) {
    return undefined
  }

  return {
    name: 'systems',
    query: {
      parent_organization_id: resellerDetail.value.data.logto_id,
      parent_organization_name: resellerDetail.value.data.name,
    },
  }
})

// link to the Applications page filtered by Managed by = this reseller: the
// whole subtree, the set the counter counts
const hierarchyApplicationsRoute = computed(() => {
  if (!resellerDetail.value.data) {
    return undefined
  }

  return {
    name: 'applications',
    query: {
      parent_organization_id: resellerDetail.value.data.logto_id,
      parent_organization_name: resellerDetail.value.data.name,
    },
  }
})

// the licenses of the whole subtree, as the counters above them
const licensesScope = computed((): LicensesScope | undefined => {
  if (!resellerDetail.value.data) {
    return undefined
  }

  return {
    organizationId: resellerDetail.value.data.logto_id,
    organizationName: resellerDetail.value.data.name,
    hierarchy: true,
  }
})
</script>

<template>
  <div>
    <!-- no list to go back to from the user's own company -->
    <PageBreadcrumb
      v-if="!isOwnCompany"
      :section="$t('resellers.title')"
      :to="canReadResellers() ? '/resellers' : undefined"
      :current="resellerDetail.data?.name"
      :loading="resellerDetail.status === 'pending'"
    />
    <!-- get reseller detail error notification -->
    <NeInlineNotification
      v-if="resellerDetail.status === 'error'"
      kind="error"
      :title="$t('reseller_detail.cannot_retrieve_reseller_detail')"
      :description="resellerDetail.error.message"
      class="mb-6"
    />
    <NeSkeleton v-else-if="resellerDetail.status === 'pending'" size="lg" class="mb-9 w-xs" />
    <div class="mb-7 flex flex-wrap items-center gap-4">
      <NeHeading tag="h3">
        {{ resellerDetail.data?.name }}
      </NeHeading>
      <NeBadgeV2 v-if="isOwnCompany && resellerDetail.data" kind="indigo">
        {{ $t('organizations.your_company') }}
      </NeBadgeV2>
    </div>
    <div class="3xl:grid-cols-4 grid grid-cols-1 gap-x-6 gap-y-6 md:grid-cols-2">
      <!-- reseller info -->
      <ResellerInfoCard class="row-span-4" />
      <!-- reseller contacts -->
      <OrganizationContactsCard
        :contacts="resellerDetail.data?.custom_data"
        :loading="resellerDetail.status === 'pending'"
        class="row-span-4"
      />
      <!-- total systems -->
      <CounterCard
        :title="$t('systems.total_systems')"
        :counter="resellerStats.data?.systems_hierarchy_count ?? 0"
        :icon="faServer"
        :loading="resellerStats.status === 'pending'"
        :to="hierarchySystemsRoute"
      />
      <!-- total legacy systems -->
      <LegacySystemsCard
        :counter="resellerStats.data?.legacy_systems_hierarchy_count ?? 0"
        :loading="resellerStats.status === 'pending'"
      />
      <!-- total applications -->
      <CounterCard
        :title="$t('applications.total_applications')"
        :counter="resellerStats.data?.applications_hierarchy_count ?? 0"
        :icon="faGridOne"
        :loading="resellerStats.status === 'pending'"
        :to="hierarchyApplicationsRoute"
      />
      <!-- customers -->
      <CounterCard
        :title="$t('customers.title')"
        :counter="resellerStats.data?.customers_count ?? 0"
        :icon="faBuilding"
        :loading="resellerStats.status === 'pending'"
        :to="customersRoute"
      />
    </div>
    <!-- licenses: mounted once loaded, so that no card appears and then leaves -->
    <div
      v-if="
        resellerStats.status === 'success' &&
        hasLicenses(
          resellerStats.data.products_hierarchy,
          resellerStats.data.legacy_products_hierarchy,
        )
      "
      class="3xl:grid-cols-4 mt-6 grid grid-cols-1 gap-x-6 gap-y-6 md:grid-cols-2"
    >
      <ProductLicenseCards
        :products="resellerStats.data.products_hierarchy"
        :legacy-products="resellerStats.data.legacy_products_hierarchy"
        :scope="licensesScope"
      />
    </div>
  </div>
</template>
