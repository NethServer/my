<!--
  Copyright (C) 2025 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import { withDangerItemsLast } from '@/lib/common'
import { PAGE_SIZE_OPTIONS } from '@/lib/tablePageSize'
import {
  faMagnifyingGlass,
  faTrash,
  faServer,
  faEye,
  faPenToSquare,
  faFilePdf,
  faFileCsv,
  faKey,
  faRotateLeft,
  faCirclePause,
  faCirclePlay,
  faBomb,
  faTriangleExclamation,
  faStar,
} from '@fortawesome/free-solid-svg-icons'
import { FontAwesomeIcon } from '@fortawesome/vue-fontawesome'
import {
  NeTable,
  NeTableHead,
  NeTableHeadCell,
  NeTableBody,
  NeTableRow,
  NeTableCell,
  NePaginator,
  NeButton,
  NeEmptyState,
  NeInlineNotification,
  NeTextInput,
  NeDropdown,
  type SortEvent,
  NeSortDropdown,
  type NeDropdownFilterV2Option,
  NeDropdownFilterV2,
  NeMultiselectCombobox,
  NeRadioSelection,
  type NeMultiselectComboboxOption,
  NeTooltip,
  type NeDropdownItem,
  formatRelativeTime,
} from '@nethesis/vue-components'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { savePageSizeToStorage } from '@/lib/tablePageSize'
import { canManageSystems, canDestroySystems, canSeeDeletedObjects } from '@/lib/permissions'
import { useSystems } from '@/queries/systems/systems'
import { useSetSystemFavorite } from '@/queries/systems/favoriteSystems'
import { useLoginStore } from '@/stores/login'
import {
  exportSystem,
  getProductName,
  SYSTEMS_TABLE_ID,
  type System,
  type SystemSortBy,
} from '@/lib/systems/systems'
import router from '@/router'
import CreateOrEditSystemDrawer from './CreateOrEditSystemDrawer.vue'
import DeleteSystemModal from './DeleteSystemModal.vue'
import { useSystemFilters } from '@/queries/systems/systemFilters'
import { buildVersionFilterOptions } from '@/lib/systems/systemFilters'
import RegenerateSecretModal from './RegenerateSecretModal.vue'
import SecretRegeneratedModal from './SecretRegeneratedModal.vue'
import ClickToCopy from '../common/ClickToCopy.vue'
import RestoreSystemModal from './RestoreSystemModal.vue'
import SuspendSystemModal from './SuspendSystemModal.vue'
import ReactivateSystemModal from './ReactivateSystemModal.vue'
import DestroySystemModal from './DestroySystemModal.vue'
import SystemStatusIcon from './SystemStatusIcon.vue'
import UpdateAvailableIcon from '@/components/common/UpdateAvailableIcon.vue'
import UpdatingTableContainer from '@/components/common/UpdatingTableContainer.vue'
import OrganizationDropdownFilter from '@/components/organizations/OrganizationDropdownFilter.vue'
import {
  canSeeParentOfCustomers,
  getManagedBy,
  isUserCustomer,
} from '@/lib/organizations/organizations.ts'
import OrganizationIconAndLink from '../organizations/OrganizationIconAndLink.vue'
import ParentCompanyLink from '@/components/organizations/ParentCompanyLink.vue'
import SystemLogoAndLink from './SystemLogoAndLink.vue'
import SystemFavoriteToggle from './SystemFavoriteToggle.vue'
import NotesIcon from '@/components/common/NotesIcon.vue'
import AllFiltersButton from '@/components/common/AllFiltersButton.vue'
import AllFiltersDrawer from '@/components/common/AllFiltersDrawer.vue'
import FilterCheckboxCards from '@/components/common/FilterCheckboxCards.vue'
import OrganizationMultiselectCombobox from '@/components/organizations/OrganizationMultiselectCombobox.vue'
import { useMultiselectComboboxLabels } from '@/composables/common/useMultiselectComboboxLabels'

const { isShownCreateSystemDrawer = false } = defineProps<{
  isShownCreateSystemDrawer: boolean
}>()

const emit = defineEmits(['close-drawer'])

