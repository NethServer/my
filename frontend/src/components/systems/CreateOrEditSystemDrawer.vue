<!--
  Copyright (C) 2025 Nethesis S.r.l.
  SPDX-License-Identifier: GPL-3.0-or-later
-->

<script setup lang="ts">
import {
  NeButton,
  NeSideDrawer,
  NeTextInput,
  NeInlineNotification,
  focusElement,
  NeBadgeV2,
  NeStepper,
  NeSkeleton,
  NeTextArea,
  NeFormItemLabel,
  NeToggle,
  NeTooltip,
} from '@nethesis/vue-components'
import OrganizationCombobox from '@/components/organizations/OrganizationCombobox.vue'
import CreatedOnBehalfOfCombobox from '@/components/organizations/CreatedOnBehalfOfCombobox.vue'
import { useHasAttributableOrganizations } from '@/composables/organizations/useOrganizationFilter'
import { computed, ref, useTemplateRef, watch, type ShallowRef } from 'vue'
import {
  CreateSystemSchema,
  EditSystemSchema,
  getDefaultUiUrl,
  getProductName,
  getSystemTransferPreview,
  postSystem,
  putSystem,
  SYSTEM_REACHABILITY_KEY,
  SYSTEM_TRANSFER_PREVIEW_KEY,
  SYSTEMS_KEY,
  SYSTEMS_TOTAL_KEY,
  type CreateSystem,
  type EditSystem,
  type System,
} from '@/lib/systems/systems'
import { useMutation, useQuery, useQueryCache } from '@pinia/colada'
import { useNotificationsStore } from '@/stores/notifications'
import { useI18n } from 'vue-i18n'
import {
  describeRequestError,
  focusFirstRejectedField,
  getValidationIssues,
  isValidationError,
  validateForm,
} from '@/lib/validation'
import type { AxiosError } from 'axios'
import { FontAwesomeIcon } from '@fortawesome/vue-fontawesome'
import { faCheck, faEye, faEyeSlash } from '@fortawesome/free-solid-svg-icons'
import { SYSTEM_FILTERS_KEY } from '@/lib/systems/systemFilters'
import { useLoginStore } from '@/stores/login'
import { isUserCustomer, isUserDistributor } from '@/lib/organizations/organizations'
import { formatDateNoTime } from '@/lib/dateTime'

const {
  isShown = false,
  currentSystem = undefined,
  focusField = undefined,
} = defineProps<{
  isShown: boolean
  currentSystem: System | undefined
  // the field to focus on opening, when the drawer is opened for it; the name
  // otherwise
  focusField?: 'ui_url'
}>()

const emit = defineEmits(['close'])

const { t, locale } = useI18n()
const queryCache = useQueryCache()
const notificationsStore = useNotificationsStore()
const loginStore = useLoginStore()

const {
  mutateAsync: createSystemMutateAsync,
  isLoading: createSystemLoading,
  reset: createSystemReset,
  error: createSystemError,
} = useMutation({
  mutation: (newSystem: CreateSystem) => {
    return postSystem(newSystem)
  },
  async onSuccess(data) {
    secret.value = data.data.system_secret
    step.value = 'secret'
  },
  onError: (error) => {
    console.error('Error creating system:', error)
    validationIssues.value = getValidationIssues(error as AxiosError, 'systems')
  },
  onSettled: () => {
    queryCache.invalidateQueries({ key: [SYSTEMS_KEY] })
    queryCache.invalidateQueries({ key: [SYSTEMS_TOTAL_KEY] })
    queryCache.invalidateQueries({ key: [SYSTEM_FILTERS_KEY] })
  },
})

