<!--
  Copyright (C) 2025 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import {
  NeBadgeV2,
  NeButton,
  NeDropdown,
  NeHeading,
  NeInlineNotification,
  NeSkeleton,
  NeSpinner,
  NeTabs,
  NeTooltip,
} from '@nethesis/vue-components'
import { FontAwesomeIcon } from '@fortawesome/vue-fontawesome'
import {
  faArrowUpRightFromSquare,
  faChevronDown,
  faCircleInfo,
} from '@fortawesome/free-solid-svg-icons'
import PageBreadcrumb from '@/components/common/PageBreadcrumb.vue'
import OrganizationLink from '@/components/organizations/OrganizationLink.vue'
import OrganizationIcon from '@/components/organizations/OrganizationIcon.vue'
import { getOrganizationBadgeClasses } from '@/lib/organizations/organizations'
import { canManageSystems, canReadAddons, canReadSystems } from '@/lib/permissions'
import { useSystemDetail } from '@/queries/systems/systemDetail'
import { useTabs } from '@/composables/useTabs'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { NeDropdownItem, Tab } from '@nethesis/vue-components'
import SystemOverviewPanel from '@/components/systems/SystemOverviewPanel.vue'
import SystemHardwarePanel from '@/components/systems/SystemHardwarePanel.vue'
import SystemChangeHistoryPanel from '@/components/systems/SystemChangeHistoryPanel.vue'
import SystemBackupsPanel from '@/components/systems/SystemBackupsPanel.vue'
import SystemAlertsPanel from '@/components/systems/SystemAlertsPanel.vue'
import SystemAddonsPanel from '@/components/systems/SystemAddonsPanel.vue'
import SystemFavoriteToggle from '@/components/systems/SystemFavoriteToggle.vue'
import { useLatestInventory } from '@/queries/systems/latestInventory'
import { getDefaultUiUrl, getProductName, type SystemUiAddress } from '@/lib/systems/systems'
import CreateOrEditSystemDrawer from '@/components/systems/CreateOrEditSystemDrawer.vue'
import TooltipActionButton from '@/components/common/TooltipActionButton.vue'
import { useSystemReachability } from '@/queries/systems/systemReachability'
import { useLoginStore } from '@/stores/login'

const { t } = useI18n()
const loginStore = useLoginStore()
const { state: systemDetail } = useSystemDetail()
const { state: latestInventory } = useLatestInventory()
const { state: reachabilityState, asyncStatus: reachabilityAsyncStatus } = useSystemReachability()

// Add-ons are only listed to companies allowed to see what they hold; every
// other tab is available to anyone who can read the system.
const tabsConfig = computed((): Tab[] => {
  const tabs: Tab[] = [
    { name: 'overview', label: t('system_detail.overview') },
    { name: 'hardware', label: t('system_detail.hardware') },
    { name: 'change_history', label: t('system_detail.change_history') },
    { name: 'alert_history', label: t('alerts.title') },
    { name: 'backups', label: t('backups.title') },
  ]

  if (canReadAddons()) {
    tabs.push({ name: 'addons', label: t('addons.title') })
  }
  return tabs
})

const { tabs, selectedTab } = useTabs(tabsConfig)

const isCheckingReachability = computed(() => reachabilityAsyncStatus.value === 'loading')
const isEditSystemDrawerShown = ref(false)

// The address to open: the one that answered the check, else the custom or the
// default one. The check runs from the My server, so a system it cannot reach
// may still open from the user's network: the button stays enabled, and only
// an unknown address, before the first inventory, disables it.
const openSystemUrl = computed(() => {
  const system = systemDetail.value.data
  return (
    reachabilityState.value.data?.url ||
    system?.ui_url ||
    getDefaultUiUrl(system?.type, system?.fqdn)
  )
})
const isOpenSystemDisabled = computed(() => !openSystemUrl.value)
const isNotReachableWarningShown = computed(
  () =>
    !!openSystemUrl.value &&
    reachabilityState.value.status === 'success' &&
    !reachabilityState.value.data.reachable,
)

// the address can be changed from the edit drawer, which offers it once the
// product is known
const canEditSystemUiUrl = computed(() => {
  const system = systemDetail.value.data
  return (
    canManageSystems() &&
    system?.status !== 'deleted' &&
    !!getDefaultUiUrl(system?.type, system?.fqdn)
  )
})