const { t, locale } = useI18n()
const {
  state,
  asyncStatus,
  pageNum,
  pageSize,
  textFilter,
  productFilter,
  versionFilter,
  statusFilter,
  organizationFilter,
  parentOrganizationFilter,
  addonFilter,
  favoriteFilter,
  favoritesOnly,
  debouncedTextFilter,
  sortBy,
  sortDescending,
  areDefaultFiltersApplied,
  resetFilters,
  resetStatusFilter,
} = useSystems()
const { state: systemFiltersState } = useSystemFilters()
const { mutate: setSystemFavorite } = useSetSystemFavorite()
const loginStore = useLoginStore()

const currentSystem = ref<System | undefined>()
const isShownCreateOrEditSystemDrawer = ref(false)
const isShownDeleteSystemModal = ref(false)
const isShownRestoreSystemModal = ref(false)
const isShownRegenerateSecretModal = ref(false)
const isShownSecretRegeneratedModal = ref(false)
const isShownSuspendSystemModal = ref(false)
const isShownReactivateSystemModal = ref(false)
const isShownDestroySystemModal = ref(false)
const newSecret = ref<string>('')

// computed: whether the deleted ones are shown is known only once the user
// info has loaded, which can be after the table mounts
const statusFilterOptions = computed<NeDropdownFilterV2Option[]>(() => [
  {
    id: 'active',
    label: t('systems.status_active'),
  },
  {
    id: 'inactive',
    label: t('systems.status_inactive'),
  },
  {
    id: 'unknown',
    label: t('systems.status_unknown'),
  },
  {
    id: 'suspended',
    label: t('common.suspended'),
  },
  ...(canSeeDeletedObjects() ? [{ id: 'deleted', label: t('systems.status_deleted') }] : []),
])

const favoriteFilterOptions = ref<NeDropdownFilterV2Option[]>([
  { id: 'all', label: t('systems.all_systems') },
  { id: 'favorites', label: t('systems.favorites_only') },
])

const systemsPage = computed(() => {
  return state.value.data?.systems
})

const pagination = computed(() => {
  return state.value.data?.pagination
})

const productFilterOptions = computed(() => {
  if (!systemFiltersState.value.data || !systemFiltersState.value.data.products) {
    return []
  } else {
    return systemFiltersState.value.data.products.map((productId) => ({
      id: productId,
      label: getProductName(productId),
    }))
  }
})

const versionFilterOptions = computed(() => {
  if (!systemFiltersState.value.data || !systemFiltersState.value.data.versions) {
    return []
  } else {
    if (productFilter.value.length === 0) {
      // no product selected, show all versions
      return buildVersionFilterOptions(systemFiltersState.value.data.versions)
    }

    // filter versions based on selected products
    const selectedProductIds = productFilter.value.map((o) => o.id)
    const productVersions = systemFiltersState.value.data.versions.filter((el) =>
      selectedProductIds.includes(el.product),
    )
    return buildVersionFilterOptions(productVersions)
  }
})

// Only the add-ons someone in the hierarchy actually holds: the endpoint
// leaves out the ones that could only ever return an empty list.
const addonFilterOptions = computed<NeDropdownFilterV2Option[]>(() => {
  if (!systemFiltersState.value.data || !systemFiltersState.value.data.addons) {
    return []
  } else {
    return systemFiltersState.value.data.addons.map((addon) => ({
      id: addon.id,
      label: addon.display_name,
    }))
  }
})

// the active filters only the drawer shows: the toolbar ones show their own count
const activeFiltersCount = computed(
  () =>
    [versionFilter, addonFilter].filter((filter) => filter.value.length > 0).length +
    Number(favoritesOnly.value),
)

const isShownAllFiltersDrawer = ref(false)

const comboboxLabels = useMultiselectComboboxLabels()

// a combobox has no groups: each version also names its product
const versionComboboxOptions = computed<NeMultiselectComboboxOption[]>(() =>
  versionFilterOptions.value.flatMap(({ group, options }) =>
    options.map((option) => ({ ...option, label: `${group} ${option.label}` })),
  ),
)

// the drawer shows Status as checkbox cards and Favorites as radio cards, which take ids
const statusCardsModel = computed({
  get: () => statusFilter.value.map((option) => option.id),
  set: (ids: string[]) => {
    statusFilter.value = ids.map((id) => ({ id, label: id }))
  },
})

const favoriteRadioModel = computed({
  get: () => favoriteFilter.value[0]?.id ?? 'all',
  set: (id: string) => {
    favoriteFilter.value = [{ id, label: id }]
  },
})