const {
  mutateAsync: editSystemMutateAsync,
  isLoading: editSystemLoading,
  reset: editSystemReset,
  error: editSystemError,
} = useMutation({
  mutation: (system: EditSystem) => {
    return putSystem(system)
  },
  onSuccess(data, vars) {
    // show success notification after drawer closes
    setTimeout(() => {
      notificationsStore.createNotification({
        kind: 'success',
        title: t('systems.system_saved'),
        description: t('common.object_saved_successfully', {
          name: vars.name,
        }),
      })
    }, 500)

    closeDrawer()
  },
  onError: (error) => {
    console.error('Error editing system:', error)
    validationIssues.value = getValidationIssues(error as AxiosError, 'systems')
  },
  onSettled: () => {
    queryCache.invalidateQueries({ key: [SYSTEMS_KEY] })
    queryCache.invalidateQueries({ key: [SYSTEM_FILTERS_KEY] })
    // the web interface address may have changed: check it again
    queryCache.invalidateQueries({ key: [SYSTEM_REACHABILITY_KEY] })
  },
})

const name = ref('')
const nameRef = useTemplateRef<HTMLInputElement>('nameRef')
const organizationId = ref('')
const organizationIdRef = useTemplateRef<HTMLInputElement>('organizationIdRef')
const notes = ref('')
const notesRef = useTemplateRef<HTMLInputElement>('notesRef')
const uiUrl = ref('')
const uiUrlRef = useTemplateRef<HTMLInputElement>('uiUrlRef')
const shareApplications = ref(false)
const createdByOrganizationId = ref('')
const validationIssues = ref<Record<string, string[]>>({})
const step = ref<'create' | 'secret'>('create')
const secret = ref('')
const fakeSystemCreatedLoading = ref(true)
const isSecretShown = ref(false)
const isSecretRevealed = ref(false)

const isOrganizationChanging = computed(
  () =>
    !!currentSystem?.id &&
    !!organizationId.value &&
    organizationId.value !== (currentSystem.organization.logto_id || ''),
)

const {
  state: transferPreview,
  asyncStatus: transferPreviewStatus,
  error: transferPreviewError,
} = useQuery({
  key: () => [SYSTEM_TRANSFER_PREVIEW_KEY, currentSystem?.id ?? '', organizationId.value],
  enabled: () => !!loginStore.jwtToken && isShown && isOrganizationChanging.value,
  query: () => getSystemTransferPreview(currentSystem?.id ?? '', organizationId.value),
  staleTime: 0,
  gcTime: 0,
})

const transferPlan = computed(() =>
  isOrganizationChanging.value ? transferPreview.value.data : undefined,
)

// The warning depends on this preview: while it loads, and if it fails, say so
// instead of showing nothing, or the system could be saved without the user
// learning that some add-ons stop renewing
const isTransferPreviewLoading = computed(
  () => isOrganizationChanging.value && transferPreviewStatus.value === 'loading',
)

const transferPreviewErrorDescription = computed(() =>
  isOrganizationChanging.value && transferPreviewError.value
    ? describeRequestError(transferPreviewError.value, t)
    : '',
)

const stoppingAddons = computed(
  () => transferPlan.value?.addons.filter((addon) => addon.renewal === 'stops') ?? [],
)

const fieldRefs: Record<string, Readonly<ShallowRef<HTMLInputElement | null>>> = {
  name: nameRef,
  organization_id: organizationIdRef,
  notes: notesRef,
  ui_url: uiUrlRef,
}

// The address of the web interface can be changed once the product is known:
// before the first inventory there is no default to fall back on
const defaultUiUrl = computed(() => getDefaultUiUrl(currentSystem?.type, currentSystem?.fqdn))
const isUiUrlShown = computed(() => !!currentSystem?.id && !!defaultUiUrl.value)
// the field shows only once the product is known, so the open button on the
// system page has the product in its label
const openSystemLabel = computed(() =>
  currentSystem?.type
    ? t('system_detail.open_product', { product: getProductName(currentSystem.type) })
    : t('system_detail.open_system'),
)

// Applications are detected on NethServer only
const isShareApplicationsShown = computed(() => !!currentSystem?.id && currentSystem.type === 'ns8')

const saving = computed(() => {
  return createSystemLoading.value || editSystemLoading.value
})