// the product, known from the inventory: a system that never sent one has no
// type yet, and gets the generic label
const openSystemLabel = computed(() => {
  const type = systemDetail.value.data?.type
  return type
    ? t('system_detail.open_product', { product: getProductName(type) })
    : t('system_detail.open_system')
})

const openUrl = (url: string) => {
  window.open(url, '_blank', 'noopener')
}

const openSystem = () => {
  if (openSystemUrl.value) {
    openUrl(openSystemUrl.value)
  }
}

const getAddressLabel = (address: SystemUiAddress) => {
  let label = address.host
  if (address.source === 'fqdn') {
    label = t('system_detail.address_hostname', { host: address.host })
  } else if (address.source === 'public_ip') {
    label = t('system_detail.address_public_ip', { host: address.host })
  } else if (address.source === 'wan') {
    label = t('system_detail.address_wan', {
      host: address.host,
      interface: address.interface || '',
    })
  }
  return address.reachable ? label : t('system_detail.address_not_reachable', { address: label })
}

// The other addresses the web interface may answer at, such as each WAN of a
// MultiWAN firewall: the button opens the first one that answered
const otherAddressItems = computed((): NeDropdownItem[] => {
  const addresses = reachabilityState.value.data?.addresses ?? []
  return addresses
    .filter((address) => address.url !== openSystemUrl.value)
    .map((address) => ({
      id: address.url,
      label: getAddressLabel(address),
      action: () => openUrl(address.url),
    }))
})
</script>

