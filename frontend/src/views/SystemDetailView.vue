<!--
  Copyright (C) 2025 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import {
  NeBadgeV2,
  NeHeading,
  NeInlineNotification,
  NeSkeleton,
  NeSplitButton,
  NeTabs,
  NeTooltip,
} from '@nethesis/vue-components'
import { FontAwesomeIcon } from '@fortawesome/vue-fontawesome'
import { faArrowUpRightFromSquare, faCircleInfo } from '@fortawesome/free-solid-svg-icons'
import PageBreadcrumb from '@/components/common/PageBreadcrumb.vue'
import OrganizationLink from '@/components/organizations/OrganizationLink.vue'
import OrganizationIcon from '@/components/organizations/OrganizationIcon.vue'
import { getOrganizationBadgeClasses } from '@/lib/organizations/organizations'
import { canManageSystems, canReadAddons, canReadSystems } from '@/lib/permissions'
import { useSystemDetail } from '@/queries/systems/systemDetail'
import { useTabs } from '@/composables/common/useTabs'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { getPreference, savePreference } from '@nethesis/vue-components'
import type { NeSplitButtonItem, Tab } from '@nethesis/vue-components'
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
// until the first check answers, the address to open is only a guess from the
// inventory, often on the wrong port: a skeleton takes the place of the button.
// A new check keeps the previous result and the button
const isFirstReachabilityCheck = computed(
  () => isCheckingReachability.value && !reachabilityState.value.data,
)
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

// The address picked in the menu, saved for each system in the preferences of
// the user: it wins over the first one that answered while the system still
// offers it. Only the latest picks are kept, so that the preferences do not
// grow with every system an admin ever opened.
// An address is kept by its host, not by its URL: the URL carries the port that
// answered the latest check, which can change from one check to the next, while
// the user picked the host. The backend lists each host once
const UI_HOSTS_PREFERENCE = 'systemUiHosts'
const MAX_SAVED_UI_HOSTS = 100
const pickedHost = ref<string>()

const getAddressKey = (address: SystemUiAddress) => address.host.toLowerCase()

const getSavedUiHosts = (username: string): Record<string, string> =>
  getPreference(UI_HOSTS_PREFERENCE, username) ?? {}

watch(
  () => [systemDetail.value.data?.id, loginStore.userInfo?.email] as const,
  ([systemId, username]) => {
    pickedHost.value = systemId && username ? getSavedUiHosts(username)[systemId] : undefined
  },
  { immediate: true },
)