// The optional "created by" attribution is honored by the backend only for
// owner or distributor callers (see ResolveCreatedByOrg), so only show it to them.
const canSetCreatedByOrganization = computed(() => loginStore.isOwner || isUserDistributor())

// Only show the field when the caller actually has an ancestor org to attribute
// to; the lookup runs only while the drawer is open and the field is applicable.
const createdOnBehalfAllowedTypes = ['distributor', 'reseller']
const hasAttributableOrganizations = useHasAttributableOrganizations(
  () => createdOnBehalfAllowedTypes,
  () => isShown && canSetCreatedByOrganization.value,
)

const stepNumber = computed(() => {
  return step.value === 'create' ? 1 : 2
})

watch(
  () => step.value,
  () => {
    if (step.value === 'secret') {
      // simulate a brief loading before showing the secret (labor perception bias)
      setTimeout(() => {
        fakeSystemCreatedLoading.value = false
      }, 500)

      setTimeout(() => {
        isSecretShown.value = true
      }, 1200)
    }
  },
)

function onShow() {
  clearErrors()
  focusElement(focusField === 'ui_url' && isUiUrlShown.value ? uiUrlRef : nameRef)
  step.value = 'create'
  secret.value = ''
  fakeSystemCreatedLoading.value = true
  isSecretShown.value = false

  if (currentSystem) {
    // editing system
    name.value = currentSystem.name
    notes.value = currentSystem.notes || ''
    uiUrl.value = currentSystem.ui_url || ''
    shareApplications.value = currentSystem.share_applications ?? false
    organizationId.value = currentSystem.organization.logto_id || ''
    createdByOrganizationId.value = ''
  } else {
    // creating system, reset form to defaults; a customer can only assign its
    // own company, so it gets no choice
    name.value = ''
    organizationId.value = isUserCustomer() ? loginStore.userInfo?.organization_id || '' : ''
    notes.value = ''
    uiUrl.value = ''
    shareApplications.value = false
    createdByOrganizationId.value = ''
  }
}

function closeDrawer() {
  emit('close')
}

function clearErrors() {
  createSystemReset()
  editSystemReset()
  validationIssues.value = {}
}

async function saveSystem() {
  clearErrors()

  const system = {
    name: name.value.trim(),
    organization_id: organizationId.value,
    notes: notes.value,
    custom_data: {},
  }

  if (currentSystem?.id) {
    // editing system

    const systemToEdit: EditSystem = {
      ...system,
      id: currentSystem.id,
      // sent only while the field is shown, so that it never clears an address
      // the user could not see
      ...(isUiUrlShown.value ? { ui_url: uiUrl.value.trim() } : {}),
      ...(isShareApplicationsShown.value ? { share_applications: shareApplications.value } : {}),
    }

    if (validateForm(EditSystemSchema, systemToEdit, validationIssues, fieldRefs)) {
      editSystemMutateAsync(systemToEdit).catch(() =>
        focusFirstRejectedField(validationIssues.value, fieldRefs),
      )
    }
  } else {
    // creating system

    const systemToCreate: CreateSystem = {
      ...system,
      // attribute the new system's created_by display org to an ancestor org when picked
      ...(createdByOrganizationId.value
        ? { created_by_organization_id: createdByOrganizationId.value }
        : {}),
    }

    if (validateForm(CreateSystemSchema, systemToCreate, validationIssues, fieldRefs)) {
      createSystemMutateAsync(systemToCreate).catch(() =>
        focusFirstRejectedField(validationIssues.value, fieldRefs),
      )
    }
  }
}

function copySecretAndCloseDrawer() {
  navigator.clipboard.writeText(secret.value).then(
    () => {},
    (err) => {
      console.error('Could not copy text: ', err)
    },
  )

  closeDrawer()

  // show success notification after drawer closes
  setTimeout(() => {
    notificationsStore.createNotification({
      kind: 'success',
      title: t('systems.system_secret_copied'),
      description: t('systems.system_secret_copied_description', { name: name.value }),
    })
  }, 500)
}
</script>

