<!--
  Copyright (C) 2026 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import { NeBadgeV2, NeHeading, NeInlineNotification, NeSkeleton } from '@nethesis/vue-components'
import { faCity, faServer } from '@fortawesome/free-solid-svg-icons'
import PageBreadcrumb from '@/components/common/PageBreadcrumb.vue'
import { useIsOwnCompany } from '@/composables/organizations/useIsOwnCompany'
import { useDistributorDetail } from '@/queries/organizations/distributorDetail'
import DistributorInfoCard from '@/components/distributors/DistributorInfoCard.vue'
import OrganizationContactsCard from '@/components/organizations/OrganizationContactsCard.vue'
import LegacySystemsCard from '@/components/systems/LegacySystemsCard.vue'
import CounterCard from '@/components/common/CounterCard.vue'
import ProductLicenseCards from '@/components/licenses/ProductLicenseCards.vue'
import { hasLicenses, type LicensesScope } from '@/lib/licenses'
import { useDistributorStats } from '@/queries/organizations/distributorStats'
import { faGridOne } from '@nethesis/nethesis-solid-svg-icons'
import { canReadDistributors } from '@/lib/permissions'
import { computed } from 'vue'

const { state: distributorDetail } = useDistributorDetail()
const isOwnCompany = useIsOwnCompany()
const { state: distributorStats } = useDistributorStats()

// link to the Resellers page filtered by Managed by = this distributor
const resellersRoute = computed(() => {
  if (!distributorDetail.value.data) {
    return undefined
  }

  return {
    name: 'resellers',
    query: {
      organization_id: distributorDetail.value.data.logto_id,
      organization_name: distributorDetail.value.data.name,
    },
  }
})

// link to the Systems page filtered by Managed by = this distributor: the
// whole subtree, the set the counter counts
const hierarchySystemsRoute = computed(() => {
  if (!distributorDetail.value.data) {
    return undefined
  }

  return {
    name: 'systems',
    query: {
      parent_organization_id: distributorDetail.value.data.logto_id,
      parent_organization_name: distributorDetail.value.data.name,
    },
  }
})

// link to the Applications page filtered by Managed by = this distributor: the
// whole subtree, the set the counter counts
const hierarchyApplicationsRoute = computed(() => {
  if (!distributorDetail.value.data) {
    return undefined
  }

  return {
    name: 'applications',
    query: {
      parent_organization_id: distributorDetail.value.data.logto_id,
      parent_organization_name: distributorDetail.value.data.name,
    },
  }
})

// the licenses of the whole subtree, as the counters above them
const licensesScope = computed((): LicensesScope | undefined => {
  if (!distributorDetail.value.data) {
    return undefined
  }

  return {
    organizationId: distributorDetail.value.data.logto_id,
    organizationName: distributorDetail.value.data.name,
    hierarchy: true,
  }
})
</script>

<template>
  <div>
    <!-- no list to go back to from the user's own company -->
    <PageBreadcrumb
      v-if="!isOwnCompany"
      :section="$t('distributors.title')"
      :to="canReadDistributors() ? '/distributors' : undefined"
      :current="distributorDetail.data?.name"
      :loading="distributorDetail.status === 'pending'"
    />
    <!-- get distributor detail error notification -->
    <NeInlineNotification
      v-if="distributorDetail.status === 'error'"
      kind="error"
      :title="$t('distributor_detail.cannot_retrieve_distributor_detail')"
      :description="distributorDetail.error.message"
      class="mb-6"
    />
    <NeSkeleton v-else-if="distributorDetail.status === 'pending'" size="lg" class="mb-9 w-xs" />
    <div class="mb-7 flex flex-wrap items-center gap-4">
      <NeHeading tag="h3">
        {{ distributorDetail.data?.name }}
      </NeHeading>
      <NeBadgeV2 v-if="isOwnCompany && distributorDetail.data" kind="indigo">
        {{ $t('organizations.your_company') }}
      </NeBadgeV2>
    </div>
    <div class="3xl:grid-cols-4 grid grid-cols-1 gap-x-6 gap-y-6 md:grid-cols-2">
      <!-- distributor info -->
      <DistributorInfoCard class="row-span-4" />
      <!-- distributor contacts -->
      <OrganizationContactsCard
        :contacts="distributorDetail.data?.custom_data"
        :loading="distributorDetail.status === 'pending'"
        class="row-span-4"
      />
      <!-- total systems -->
      <CounterCard
        :title="$t('systems.total_systems')"
        :counter="distributorStats.data?.systems_hierarchy_count ?? 0"
        :icon="faServer"
        :loading="distributorStats.status === 'pending'"
        :to="hierarchySystemsRoute"
      />
      <!-- total legacy systems -->
      <LegacySystemsCard
        :counter="distributorStats.data?.legacy_systems_hierarchy_count ?? 0"
        :loading="distributorStats.status === 'pending'"
      />
      <!-- total applications -->
      <CounterCard
        :title="$t('applications.total_applications')"
        :counter="distributorStats.data?.applications_hierarchy_count ?? 0"
        :icon="faGridOne"
        :loading="distributorStats.status === 'pending'"
        :to="hierarchyApplicationsRoute"
      />
      <!-- resellers -->
      <CounterCard
        :title="$t('resellers.title')"
        :counter="distributorStats.data?.resellers_count ?? 0"
        :icon="faCity"
        :loading="distributorStats.status === 'pending'"
        :to="resellersRoute"
      />
    </div>
    <!-- licenses: mounted once loaded, so that no card appears and then leaves -->
    <div
      v-if="
        distributorStats.status === 'success' &&
        hasLicenses(
          distributorStats.data.products_hierarchy,
          distributorStats.data.legacy_products_hierarchy,
        )
      "
      class="3xl:grid-cols-4 mt-6 grid grid-cols-1 gap-x-6 gap-y-6 md:grid-cols-2"
    >
      <ProductLicenseCards
        :products="distributorStats.data.products_hierarchy"
        :legacy-products="distributorStats.data.legacy_products_hierarchy"
        :scope="licensesScope"
      />
    </div>
  </div>
</template>
