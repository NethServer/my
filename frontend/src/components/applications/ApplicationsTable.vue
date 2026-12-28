<!--
  Copyright (C) 2025 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import UpdatingTableContainer from '@/components/common/UpdatingTableContainer.vue'
import {
  faBuilding,
  faMagnifyingGlass,
  faEye,
  faPenToSquare,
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
  type NeDropdownItem,
  NeDropdownFilterV2,
  NeSortDropdown,
  NeMultiselectCombobox,
  type NeCheckboxCardsOption,
  type NeMultiselectComboboxOption,
} from '@nethesis/vue-components'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { savePageSizeToStorage, PAGE_SIZE_OPTIONS } from '@/lib/tablePageSize'
import { canManageApplications } from '@/lib/permissions'
import { canSeeParentOfCustomers, isUserCustomer } from '@/lib/organizations/organizations'
import { APPLICATIONS_TABLE_ID } from '@/lib/applications/applications'
import OrganizationIconAndLink from '@/components/organizations/OrganizationIconAndLink.vue'
import { useApplications } from '@/queries/applications/applications'
import {
  getDisplayName,
  getFqdns,
  isDefaultCertifications,
  isDefaultUserDomains,
  isEveryCertification,
  isApplicationCertification,
  isApplicationUserDomain,
  isUpdateAvailable,
  type Application,
} from '@/lib/applications/applications'
import ClickToCopy from '@/components/common/ClickToCopy.vue'
import ApplicationLogo from './ApplicationLogo.vue'
import CertificationBadge from './CertificationBadge.vue'
import { faGridOne } from '@nethesis/nethesis-solid-svg-icons'
import AssignOrganizationDrawer from './AssignOrganizationDrawer.vue'
import SetNotesDrawer from './SetNotesDrawer.vue'
import NotesIcon from '@/components/common/NotesIcon.vue'
import { useApplicationFilters } from '@/queries/applications/applicationFilters'
import { buildVersionFilterOptions } from '@/lib/applications/applicationFilters'
import router from '@/router'
import UpdateAvailableIcon from '@/components/common/UpdateAvailableIcon.vue'
import SystemDropdownFilter from '@/components/systems/SystemDropdownFilter.vue'
import OrganizationDropdownFilter from '@/components/organizations/OrganizationDropdownFilter.vue'
import SystemLogoAndLink from '../systems/SystemLogoAndLink.vue'
import AllFiltersButton from '@/components/common/AllFiltersButton.vue'
import AllFiltersDrawer from '@/components/common/AllFiltersDrawer.vue'
import FilterCheckboxCards from '@/components/common/FilterCheckboxCards.vue'
import SystemMultiselectCombobox from '@/components/systems/SystemMultiselectCombobox.vue'
import OrganizationMultiselectCombobox from '@/components/organizations/OrganizationMultiselectCombobox.vue'
import { useMultiselectComboboxLabels } from '@/composables/common/useMultiselectComboboxLabels'

const { t } = useI18n()
const {
  state,
  asyncStatus,
  pageNum,
  pageSize,
  textFilter,
  debouncedTextFilter,
  typeFilter,
  versionFilter,
  systemFilter,
  organizationFilter,
  parentOrganizationFilter,
  certificationFilter,
  certifications,
  userDomains,
  resetCertificationFilter,
  setCertificationFilter,
  setUserDomainFilter,
  sortBy,
  sortDescending,
  clearFilters,
} = useApplications()

const { state: applicationFiltersState } = useApplicationFilters()

// the active filters only the drawer shows: the toolbar ones show their own count
const activeFiltersCount = computed(
  () => Number(versionFilter.value.length > 0) + Number(!isDefaultUserDomains(userDomains.value)),
)

const isShownAllFiltersDrawer = ref(false)

const comboboxLabels = useMultiselectComboboxLabels()

// the texts of every dropdown filter of the toolbar
const dropdownFilterLabels = computed(() => ({
  clearFilterLabel: t('ne_dropdown_filter.clear_selection'),
  openMenuAriaLabel: t('ne_dropdown_filter.open_filter'),
  noOptionsLabel: t('ne_dropdown_filter.no_options'),
  moreOptionsHiddenLabel: t('ne_dropdown_filter.more_options_hidden'),
  clearSearchLabel: t('ne_dropdown_filter.clear_search'),
  optionsFilterPlaceholder: t('ne_dropdown_filter.options_filter_placeholder'),
}))