const isNoDataEmptyStateShown = computed(() => {
  return (
    !systemsPage.value?.length && state.value.status === 'success' && areDefaultFiltersApplied.value
  )
})

const isNoMatchEmptyStateShown = computed(() => {
  return (
    !systemsPage.value?.length &&
    state.value.status === 'success' &&
    !areDefaultFiltersApplied.value
  )
})

const noEmptyStateShown = computed(() => {
  return !isNoDataEmptyStateShown.value && !isNoMatchEmptyStateShown.value
})

watch(
  () => isShownCreateSystemDrawer,
  () => {
    if (isShownCreateSystemDrawer) {
      showCreateSystemDrawer()
    }
  },
  { immediate: true },
)

// reset version filter when product filter changes. Compare the ids, not the
// array: the Product combobox of the drawer emits an equal copy when it mounts,
// and that cleared the version chosen before
watch(
  () => productFilter.value.map((option) => option.id).join(),
  () => {
    versionFilter.value = []
  },
)

function showCreateSystemDrawer() {
  currentSystem.value = undefined
  isShownCreateOrEditSystemDrawer.value = true
}

function showEditSystemDrawer(system: System) {
  currentSystem.value = system
  isShownCreateOrEditSystemDrawer.value = true
}

function showDeleteSystemModal(system: System) {
  currentSystem.value = system
  isShownDeleteSystemModal.value = true
}

function showRestoreSystemModal(system: System) {
  currentSystem.value = system
  isShownRestoreSystemModal.value = true
}

function showRegenerateSecretModal(system: System) {
  currentSystem.value = system
  isShownRegenerateSecretModal.value = true
}

function showSuspendSystemModal(system: System) {
  currentSystem.value = system
  isShownSuspendSystemModal.value = true
}

function showReactivateSystemModal(system: System) {
  currentSystem.value = system
  isShownReactivateSystemModal.value = true
}

function showDestroySystemModal(system: System) {
  currentSystem.value = system
  isShownDestroySystemModal.value = true
}

function onCloseDrawer() {
  isShownCreateOrEditSystemDrawer.value = false
  emit('close-drawer')
}

function getKebabMenuItems(system: System) {
  const items: NeDropdownItem[] = []
  const canManage = canManageSystems()
  const isDeleted = system.status === 'deleted'

  if (canManage && !isDeleted) {
    items.push({
      id: 'editSystem',
      label: t('common.edit'),
      icon: faPenToSquare,
      action: () => showEditSystemDrawer(system),
    })
  }

  // a deleted system cannot be starred, and favorites belong to the real
  // account: the star tells the impersonator why, the menu just omits it
  if (!isDeleted && !loginStore.isImpersonating) {
    items.push({
      id: 'toggleFavorite',
      label: system.is_favorite
        ? t('systems.remove_from_favorites')
        : t('systems.add_to_favorites'),
      icon: faStar,
      action: () => setSystemFavorite({ systemId: system.id, favorite: !system.is_favorite }),
    })
  }

  items.push(
    {
      id: 'exportToPdf',
      label: t('systems.export_to_pdf'),
      icon: faFilePdf,
      action: () => exportSystem(system, 'pdf'),
    },
    {
      id: 'exportToCsv',
      label: t('systems.export_to_csv'),
      icon: faFileCsv,
      action: () => exportSystem(system, 'csv'),
    },
  )

  if (canManage && !isDeleted) {
    if (system.suspended_at) {
      items.push({
        id: 'reactivateSystem',
        label: t('common.reactivate'),
        icon: faCirclePlay,
        action: () => showReactivateSystemModal(system),
      })
    } else {
      if (!system.registered_at) {
        items.push({
          id: 'regenerateSecret',
          label: t('systems.regenerate_secret'),
          icon: faKey,
          action: () => showRegenerateSecretModal(system),
        })
      }

      items.push({
        id: 'suspendSystem',
        label: t('common.suspend'),
        icon: faCirclePause,
        action: () => showSuspendSystemModal(system),
      })
    }

    items.push({
      id: 'deleteSystem',
      label: t('common.delete'),
      icon: faTrash,
      danger: true,
      action: () => showDeleteSystemModal(system),
    })
  }

  if (canManage && isDeleted) {
    items.push({
      id: 'restoreSystem',
      label: t('common.restore'),
      icon: faRotateLeft,
      action: () => showRestoreSystemModal(system),
    })
  }

  if (canDestroySystems()) {
    items.push({
      id: 'destroySystem',
      label: t('common.destroy'),
      icon: faBomb,
      danger: true,
      action: () => showDestroySystemModal(system),
    })
  }

  return withDangerItemsLast(items)
}