<template>
  <div>
    <PageBreadcrumb
      :section="$t('systems.title')"
      :to="canReadSystems() ? '/systems' : undefined"
      :current="systemDetail.data?.name"
      :loading="systemDetail.status === 'pending'"
    />
    <!-- get system detail error notification -->
    <NeInlineNotification
      v-if="systemDetail.status === 'error'"
      kind="error"
      :title="$t('system_detail.cannot_retrieve_system_detail')"
      :description="systemDetail.error.message"
      class="mb-6"
    />
    <NeSkeleton v-else-if="systemDetail.status === 'pending'" size="lg" class="mb-9 w-xs" />
    <div v-else class="flex items-start justify-between gap-4">
      <div class="mb-7 flex flex-wrap items-center gap-4">
        <div class="flex items-center gap-1">
          <NeHeading tag="h3">
            {{ systemDetail.data?.name }}
          </NeHeading>
          <SystemFavoriteToggle
            v-if="systemDetail.data"
            :system-id="systemDetail.data.id"
            :system-name="systemDetail.data.name"
            :is-favorite="systemDetail.data.is_favorite"
            large
          />
        </div>
        <!-- owning company -->
        <NeBadgeV2
          v-if="systemDetail.data?.organization"
          kind="custom"
          :custom-kind-classes="getOrganizationBadgeClasses(systemDetail.data.organization.type)"
        >
          <div class="flex items-center gap-1.5">
            <OrganizationIcon
              :org-type="systemDetail.data.organization.type"
              variant="plain"
              size="sm"
              :colored="false"
            />
            <OrganizationLink :organization="systemDetail.data.organization" />
          </div>
        </NeBadgeV2>
      </div>
      <div class="flex shrink-0 items-center gap-2">
        <!-- open system button. A reason or a warning sits on the icon before
             it, not on the button: a disabled button takes no focus, so its own
             tooltip would be out of reach of the keyboard. The text is also the
             name of the icon button, so the tooltip does not describe it a
             second time -->
        <template v-if="isCheckingReachability">
          <NeSpinner color="white" />
          <span class="sr-only" role="status">{{ $t('system_detail.checking_reachability') }}</span>
        </template>
        <NeTooltip
          v-if="isOpenSystemDisabled"
          class="flex"
          placement="left"
          trigger-event="mouseenter focus"
          :tippy-props="{ aria: { content: null } }"
        >
          <template #trigger>
            <button type="button" class="inline-flex">
              <FontAwesomeIcon
                :icon="faCircleInfo"
                class="size-4 text-indigo-500 dark:text-indigo-300"
                aria-hidden="true"
              />
              <span class="sr-only">{{ $t('system_detail.system_address_unknown') }}</span>
            </button>
          </template>
          <template #content>{{ $t('system_detail.system_address_unknown') }}</template>
        </NeTooltip>
        <NeTooltip
          v-else-if="isNotReachableWarningShown"
          class="flex"
          placement="left"
          trigger-event="mouseenter focus"
          :tippy-props="{ aria: { content: null } }"
        >
          <template #trigger>
            <button type="button" class="inline-flex">
              <FontAwesomeIcon
                :icon="faCircleInfo"
                class="size-4 text-indigo-500 dark:text-indigo-300"
                aria-hidden="true"
              />
              <span class="sr-only">{{ $t('system_detail.system_not_reachable') }}</span>
            </button>
          </template>
          <template #content>
            <p id="system-not-reachable-hint">
              {{ $t('system_detail.system_not_reachable') }}
              <i18n-t
                v-if="canEditSystemUiUrl"
                keypath="system_detail.system_not_reachable_edit"
                tag="span"
                scope="global"
              >
                <!-- described by the whole hint, which the icon button names
                     only in part -->
                <template #editSystem>
                  <TooltipActionButton
                    aria-describedby="system-not-reachable-hint"
                    @click="isEditSystemDrawerShown = true"
                  >
                    {{ $t('systems.edit_system') }}
                  </TooltipActionButton>
                </template>
              </i18n-t>
            </p>
          </template>
        </NeTooltip>
        <!-- split button: the main part opens the address that answered,
             the chevron lists the others. The library has no split button:
             the chevron is a span inside the menu button of NeDropdown, so
             that no button sits inside another, styled as a primary NeButton -->
        <div class="flex shrink-0">
          <NeButton
            kind="primary"
            :disabled="isOpenSystemDisabled"
            :class="['shrink-0', { 'rounded-r-none': otherAddressItems.length }]"
            @click="openSystem()"
          >
            <template #prefix>
              <FontAwesomeIcon :icon="faArrowUpRightFromSquare" aria-hidden="true" />
            </template>
            {{ openSystemLabel }}
          </NeButton>
          <NeDropdown
            v-if="otherAddressItems.length"
            :items="otherAddressItems"
            align-to-right
            :open-menu-aria-label="$t('system_detail.other_addresses')"
            class="[&>button]:outline-hidden"
          >
            <template #button>
              <span
                class="bg-primary-700 hover:bg-primary-800 dark:bg-primary-500 dark:hover:bg-primary-300 in-focus-visible:ring-primary-500 dark:in-focus-visible:ring-primary-300 dark:in-focus-visible:ring-offset-primary-950 flex items-center rounded-r-md border-l border-white/40 px-2 py-1.5 text-white shadow-sm transition-colors duration-200 in-focus-visible:ring-2 in-focus-visible:ring-offset-2 dark:border-gray-950/40 dark:text-gray-950"
              >
                <span class="flex h-5 items-center">
                  <FontAwesomeIcon :icon="faChevronDown" class="size-4" aria-hidden="true" />
                </span>
              </span>
            </template>
          </NeDropdown>
        </div>
      </div>
    </div>
    <!-- no inventory notification -->
    <NeInlineNotification
      v-if="latestInventory.status === 'success' && !latestInventory.data"
      kind="warning"
      :title="$t('system_detail.no_inventory_available')"
      :description="$t('system_detail.no_inventory_available_description')"
      class="mb-4"
    />
    <!-- The tab list is not final until permissions are in: NeTabs falls back
         to the first tab when the selected one is missing, which would turn a
         ?tab=addons deep link into ?tab=overview on a cold load. -->
    <NeSkeleton v-if="loginStore.loadingUserInfo" size="sm" class="mb-8 w-md" />
    <NeTabs
      v-else
      :tabs="tabs"
      :selected="selectedTab"
      :sr-tabs-label="t('ne_tabs.tabs')"
      :sr-select-tab-label="t('ne_tabs.select_a_tab')"
      class="mb-8"
      @select-tab="selectedTab = $event"
    />
    <SystemOverviewPanel v-if="selectedTab === 'overview'" />
    <SystemHardwarePanel v-else-if="selectedTab === 'hardware'" />
    <SystemChangeHistoryPanel v-else-if="selectedTab === 'change_history'" />
    <SystemAlertsPanel v-else-if="selectedTab === 'alert_history'" />
    <SystemBackupsPanel v-else-if="selectedTab === 'backups'" />
    <SystemAddonsPanel v-else-if="selectedTab === 'addons'" />
    <CreateOrEditSystemDrawer
      :is-shown="isEditSystemDrawerShown"
      :current-system="systemDetail.data"
      focus-field="ui_url"
      @close="isEditSystemDrawerShown = false"
    />
  </div>
</template>