const pickHost = (host: string) => {
  pickedHost.value = host
  const systemId = systemDetail.value.data?.id
  const username = loginStore.userInfo?.email
  if (systemId && username) {
    // the latest pick goes last: ids are not numbers, so the keys keep their order
    const saved = getSavedUiHosts(username)
    delete saved[systemId]
    saved[systemId] = host
    const latest = Object.entries(saved).slice(-MAX_SAVED_UI_HOSTS)
    savePreference(UI_HOSTS_PREFERENCE, Object.fromEntries(latest), username)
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
  return label
}

// The addresses the web interface may answer at, such as each WAN of a
// MultiWAN firewall: the button opens the one picked in the menu, else the
// first one that answered
const uiAddresses = computed(() => reachabilityState.value.data?.addresses ?? [])

const findAddress = (key: string | undefined) =>
  key ? uiAddresses.value.find((address) => getAddressKey(address) === key) : undefined

const currentAddress = computed(
  () =>
    findAddress(pickedHost.value) ??
    uiAddresses.value.find((address) => address.url === openSystemUrl.value),
)

const currentUrl = computed(() => currentAddress.value?.url || openSystemUrl.value)

const addressItems = computed((): NeSplitButtonItem[] => {
  if (uiAddresses.value.length < 2) {
    return []
  }
  return uiAddresses.value.map((address) => ({
    id: getAddressKey(address),
    label: getAddressLabel(address),
    description: address.reachable ? undefined : t('system_detail.address_not_reachable'),
  }))
})

// The hint before the open button: the state of the address, when there is
// one to tell, then where the button takes the address from. The second part
// shows at all times, so that users learn the Web interface URL of the edit
// drawer changes what the button opens
const openSystemHintStatus = computed(() => {
  if (isOpenSystemDisabled.value) {
    return t('system_detail.system_address_unknown')
  }
  if (isNotReachableWarningShown.value) {
    return t('system_detail.system_not_reachable')
  }
  return ''
})

// where the button takes the address from, before the sentence on the field
const openSystemHintSource = computed(() => {
  if (isOpenSystemDisabled.value || systemDetail.value.data?.ui_url) {
    return ''
  }
  return uiAddresses.value.length > 1
    ? t('system_detail.open_system_inventory_addresses')
    : t('system_detail.open_system_inventory_address')
})

// the sentence on the Web interface URL, with the action that opens the drawer
const openSystemHintUiUrlKey = computed(() => {
  // no address yet: the field is not offered in the edit drawer until the
  // product is known
  if (isOpenSystemDisabled.value) {
    return 'system_detail.system_address_unknown_ui_url'
  }
  const isCustomUrl = !!systemDetail.value.data?.ui_url
  if (canEditSystemUiUrl.value) {
    return isCustomUrl
      ? 'system_detail.open_system_custom_url'
      : 'system_detail.open_system_set_ui_url'
  }
  return isCustomUrl
    ? 'system_detail.open_system_custom_url_read_only'
    : 'system_detail.open_system_set_ui_url_read_only'
})

// the sentences before the one on the field, with the space that separates
// them from it: the template would drop a trailing space
const openSystemHintPrefix = computed(() => {
  const prefix = [openSystemHintStatus.value, openSystemHintSource.value].filter(Boolean).join(' ')
  return prefix ? `${prefix} ` : ''
})

// the whole hint as plain text, the name of the icon button
const openSystemHint = computed(
  () =>
    openSystemHintPrefix.value +
    t(openSystemHintUiUrlKey.value, { editSystem: t('systems.edit_system') }),
)

const openSystem = (key: string | undefined) => {
  const target = findAddress(key)?.url || currentUrl.value
  if (target) {
    openUrl(target)
  }
}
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
        <!-- open system button. The hint, always shown, sits on the icon before
             it, not on the button: a disabled button takes no focus, so its own
             tooltip would be out of reach of the keyboard. The text is also the
             name of the icon button, so the tooltip does not describe it a
             second time -->
        <span v-if="isCheckingReachability" class="sr-only" role="status">
          {{ $t('system_detail.checking_reachability') }}
        </span>
        <NeTooltip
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
              <span class="sr-only">{{ openSystemHint }}</span>
            </button>
          </template>
          <template #content>
            <p id="open-system-hint">
              {{ openSystemHintPrefix }}
              <i18n-t :keypath="openSystemHintUiUrlKey" tag="span" scope="global">
                <!-- described by the whole hint, as its own text names only
                     the drawer -->
                <template #editSystem>
                  <TooltipActionButton
                    aria-describedby="open-system-hint"
                    @click="isEditSystemDrawerShown = true"
                  >
                    {{ $t('systems.edit_system') }}
                  </TooltipActionButton>
                </template>
              </i18n-t>
            </p>
          </template>
        </NeTooltip>
        <!-- the main part opens the address in use, the menu lists them all -->
        <!-- as wide as the button, which takes its place once the check answers -->
        <NeSkeleton v-if="isFirstReachabilityCheck" size="lg" class="w-52" />
        <NeSplitButton
          v-else
          :model-value="currentAddress ? getAddressKey(currentAddress) : undefined"
          :items="addressItems"
          kind="primary"
          :disabled="isOpenSystemDisabled"
          :open-menu-aria-label="$t('system_detail.choose_address')"
          class="shrink-0"
          @update:model-value="pickHost($event)"
          @click="openSystem($event)"
        >
          <template #prefix>
            <FontAwesomeIcon :icon="faArrowUpRightFromSquare" aria-hidden="true" />
          </template>
          {{ openSystemLabel }}
        </NeSplitButton>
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