const currentApplication = ref<Application | undefined>()
const isShownAssignOrgDrawer = ref(false)
const isShownSetNotesDrawer = ref(false)

const applicationsPage = computed(() => {
  return state.value.data?.applications || []
})

const pagination = computed(() => {
  return state.value.data?.pagination
})

const typeFilterOptions = computed(() => {
  if (!applicationFiltersState.value.data?.types) {
    return []
  } else {
    return applicationFiltersState.value.data.types.map((appType) => ({
      id: appType.instance_of,
      label: appType.name,
    }))
  }
})

const versionFilterOptions = computed(() => {
  if (!applicationFiltersState.value.data?.versions) {
    return []
  } else {
    if (typeFilter.value.length === 0) {
      // no application selected, show all versions
      return buildVersionFilterOptions(applicationFiltersState.value.data.versions)
    }

    // filter versions based on selected applications
    const selectedTypeIds = typeFilter.value.map((o) => o.id)
    const applicationVersions = applicationFiltersState.value.data.versions.filter((el) =>
      selectedTypeIds.includes(el.application),
    )
    return buildVersionFilterOptions(applicationVersions)
  }
})

const certificationFilterOptions = computed<NeCheckboxCardsOption[]>(() => [
  { id: 'certified', label: t('applications.level_5') },
  { id: 'uncertified', label: t('applications.lower_levels') },
])

const userDomainFilterOptions = computed<NeCheckboxCardsOption[]>(() => [
  { id: 'bound', label: t('applications.with_user_domain') },
  { id: 'unbound', label: t('applications.without_user_domain') },
])

// the drawer shows Certification and User domain as checkbox cards, which take ids
const certificationCardsModel = computed({
  get: () => certifications.value,
  set: (values) => setCertificationFilter(values.filter(isApplicationCertification)),
})

const userDomainCardsModel = computed({
  get: () => userDomains.value,
  set: (values) => setUserDomainFilter(values.filter(isApplicationUserDomain)),
})

// a combobox has no groups: each version also names its application
const versionComboboxOptions = computed<NeMultiselectComboboxOption[]>(() =>
  versionFilterOptions.value.flatMap(({ group, options }) =>
    options.map((option) => ({ ...option, label: `${group} ${option.label}` })),
  ),
)

// the filters besides the certification level
const isFilteredBesidesCertification = computed(() => {
  return (
    !!debouncedTextFilter.value ||
    !!typeFilter.value.length ||
    !!versionFilter.value.length ||
    !!systemFilter.value.length ||
    !!organizationFilter.value.length ||
    !!parentOrganizationFilter.value.length ||
    !isDefaultUserDomains(userDomains.value)
  )
})

const isEmptyPage = computed(
  () =>
    !applicationsPage.value.length &&
    state.value.status === 'success' &&
    !isFilteredBesidesCertification.value,
)

// no application of level 5, with the default filters: the other levels may have some
const isNoLevel5EmptyStateShown = computed(
  () => isEmptyPage.value && isDefaultCertifications(certifications.value),
)

// no application at all: every level, no other filter
const isNoDataEmptyStateShown = computed(
  () => isEmptyPage.value && isEveryCertification(certifications.value),
)

const isNoMatchEmptyStateShown = computed(() => {
  return (
    !applicationsPage.value.length &&
    state.value.status === 'success' &&
    !isNoLevel5EmptyStateShown.value &&
    !isNoDataEmptyStateShown.value
  )
})

const noEmptyStateShown = computed(() => {
  return (
    !isNoLevel5EmptyStateShown.value &&
    !isNoDataEmptyStateShown.value &&
    !isNoMatchEmptyStateShown.value
  )
})

// reset version filter when product filter changes. Compare the ids, not the
// array: the Type combobox of the drawer emits an equal copy when it mounts,
// and that cleared the version chosen before
watch(
  () => typeFilter.value.map((option) => option.id).join(),
  () => {
    versionFilter.value = []
  },
)

function showAssignOrgDrawer(application: Application) {
  currentApplication.value = application
  isShownAssignOrgDrawer.value = true
}

function showSetNotesDrawer(application: Application) {
  currentApplication.value = application
  isShownSetNotesDrawer.value = true
}

