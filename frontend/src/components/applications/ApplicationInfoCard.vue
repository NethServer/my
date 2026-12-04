<!--
  Copyright (C) 2026 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import {
  NeCard,
  NeDropdown,
  NeHeading,
  NeLink,
  NeSkeleton,
  type NeDropdownItem,
} from '@nethesis/vue-components'
import { useApplicationDetail } from '@/queries/applications/applicationDetail'
import DataItem from '@/components/common/DataItem.vue'
import UpdateAvailableIcon from '@/components/common/UpdateAvailableIcon.vue'
import NotesModal from '@/components/common/NotesModal.vue'
import EnabledStatus from '@/components/common/EnabledStatus.vue'
import OrganizationIconAndLink from '@/components/organizations/OrganizationIconAndLink.vue'
import {
  getDisplayName,
  getFqdns,
  isCertified,
  isUpdateAvailable,
} from '@/lib/applications/applications'
import ClickToCopy from '@/components/common/ClickToCopy.vue'
import ApplicationLogo from '@/components/applications/ApplicationLogo.vue'
import CertificationIssueBadge from '@/components/applications/CertificationIssueBadge.vue'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { canManageApplications } from '@/lib/permissions'
import { faBuilding, faPenToSquare } from '@fortawesome/free-solid-svg-icons'
import AssignOrganizationDrawer from './AssignOrganizationDrawer.vue'
import SetNotesDrawer from './SetNotesDrawer.vue'

const { t } = useI18n()
const { state: applicationDetail, asyncStatus } = useApplicationDetail()
const isNotesModalShown = ref(false)
const isShownAssignOrgDrawer = ref(false)
const isShownSetNotesDrawer = ref(false)

const currentApplication = computed(() => applicationDetail.value.data)

const rebrandingEnabled = computed(() => applicationDetail.value.data?.rebranding_enabled === true)

const fqdns = computed(() =>
  applicationDetail.value.data ? getFqdns(applicationDetail.value.data) : [],
)

function showAssignOrgDrawer() {
  isShownAssignOrgDrawer.value = true
}

function showSetNotesDrawer() {
  isShownSetNotesDrawer.value = true
}

function getKebabMenuItems() {
  const application = applicationDetail.value.data
  const items: NeDropdownItem[] = []

  if (!application) {
    return items
  }

  if (canManageApplications()) {
    items.push({
      id: 'assignOrganization',
      label: application.organization?.logto_id
        ? t('applications.reassign_organization')
        : t('applications.assign_organization'),
      icon: faBuilding,
      action: () => showAssignOrgDrawer(),
      disabled: asyncStatus.value === 'loading',
    })

    items.push({
      id: 'setNotes',
      label: application.notes ? t('applications.edit_notes') : t('applications.add_notes'),
      icon: faPenToSquare,
      action: () => showSetNotesDrawer(),
      disabled: asyncStatus.value === 'loading',
    })
  }
  return items
}
</script>

<template>
  <NeCard>
    <NeSkeleton v-if="applicationDetail.status === 'pending'" :lines="10" />
    <div v-else-if="applicationDetail.data">
      <div class="mb-4 flex items-center justify-between gap-4">
        <div class="flex items-center gap-4">
          <ApplicationLogo :app="applicationDetail.data.instance_of" />
          <NeHeading tag="h6">
            {{ getDisplayName(applicationDetail.data) }}
          </NeHeading>
        </div>
        <NeDropdown
          v-if="canManageApplications()"
          :items="getKebabMenuItems()"
          :align-to-right="true"
        />
      </div>
      <div class="divide-y divide-gray-200 dark:divide-gray-700">
        <DataItem>
          <template #label>
            {{ $t('applications.application_type') }}
          </template>
          <template #data>
            {{ applicationDetail.data.name || '-' }}
          </template>
        </DataItem>
        <DataItem>
          <template #label>
            {{ $t('applications.version') }}
          </template>
          <template #data>
            <div class="flex items-center gap-2">
              {{ applicationDetail.data.version || '-' }}
              <UpdateAvailableIcon v-if="isUpdateAvailable(applicationDetail.data)" />
            </div>
          </template>
        </DataItem>
        <DataItem>
          <template #label>
            {{ $t('applications.certification') }}
          </template>
          <template #data>
            <div class="flex flex-wrap items-center gap-2">
              {{
                isCertified(applicationDetail.data)
                  ? $t('applications.certified')
                  : $t('applications.not_certified')
              }}
              <CertificationIssueBadge :application="applicationDetail.data" />
            </div>
          </template>
        </DataItem>
        <DataItem v-if="applicationDetail.data.source">
          <template #label>
            {{ $t('applications.image') }}
          </template>
          <template #data>
            <span class="wrap-anywhere">{{ applicationDetail.data.source }}</span>
          </template>
        </DataItem>
        <DataItem>
          <template #label>
            {{ $t('applications.fqdn') }}
          </template>
          <template #data>
            <div class="flex flex-col items-start space-y-0.5 wrap-anywhere">
              <ClickToCopy v-for="fqdn in fqdns" :key="fqdn" :text="fqdn" tooltip-placement="top" />
              <div v-if="!fqdns.length">-</div>
            </div>
          </template>
        </DataItem>
        <DataItem>
          <template #label>
            {{ $t('applications.assigned_company') }}
          </template>
          <template #data>
            <OrganizationIconAndLink
              v-if="applicationDetail.data.organization"
              :organization="applicationDetail.data.organization"
              icon-size="xs"
              icon-variant="plain"
            />
            <span v-else class="font-medium">-</span>
          </template>
        </DataItem>
        <DataItem>
          <template #label>
            {{ $t('applications.rebranding') }}
          </template>
          <template #data>
            <EnabledStatus :enabled="rebrandingEnabled" />
          </template>
        </DataItem>
        <div v-if="applicationDetail.data.notes">
          <div class="text-tertiary-neutral dark:text-tertiary-neutral py-4 font-medium">
            {{ $t('common.notes') }}
          </div>
          <pre ref="preElement" class="line-clamp-5 font-sans whitespace-pre-wrap">{{
            applicationDetail.data.notes
          }}</pre>
          <div class="mt-2">
            <NeLink @click="isNotesModalShown = true">
              {{ $t('common.show_notes') }}
            </NeLink>
          </div>
        </div>
      </div>
    </div>
    <NotesModal
      :visible="isNotesModalShown"
      :notes="applicationDetail.data?.notes"
      @close="isNotesModalShown = false"
    />
    <AssignOrganizationDrawer
      :is-shown="isShownAssignOrgDrawer"
      :current-application="currentApplication"
      @close="isShownAssignOrgDrawer = false"
    />
    <SetNotesDrawer
      :is-shown="isShownSetNotesDrawer"
      :current-application="currentApplication"
      @close="isShownSetNotesDrawer = false"
    />
  </NeCard>
</template>