const onSort = (payload: SortEvent) => {
  sortBy.value = payload.key as SystemSortBy
  sortDescending.value = payload.descending
}

const goToSystemDetails = (system: System) => {
  router.push({ name: 'system_detail', params: { systemId: system.id } }).catch((error) => {
    // router.push() swallows navigation failures by default; log them so an
    // intermittent "URL changes but the page doesn't" report leaves a trace
    console.error('[goToSystemDetails]', error)
  })
}

function onSecretRegenerated(secret: string) {
  newSecret.value = secret
  isShownSecretRegeneratedModal.value = true
}

function onCloseSecretRegeneratedModal() {
  isShownSecretRegeneratedModal.value = false
  newSecret.value = ''
}
</script>

<template>
  <div>
    <!-- get systems error notification -->
    <NeInlineNotification
      v-if="state.status === 'error'"
      kind="error"
      :title="$t('systems.cannot_retrieve_systems')"
      :description="state.error.message"
      class="mb-6"
    />
    <!-- table toolbar -->
    <div class="mb-6 flex items-center gap-4">
      <div class="flex w-full items-end justify-between gap-4">
        <!-- filters -->
        <div class="flex flex-wrap items-center gap-4">
          <!-- text filter -->
          <NeTextInput
            v-model="textFilter"
            @blur="textFilter = textFilter.trim()"
            is-search
            :placeholder="$t('systems.filter_systems')"
            class="max-w-48 sm:max-w-sm"
          />
          <!-- the most used filters, also in the drawer -->
          <NeDropdownFilterV2
            v-model="productFilter"
            kind="checkbox"
            :disabled="systemFiltersState.status === 'pending'"
            :label="t('systems.product')"
            :options="productFilterOptions"
            :clear-filter-label="t('ne_dropdown_filter.clear_selection')"
            :open-menu-aria-label="t('ne_dropdown_filter.open_filter')"
            :no-options-label="t('ne_dropdown_filter.no_options')"
            :more-options-hidden-label="t('ne_dropdown_filter.more_options_hidden')"
            :clear-search-label="t('ne_dropdown_filter.clear_search')"
            :options-filter-placeholder="t('ne_dropdown_filter.options_filter_placeholder')"
          />
          <OrganizationDropdownFilter
            v-if="!isUserCustomer()"
            v-model="organizationFilter"
            :label="t('systems.organization')"
          />
          <!-- parent company filter: the distributor or reseller the system's company belongs to -->
          <OrganizationDropdownFilter
            v-if="canSeeParentOfCustomers()"
            v-model="parentOrganizationFilter"
            :organization-types="['distributor', 'reseller']"
            :label="t('organizations.parent_company')"
          />
          <!-- status filter -->
          <NeDropdownFilterV2
            v-model="statusFilter"
            kind="checkbox"
            :label="t('common.status')"
            :options="statusFilterOptions"
            :show-clear-filter="false"
            :clear-filter-label="t('ne_dropdown_filter.clear_selection')"
            :open-menu-aria-label="t('ne_dropdown_filter.open_filter')"
            :no-options-label="t('ne_dropdown_filter.no_options')"
            :more-options-hidden-label="t('ne_dropdown_filter.more_options_hidden')"
            :clear-search-label="t('ne_dropdown_filter.clear_search')"
            :custom-action-label="t('ne_dropdown_filter.reset_selection')"
            :options-filter-placeholder="t('ne_dropdown_filter.options_filter_placeholder')"
            @custom-action="resetStatusFilter"
          />
          <!-- sort dropdown -->
          <NeSortDropdown
            v-model:sort-key="sortBy"
            v-model:sort-descending="sortDescending"
            :label="t('sort.sort')"
            :options="[
              { id: 'name', label: t('systems.name') },
              { id: 'version', label: t('systems.version') },
              { id: 'fqdn', label: t('systems.fqdn') },
              { id: 'organization_name', label: t('systems.organization') },
              ...(canSeeParentOfCustomers()
                ? [{ id: 'managed_by', label: t('organizations.parent_company') }]
                : []),
              { id: 'status', label: t('systems.status') },
              { id: 'favorite', label: t('systems.favorite') },
            ]"
            :open-menu-aria-label="t('ne_dropdown.open_menu')"
            :sort-by-label="t('sort.sort_by')"
            :sort-direction-label="t('sort.direction')"
            :ascending-label="t('sort.ascending')"
            :descending-label="t('sort.descending')"
            align-to-right
          />
          <!-- every filter, in a side drawer -->
          <AllFiltersButton
            :active-count="activeFiltersCount"
            @click="isShownAllFiltersDrawer = true"
          />
          <NeButton kind="tertiary" @click="resetFilters">
            {{ t('systems.reset_filters') }}
          </NeButton>
        </div>
      </div>
    </div>
    <!-- empty state -->
    <NeEmptyState
      v-if="isNoDataEmptyStateShown"
      :title="$t('systems.no_systems')"
      :icon="faServer"
      class="bg-white dark:bg-gray-950"
    />
    <!-- no system matching filter -->
    <NeEmptyState
      v-else-if="isNoMatchEmptyStateShown"
      :title="$t('systems.no_systems_found')"
      :description="$t('common.try_changing_search_filters')"
      :icon="faMagnifyingGlass"
      class="bg-white dark:bg-gray-950"
    >
      <NeButton kind="tertiary" @click="resetFilters">
        {{ $t('systems.reset_filters') }}
      </NeButton>
    </NeEmptyState>
    <UpdatingTableContainer
      v-if="noEmptyStateShown"
      :updating="asyncStatus === 'loading' && state.status !== 'pending'"
    >
      <NeTable
        :sort-key="sortBy"
        :sort-descending="sortDescending"
        :aria-label="$t('systems.title')"
        card-breakpoint="2xl"
        :loading="state.status === 'pending'"
        :skeleton-columns="5"
        :skeleton-rows="7"
      >
        <NeTableHead>
          <NeTableHeadCell sortable column-key="name" @sort="onSort">{{
            $t('systems.name')
          }}</NeTableHeadCell>
          <NeTableHeadCell sortable column-key="version" @sort="onSort">{{
            $t('systems.version')
          }}</NeTableHeadCell>
          <NeTableHeadCell sortable column-key="fqdn" @sort="onSort">{{
            $t('systems.fqdn_ip_address')
          }}</NeTableHeadCell>
          <NeTableHeadCell sortable column-key="organization_name" @sort="onSort">{{
            $t('systems.organization')
          }}</NeTableHeadCell>
          <NeTableHeadCell
            v-if="canSeeParentOfCustomers()"
            sortable
            column-key="managed_by"
            @sort="onSort"
            >{{ $t('organizations.parent_company') }}</NeTableHeadCell
          >
          <NeTableHeadCell sortable column-key="status" @sort="onSort">{{
            $t('systems.status')
          }}</NeTableHeadCell>
          <NeTableHeadCell>
            <!-- no header for actions -->
          </NeTableHeadCell>
        </NeTableHead>
        <NeTableBody>
          <NeTableRow v-for="item in systemsPage" :key="item.id" class="group/row">
            <NeTableCell :data-label="$t('systems.name')">
              <div
                class="flex items-center gap-1"
                :class="{ 'text-tertiary-neutral': item.status === 'deleted' }"
              >
                <SystemLogoAndLink
                  :system-id="item.status === 'deleted' ? '' : item.id"
                  :system-name="item.name"
                  :system-type="item.type"
                />
                <NotesIcon v-if="item.notes?.trim()" :notes="item.notes" />
                <!-- a deleted system cannot be starred: its row has no actions but restore -->
                <SystemFavoriteToggle
                  v-if="item.status !== 'deleted'"
                  :system-id="item.id"
                  :system-name="item.name"
                  :is-favorite="item.is_favorite"
                  reveal-on-row-hover
                />
              </div>
            </NeTableCell>
            <NeTableCell :data-label="$t('systems.version')" class="wrap-anywhere">
              <div
                class="flex items-center gap-2"
                :class="{ 'text-tertiary-neutral': item.status === 'deleted' }"
              >
                {{ item.version || '-' }}
                <UpdateAvailableIcon v-if="item.update_available" />
              </div>
            </NeTableCell>
            <NeTableCell :data-label="$t('systems.fqdn_ip_address')" class="wrap-anywhere">
              <div
                class="flex flex-col items-start space-y-0.5"
                :class="{ 'text-tertiary-neutral': item.status === 'deleted' }"
              >
                <ClickToCopy v-if="item.fqdn" :text="item.fqdn" tooltip-placement="top" />
                <ClickToCopy
                  v-if="item.ipv4_address"
                  :text="item.ipv4_address"
                  tooltip-placement="bottom"
                />
                <div v-if="item.ipv6_address">
                  {{ item.ipv6_address }}
                </div>
                <div v-if="!item.fqdn && !item.ipv4_address && !item.ipv6_address">-</div>
              </div>
            </NeTableCell>
            <NeTableCell :data-label="$t('systems.organization')">
              <div :class="{ 'text-tertiary-neutral': item.status === 'deleted' }">
                <OrganizationIconAndLink
                  v-if="item.organization"
                  :organization="item.organization"
                />
                <span v-else>-</span>
              </div>
            </NeTableCell>
            <NeTableCell
              v-if="canSeeParentOfCustomers()"
              :data-label="$t('organizations.parent_company')"
            >
              <div :class="{ 'text-tertiary-neutral': item.status === 'deleted' }">
                <ParentCompanyLink
                  v-if="getManagedBy(item.organization)"
                  :parent="getManagedBy(item.organization)"
                />
                <span v-else>-</span>
              </div>
            </NeTableCell>
            <NeTableCell :data-label="$t('systems.status')">
              <div class="flex items-center gap-2">
                <template v-if="item.status">
                  <NeTooltip
                    v-if="
                      item.status === 'active' ||
                      item.status === 'inactive' ||
                      item.status === 'unknown'
                    "
                    trigger-event="mouseenter focus"
                    placement="top"
                  >
                    <template #trigger>
                      <div class="flex items-center gap-2">
                        <SystemStatusIcon :status="item.status" />
                        {{ t(`systems.status_${item.status}`) }}
                      </div>
                    </template>
                    <template #content>
                      <template v-if="item.status === 'unknown'">
                        {{ $t('system_detail.no_heartbeat_yet') }}
                      </template>
                      <template v-else>
                        {{
                          $t('system_detail.last_heartbeat_time', {
                            time: item.last_heartbeat
                              ? formatRelativeTime(new Date(item.last_heartbeat), locale)
                              : '-',
                          })
                        }}
                      </template>
                    </template>
                  </NeTooltip>
                  <template v-else>
                    <SystemStatusIcon :status="item.status" />
                    {{ t(`systems.status_${item.status}`) }}
                  </template>
                </template>
                <span v-else>-</span>
                <!-- no inventory warning (do not show for pending/unknown status) -->
                <NeTooltip
                  v-if="!item.last_inventory && item.status !== 'unknown'"
                  trigger-event="mouseenter focus"
                  placement="top"
                >
                  <template #trigger>
                    <FontAwesomeIcon
                      :icon="faTriangleExclamation"
                      class="size-4 text-amber-700 dark:text-amber-500"
                      aria-hidden="true"
                    />
                  </template>
                  <template #content>
                    {{ $t('system_detail.no_inventory_available') }}
                  </template>
                </NeTooltip>
              </div>
            </NeTableCell>
            <NeTableCell :data-label="$t('common.actions')">
              <div class="-ml-2.5 flex gap-2 2xl:ml-0 2xl:justify-end">
                <NeButton
                  v-if="item.status !== 'deleted'"
                  kind="tertiary"
                  @click="goToSystemDetails(item)"
                >
                  <template #prefix>
                    <FontAwesomeIcon :icon="faEye" class="h-4 w-4" aria-hidden="true" />
                  </template>
                  {{ $t('common.details') }}
                </NeButton>
                <!-- kebab menu -->
                <NeDropdown :items="getKebabMenuItems(item)" :align-to-right="true" />
              </div>
            </NeTableCell>
          </NeTableRow>
        </NeTableBody>
        <template #paginator>
          <NePaginator
            :current-page="pageNum"
            :total-rows="pagination?.total_count || 0"
            :page-size="pageSize"
            :page-sizes="PAGE_SIZE_OPTIONS"
            :nav-pagination-label="$t('ne_table.pagination')"
            :next-label="$t('ne_table.go_to_next_page')"
            :previous-label="$t('ne_table.go_to_previous_page')"
            :range-of-total-label="$t('ne_table.of')"
            :page-size-label="$t('ne_table.show')"
            @select-page="
              (page: number) => {
                pageNum = page
              }
            "
            @select-page-size="
              (size: number) => {
                pageSize = size
                savePageSizeToStorage(SYSTEMS_TABLE_ID, size)
              }
            "
          />
        </template>
      </NeTable>
    </UpdatingTableContainer>
    <!-- all filters drawer: every filter of the table, the toolbar ones included -->
    <AllFiltersDrawer
      :is-shown="isShownAllFiltersDrawer"
      :text-filter="debouncedTextFilter"
      :show-results-label="$t('systems.show_systems_count', pagination?.total_count ?? 0)"
      :show-results-updating-label="$t('systems.show_systems')"
      :loading="asyncStatus === 'loading'"
      :error-title="state.status === 'error' ? $t('systems.cannot_retrieve_systems') : undefined"
      :error-description="state.status === 'error' ? state.error.message : undefined"
      @close="isShownAllFiltersDrawer = false"
      @reset="resetFilters"
    >
      <!-- fields, not the dropdowns of the toolbar: the chosen values stay in sight -->
      <NeMultiselectCombobox
        v-model="productFilter"
        :label="t('systems.product')"
        :options="productFilterOptions"
        :disabled="systemFiltersState.status === 'pending'"
        v-bind="comboboxLabels"
      />
      <!-- after Product, as its options depend on it -->
      <NeMultiselectCombobox
        v-model="versionFilter"
        :label="t('systems.version')"
        :options="versionComboboxOptions"
        :disabled="systemFiltersState.status === 'pending'"
        v-bind="comboboxLabels"
      />
      <OrganizationMultiselectCombobox
        v-if="!isUserCustomer()"
        v-model="organizationFilter"
        :label="t('systems.organization')"
      />
      <OrganizationMultiselectCombobox
        v-if="canSeeParentOfCustomers()"
        v-model="parentOrganizationFilter"
        :organization-types="['distributor', 'reseller']"
        :label="t('organizations.parent_company')"
      />
      <NeMultiselectCombobox
        v-model="addonFilter"
        :label="t('addons.addon')"
        :options="addonFilterOptions"
        :disabled="systemFiltersState.status === 'pending'"
        v-bind="comboboxLabels"
      />
      <FilterCheckboxCards
        v-model="statusCardsModel"
        :label="t('common.status')"
        :options="statusFilterOptions"
      />
      <NeRadioSelection
        v-model="favoriteRadioModel"
        :label="t('systems.favorites')"
        :options="favoriteFilterOptions"
        card
        grid-style="grid-cols-1 sm:grid-cols-2 gap-3"
      />
    </AllFiltersDrawer>
    <!-- side drawer -->
    <CreateOrEditSystemDrawer
      :is-shown="isShownCreateOrEditSystemDrawer"
      :current-system="currentSystem"
      @close="onCloseDrawer"
    />
    <!-- delete system modal -->
    <DeleteSystemModal
      :visible="isShownDeleteSystemModal"
      :system="currentSystem"
      @close="isShownDeleteSystemModal = false"
    />
    <!-- restore system modal -->
    <RestoreSystemModal
      :visible="isShownRestoreSystemModal"
      :system="currentSystem"
      @close="isShownRestoreSystemModal = false"
    />
    <!-- suspend system modal -->
    <SuspendSystemModal
      :visible="isShownSuspendSystemModal"
      :system="currentSystem"
      @close="isShownSuspendSystemModal = false"
    />
    <!-- reactivate system modal -->
    <ReactivateSystemModal
      :visible="isShownReactivateSystemModal"
      :system="currentSystem"
      @close="isShownReactivateSystemModal = false"
    />
    <!-- destroy system modal -->
    <DestroySystemModal
      :visible="isShownDestroySystemModal"
      :system="currentSystem"
      @close="isShownDestroySystemModal = false"
    />
    <!-- regenerate secret modal -->
    <RegenerateSecretModal
      :visible="isShownRegenerateSecretModal"
      :system="currentSystem"
      @close="isShownRegenerateSecretModal = false"
      @secret-regenerated="onSecretRegenerated"
    />
    <!-- secret regenerated modal -->
    <SecretRegeneratedModal
      :visible="isShownSecretRegeneratedModal"
      :system="currentSystem"
      :new-secret="newSecret"
      @close="onCloseSecretRegeneratedModal"
    />
  </div>
</template>