function getKebabMenuItems(application: Application) {
  const items: NeDropdownItem[] = []

  // an application seen only through its assignment is read-only: assigning
  // it and its notes belong to whoever manages the hosting system
  if (canManageApplications() && !application.system_restricted) {
    items.push({
      id: 'assignOrganization',
      label: application.organization?.logto_id
        ? t('applications.reassign_organization')
        : t('applications.assign_organization'),
      icon: faBuilding,
      action: () => showAssignOrgDrawer(application),
    })

    items.push({
      id: 'setNotes',
      label: application?.notes ? t('applications.edit_notes') : t('applications.add_notes'),
      icon: faPenToSquare,
      action: () => showSetNotesDrawer(application),
    })
  }
  return items
}

const onSort = (payload: SortEvent) => {
  sortBy.value = payload.key as keyof Application
  sortDescending.value = payload.descending
}

const goToApplicationDetails = (application: Application) => {
  router
    .push({ name: 'application_detail', params: { applicationId: application.id } })
    .catch((error) => {
      // router.push() swallows navigation failures by default; log them so an
      // intermittent "URL changes but the page doesn't" report leaves a trace
      console.error('[goToApplicationDetails]', error)
    })
}
</script>

<template>
  <div>
    <!-- get applications error notification -->
    <NeInlineNotification
      v-if="state.status === 'error'"
      kind="error"
      :title="$t('applications.cannot_retrieve_applications')"
      :description="state.error.message"
      class="mb-6"
    />
    <!-- table toolbar: always shown, as the list opens on default filters -->
    <div class="mb-6 flex items-center gap-4">
      <div class="flex w-full items-end justify-between gap-4">
        <!-- filters -->
        <div class="flex flex-wrap items-center gap-4">
          <!-- text filter -->
          <NeTextInput
            v-model="textFilter"
            @blur="textFilter = textFilter.trim()"
            is-search
            :placeholder="$t('applications.filter_applications')"
            class="max-w-48 sm:max-w-sm"
          />
          <!-- the most used filters, also in the drawer. Certification first, as
               the options of Type and Version depend on it. Certified applications
               only by default, so it resets instead of clearing; none or both
               selected show every application -->
          <NeDropdownFilterV2
            v-model="certificationFilter"
            kind="checkbox"
            :label="t('applications.certification_level')"
            :options="certificationFilterOptions"
            :show-clear-filter="false"
            v-bind="dropdownFilterLabels"
            :custom-action-label="t('ne_dropdown_filter.reset_selection')"
            @custom-action="resetCertificationFilter"
          />
          <NeDropdownFilterV2
            v-model="typeFilter"
            kind="checkbox"
            :disabled="applicationFiltersState.status === 'pending'"
            :label="t('applications.type')"
            :options="typeFilterOptions"
            show-options-filter
            v-bind="dropdownFilterLabels"
          />
          <SystemDropdownFilter v-model="systemFilter" id-field="id" />
          <OrganizationDropdownFilter
            v-if="!isUserCustomer()"
            v-model="organizationFilter"
            show-no-company-option
            :label="t('applications.assigned_company')"
          />
          <!-- not for resellers: every company they see is their own customer -->
          <OrganizationDropdownFilter
            v-if="canSeeParentOfCustomers()"
            v-model="parentOrganizationFilter"
            :organization-types="['distributor', 'reseller']"
            :label="t('organizations.parent_company')"
          />
          <!-- sort dropdown: only below the card breakpoint, as the column
               headers sort the table from there -->
          <NeSortDropdown
            class="2xl:hidden"
            v-model:sort-key="sortBy"
            v-model:sort-descending="sortDescending"
            :label="t('sort.sort')"
            :options="[
              { id: 'display_name', label: t('applications.name') },
              { id: 'instance_of', label: t('applications.type') },
              { id: 'version', label: t('applications.version') },
              { id: 'system_name', label: t('systems.system') },
              { id: 'organization_name', label: t('applications.assigned_company') },
            ]"
            :open-menu-aria-label="t('ne_dropdown.open_menu')"
            :sort-by-label="t('sort.sort_by')"
            :sort-direction-label="t('sort.direction')"
            :ascending-label="t('sort.ascending')"
            :descending-label="t('sort.descending')"
          />
          <!-- every filter, in a side drawer -->
          <AllFiltersButton
            :active-count="activeFiltersCount"
            @click="isShownAllFiltersDrawer = true"
          />
          <NeButton kind="tertiary" @click="clearFilters">
            {{ t('common.reset_filters') }}
          </NeButton>
        </div>
      </div>
    </div>
    <!-- empty state: no application of level 5, with the default filters -->
    <NeEmptyState
      v-if="isNoLevel5EmptyStateShown"
      :title="$t('applications.no_level_5_applications')"
      :description="$t('applications.no_level_5_applications_description')"
      :icon="faGridOne"
      class="bg-white dark:bg-gray-950"
    >
      <NeButton kind="tertiary" @click="setCertificationFilter([])">
        {{ $t('applications.show_all_applications') }}
      </NeButton>
    </NeEmptyState>
    <!-- empty state: no application at all -->
    <NeEmptyState
      v-else-if="isNoDataEmptyStateShown"
      :title="$t('applications.no_applications')"
      :description="$t('applications.no_applications_description')"
      :icon="faGridOne"
      class="bg-white dark:bg-gray-950"
    />
    <!-- no application matching filter -->
    <NeEmptyState
      v-else-if="isNoMatchEmptyStateShown"
      :title="$t('applications.no_applications_found')"
      :description="$t('common.try_changing_search_filters')"
      :icon="faMagnifyingGlass"
      class="bg-white dark:bg-gray-950"
    >
      <NeButton kind="tertiary" @click="clearFilters">
        {{ $t('common.reset_filters') }}
      </NeButton>
    </NeEmptyState>
    <UpdatingTableContainer
      v-if="noEmptyStateShown"
      :updating="asyncStatus === 'loading' && state.status !== 'pending'"
    >
      <NeTable
        :sort-key="sortBy"
        :sort-descending="sortDescending"
        :aria-label="$t('applications.title')"
        card-breakpoint="2xl"
        :loading="state.status === 'pending'"
        :skeleton-columns="6"
        :skeleton-rows="7"
      >
        <NeTableHead>
          <NeTableHeadCell sortable column-key="display_name" @sort="onSort">{{
            $t('applications.name')
          }}</NeTableHeadCell>
          <NeTableHeadCell sortable column-key="instance_of" @sort="onSort">{{
            $t('applications.type')
          }}</NeTableHeadCell>
          <NeTableHeadCell sortable column-key="version" @sort="onSort">{{
            $t('applications.version')
          }}</NeTableHeadCell>
          <NeTableHeadCell>{{ $t('applications.fqdn') }}</NeTableHeadCell>
          <NeTableHeadCell sortable column-key="system_name" @sort="onSort">{{
            $t('systems.system')
          }}</NeTableHeadCell>
          <NeTableHeadCell sortable column-key="organization_name" @sort="onSort">{{
            $t('applications.assigned_company')
          }}</NeTableHeadCell>
          <NeTableHeadCell>
            <!-- no header for actions -->
          </NeTableHeadCell>
        </NeTableHead>
        <NeTableBody>
          <NeTableRow v-for="item in applicationsPage" :key="item.id">
            <NeTableCell :data-label="$t('applications.name')">
              <div class="flex items-center gap-1">
                <router-link
                  :to="{ name: 'application_detail', params: { applicationId: item.id } }"
                  class="cursor-pointer font-medium hover:underline"
                >
                  {{ getDisplayName(item) }}
                </router-link>
                <NotesIcon v-if="item.notes?.trim()" :notes="item.notes" />
              </div>
            </NeTableCell>
            <NeTableCell :data-label="$t('applications.type')">
              <div class="flex items-center gap-2">
                <ApplicationLogo :app="item.instance_of" />
                <div class="flex flex-wrap items-center gap-2">
                  <span class="font-medium">
                    {{ item.name || '-' }}
                  </span>
                  <CertificationBadge :application="item" />
                </div>
              </div>
            </NeTableCell>
            <NeTableCell :data-label="$t('applications.version')" class="wrap-anywhere">
              <div class="flex items-center gap-2">
                {{ item.version || '-' }}
                <UpdateAvailableIcon v-if="isUpdateAvailable(item)" />
              </div>
            </NeTableCell>
            <NeTableCell :data-label="$t('applications.fqdn')" class="wrap-anywhere">
              <div class="flex flex-col items-start space-y-0.5">
                <ClickToCopy
                  v-for="fqdn in getFqdns(item)"
                  :key="fqdn"
                  :text="fqdn"
                  tooltip-placement="top"
                />
                <div v-if="!getFqdns(item).length">-</div>
              </div>
            </NeTableCell>
            <NeTableCell :data-label="$t('systems.system')">
              <SystemLogoAndLink
                :system-id="item.system_restricted ? undefined : item.system.id"
                :system-name="item.system.name"
                system-type="ns8"
              />
            </NeTableCell>
            <NeTableCell :data-label="$t('applications.assigned_company')">
              <OrganizationIconAndLink v-if="item.organization" :organization="item.organization" />
              <span v-else>-</span>
            </NeTableCell>
            <NeTableCell :data-label="$t('common.actions')">
              <div class="-ml-2.5 flex gap-2 2xl:ml-0 2xl:justify-end">
                <NeButton
                  v-if="item.status !== 'deleted'"
                  kind="tertiary"
                  @click="goToApplicationDetails(item)"
                >
                  <template #prefix>
                    <FontAwesomeIcon :icon="faEye" class="h-4 w-4" aria-hidden="true" />
                  </template>
                  {{ $t('common.details') }}
                </NeButton>
                <!-- kebab menu -->
                <NeDropdown
                  v-if="getKebabMenuItems(item).length"
                  :items="getKebabMenuItems(item)"
                  :align-to-right="true"
                />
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
                savePageSizeToStorage(APPLICATIONS_TABLE_ID, size)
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
      :show-results-label="$t('applications.show_applications_count', pagination?.total_count ?? 0)"
      :show-results-updating-label="$t('applications.show_applications')"
      :loading="asyncStatus === 'loading'"
      :error-title="
        state.status === 'error' ? $t('applications.cannot_retrieve_applications') : undefined
      "
      :error-description="state.status === 'error' ? state.error.message : undefined"
      @close="isShownAllFiltersDrawer = false"
      @reset="clearFilters"
    >
      <!-- fields, not the dropdowns of the toolbar: the chosen values stay in sight.
           Certification first, as the options of Type and Version depend on it -->
      <FilterCheckboxCards
        v-model="certificationCardsModel"
        :label="t('applications.certification_level')"
        :options="certificationFilterOptions"
        :helper-text="t('applications.both_or_none_filter_description')"
      />
      <NeMultiselectCombobox
        v-model="typeFilter"
        :label="t('applications.type')"
        :options="typeFilterOptions"
        :disabled="applicationFiltersState.status === 'pending'"
        v-bind="comboboxLabels"
      />
      <!-- after Type, as its options depend on it -->
      <NeMultiselectCombobox
        v-model="versionFilter"
        :label="t('applications.version')"
        :options="versionComboboxOptions"
        :disabled="applicationFiltersState.status === 'pending'"
        v-bind="comboboxLabels"
      />
      <SystemMultiselectCombobox v-model="systemFilter" id-field="id" />
      <OrganizationMultiselectCombobox
        v-if="!isUserCustomer()"
        v-model="organizationFilter"
        show-no-company-option
        :label="t('applications.assigned_company')"
      />
      <!-- Managed by filter: the subtree the application's company sits in -->
      <OrganizationMultiselectCombobox
        v-if="canSeeParentOfCustomers()"
        v-model="parentOrganizationFilter"
        :organization-types="['distributor', 'reseller']"
        :label="t('organizations.parent_company')"
      />
      <FilterCheckboxCards
        v-model="userDomainCardsModel"
        :label="t('applications.user_domain')"
        :options="userDomainFilterOptions"
        :helper-text="t('applications.both_or_none_filter_description')"
      />
    </AllFiltersDrawer>
    <!-- assign organization drawer -->
    <AssignOrganizationDrawer
      :is-shown="isShownAssignOrgDrawer"
      :current-application="currentApplication"
      @close="isShownAssignOrgDrawer = false"
    />
    <!-- set notes drawer -->
    <SetNotesDrawer
      :is-shown="isShownSetNotesDrawer"
      :current-application="currentApplication"
      @close="isShownSetNotesDrawer = false"
    />
  </div>
</template>