<template>
  <NeSideDrawer
    :is-shown="isShown"
    :title="currentSystem ? $t('systems.edit_system') : $t('systems.create_system')"
    :close-aria-label="$t('shell.close_side_drawer')"
    @show="onShow"
    @close="closeDrawer"
  >
    <form @submit.prevent>
      <div class="space-y-6">
        <NeStepper :current-step="stepNumber" :total-steps="2" :step-label="t('ne_stepper.step')" />
        <template v-if="step === 'create'">
          <!-- name -->
          <NeTextInput
            ref="nameRef"
            v-model="name"
            @blur="name = name.trim()"
            :label="$t('systems.name')"
            :helper-text="$t('systems.name_helper')"
            :disabled="saving"
            :invalid-message="validationIssues.name?.[0] ? $t(validationIssues.name[0]) : ''"
          />
          <!-- organization -->
          <OrganizationCombobox
            v-if="!isUserCustomer()"
            ref="organizationIdRef"
            v-model="organizationId"
            :is-shown="isShown"
            :selected-organization="currentSystem?.organization"
            :label="$t('systems.organization')"
            :helper-text="$t('systems.organization_helper')"
            :invalid-message="
              validationIssues.organization_id?.[0] ? $t(validationIssues.organization_id[0]) : ''
            "
            :disabled="saving"
          />
          <!-- add-ons that stop renewing with the new organization -->
          <NeSkeleton v-if="isTransferPreviewLoading" :lines="2" />
          <NeInlineNotification
            v-else-if="transferPreviewErrorDescription"
            kind="error"
            :title="$t('systems.cannot_check_addon_renewals')"
            :description="transferPreviewErrorDescription"
          />
          <div v-else-if="transferPlan && stoppingAddons.length" class="space-y-3">
            <NeInlineNotification
              kind="warning"
              :title="$t('customers.addons_renewal_stop_title', stoppingAddons.length)"
              :description="
                $t(
                  'customers.addons_renewal_stop_description',
                  { to: transferPlan.to.name, count: stoppingAddons.length },
                  stoppingAddons.length,
                )
              "
            />
            <ul class="space-y-2">
              <li
                v-for="addon in stoppingAddons"
                :key="`${addon.entitlement}-${addon.scope ?? ''}`"
              >
                <span class="font-medium">
                  {{ addon.display_name
                  }}<template v-if="addon.scope"> ({{ addon.scope }})</template>
                </span>
                <span class="text-tertiary-neutral">
                  ·
                  {{
                    $t('customers.addon_renewal_stops', {
                      date: addon.valid_until
                        ? formatDateNoTime(new Date(addon.valid_until), locale)
                        : '',
                    })
                  }}
                </span>
              </li>
            </ul>
          </div>
          <!-- notes -->
          <NeTextArea
            ref="notesRef"
            v-model="notes"
            @blur="notes = notes.trim()"
            :label="$t('common.notes')"
            :disabled="saving"
            :invalid-message="validationIssues.notes?.[0] ? $t(validationIssues.notes[0]) : ''"
            :optional="true"
            :optional-label="t('common.optional')"
          />
          <!-- web interface address: empty means the addresses from the inventory,
               several on a NethSecurity with a public IP or more WANs -->
          <NeTextInput
            v-if="isUiUrlShown"
            ref="uiUrlRef"
            v-model="uiUrl"
            @blur="uiUrl = uiUrl.trim()"
            type="url"
            :label="$t('systems.ui_url')"
            :helper-text="
              $t(
                currentSystem?.type === 'nsec'
                  ? 'systems.ui_url_helper_addresses'
                  : 'systems.ui_url_helper',
                { url: defaultUiUrl },
              )
            "
            :disabled="saving"
            :invalid-message="validationIssues.ui_url?.[0] ? $t(validationIssues.ui_url[0]) : ''"
            :optional="true"
            :optional-label="t('common.optional')"
          >
            <template #tooltip>
              <NeTooltip>
                <template #content>{{
                  $t('systems.ui_url_tooltip', { button: openSystemLabel })
                }}</template>
              </NeTooltip>
            </template>
          </NeTextInput>
          <!-- applications visible to the companies they are assigned to -->
          <template v-if="isShareApplicationsShown">
            <NeToggle
              v-model="shareApplications"
              :top-label="$t('systems.share_applications_label')"
              :label="
                shareApplications
                  ? $t('systems.share_applications_on')
                  : $t('systems.share_applications_off')
              "
              :disabled="saving"
            />
            <p class="text-tertiary-neutral text-sm">
              {{ $t('systems.share_applications_helper') }}
            </p>
          </template>
          <!-- created on behalf of (owner/distributor only, on create) -->
          <CreatedOnBehalfOfCombobox
            v-if="!currentSystem && canSetCreatedByOrganization && hasAttributableOrganizations"
            v-model="createdByOrganizationId"
            :allowed-types="createdOnBehalfAllowedTypes"
            :company-type="$t('systems.system').toLowerCase()"
            :disabled="saving"
            :invalid-message="
              validationIssues.created_by_organization_id?.[0]
                ? $t(validationIssues.created_by_organization_id[0])
                : ''
            "
          />
          <!-- create system error notification -->
          <NeInlineNotification
            v-if="createSystemError?.message && !isValidationError(createSystemError)"
            kind="error"
            :title="t('systems.cannot_create_system')"
            :description="createSystemError.message"
          />
          <!-- edit system error notification -->
          <NeInlineNotification
            v-if="editSystemError?.message && !isValidationError(editSystemError)"
            kind="error"
            :title="t('systems.cannot_save_system')"
            :description="editSystemError.message"
          />
        </template>
        <template v-else-if="step === 'secret'">
          <NeBadgeV2 v-if="!fakeSystemCreatedLoading" kind="green" class="animate-fade-in-relaxed">
            <FontAwesomeIcon :icon="faCheck" class="size-4" />
            {{ t('systems.system_created') }}
          </NeBadgeV2>
          <NeSkeleton v-if="!isSecretShown" :lines="4" />
          <div v-else class="animate-fade-in space-y-6">
            <div>
              <NeFormItemLabel class="mb-1!">
                {{ t('systems.system_secret') }}
              </NeFormItemLabel>
              <div v-if="isSecretRevealed" class="break-all">
                {{ secret }}
              </div>
              <div v-else class="break-all">************************</div>
              <NeButton
                kind="tertiary"
                size="sm"
                @click="isSecretRevealed = !isSecretRevealed"
                :aria-label="isSecretRevealed ? t('common.hide') : t('common.show')"
                class="mt-2 -ml-2"
              >
                <template #prefix>
                  <FontAwesomeIcon
                    :icon="isSecretRevealed ? faEyeSlash : faEye"
                    aria-hidden="true"
                  />
                </template>
                {{ isSecretRevealed ? t('common.hide') : t('common.show') }}
              </NeButton>
            </div>
            <NeInlineNotification
              kind="warning"
              :title="t('systems.complete_the_subscription')"
              :description="t('systems.system_secret_warning')"
            />
          </div>
        </template>
      </div>
      <!-- footer -->
      <hr class="my-8" />
      <div class="flex justify-end">
        <NeButton
          kind="tertiary"
          size="lg"
          :disabled="saving"
          class="mr-3"
          @click.prevent="closeDrawer"
        >
          {{ $t('common.cancel') }}
        </NeButton>
        <NeButton
          v-if="step === 'create'"
          type="submit"
          kind="primary"
          size="lg"
          :disabled="saving"
          :loading="saving"
          @click.prevent="saveSystem"
        >
          {{ currentSystem ? t('common.save') : t('systems.create_system') }}
        </NeButton>
        <NeButton
          v-else-if="step === 'secret'"
          kind="primary"
          size="lg"
          @click.prevent="copySecretAndCloseDrawer()"
        >
          {{ t('systems.copy_and_close') }}
        </NeButton>
      </div>
    </form>
  </NeSideDrawer>
</template>
