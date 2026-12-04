//  Copyright (C) 2026 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import axios from 'axios'
import { API_URL } from '../config'
import { useLoginStore } from '@/stores/login'
import * as v from 'valibot'
import { type Pagination } from '../common'
import { OrganizationSchema } from '../organizations/organizations'
import { savePreference } from '@nethesis/vue-components'

export const APPLICATIONS_KEY = 'applications'
export const APPLICATIONS_TOTAL_KEY = 'applicationsTotal'
export const APPLICATIONS_TABLE_ID = 'applicationsTable'
export const SHOW_UNASSIGNED_APPS_NOTIFICATION = 'showUnassignedAppsNotification'

const applicationLogos = import.meta.glob('../../assets/application_logos/*.svg', {
  eager: true,
  import: 'default',
}) as Record<string, string>

// Customer an unassigned application is probably meant for, inferred by the
// backend from its hostnames, label or user domain (include_suggestions=true)
export const SuggestedOrganizationSchema = v.object({
  logto_id: v.string(),
  name: v.string(),
  type: v.string(),
  source: v.string(),
  matched: v.string(),
})

export const ApplicationSchema = v.object({
  id: v.string(),
  module_id: v.string(),
  instance_of: v.string(),
  name: v.string(),
  display_name: v.string(),
  version: v.string(),
  // image the module runs, e.g. ghcr.io/nethesis/nethvoice
  source: v.nullish(v.string()),
  status: v.string(),
  node_id: v.number(),
  node_label: v.optional(v.string()),
  url: v.optional(v.string()),
  notes: v.optional(v.string()),
  rebranding_enabled: v.optional(v.boolean()),
  has_errors: v.boolean(),
  inventory_data: v.record(v.string(), v.any()),
  system: v.object({
    id: v.string(),
    name: v.string(),
  }),
  organization: v.optional(OrganizationSchema),
  suggested_organization: v.optional(SuggestedOrganizationSchema),
  created_at: v.string(),
  last_inventory_at: v.string(),
})

export type Application = v.InferOutput<typeof ApplicationSchema>

// FQDNs the module publishes, as reported by the NS8 inventory
// (inventory_data.fqdns). Empty when the module has no HTTP route.
export function getFqdns(application: Pick<Application, 'inventory_data'>): string[] {
  const fqdns = application.inventory_data?.fqdns
  return Array.isArray(fqdns)
    ? fqdns.filter((fqdn): fqdn is string => typeof fqdn === 'string' && fqdn !== '')
    : []
}

// Whether the NS8 inventory reports a newer version of the module
// Certified applications have certification level 4 or 5
// (inventory_data.certification_level), the ones the list shows by default.
export function isCertified(application: Pick<Application, 'inventory_data'>): boolean {
  const level = application.inventory_data?.certification_level
  return level === 4 || level === 5
}

// Image each application of our products is released with
const OFFICIAL_IMAGES: Record<string, string> = {
  nethvoice: 'ghcr.io/nethesis/nethvoice',
  webtop: 'ghcr.io/nethserver/webtop',
  mail: 'ghcr.io/nethserver/mail',
  roundcubemail: 'ghcr.io/nethserver/roundcubemail',
  nextcloud: 'ghcr.io/nethserver/nextcloud',
  samba: 'ghcr.io/nethserver/samba',
}

export type CertificationIssue = 'unofficial_image' | 'unofficial_repository'

// Why an application of our products is not certified: it runs another image,
// or the official one installed from a repository that is not ours. Undefined
// for certified applications and for the ones of other products.
export function getCertificationIssue(
  application: Pick<Application, 'inventory_data' | 'instance_of' | 'source'>,
): CertificationIssue | undefined {
  const officialImage = OFFICIAL_IMAGES[application.instance_of]

  if (!officialImage || isCertified(application)) {
    return undefined
  }
  return application.source === officialImage ? 'unofficial_repository' : 'unofficial_image'
}

// (inventory_data.update_available). False when it was never reported.
export function isUpdateAvailable(application: Pick<Application, 'inventory_data'>): boolean {
  return application.inventory_data?.update_available === true
}

interface ApplicationsResponse {
  code: number
  message: string
  data: {
    applications: Application[]
    pagination: Pagination
  }
}

interface ApplicationsTotalResponse {
  code: number
  message: string
  data: {
    total: number
    unassigned: number
    assigned: number
    with_errors: number
    by_type: {
      mail: number
      webtop: number
      nethvoice: number
      nextcloud: number
    }
    by_status: {
      assigned: number
      unassigned: number
    }
  }
}

// certified: certification level 4 or 5, what the list shows by default
export type ApplicationCertification = 'certified' | 'uncertified' | 'all'

// whether the application is bound to a user domain
export type ApplicationUserDomain = 'any' | 'bound' | 'unbound'

export const isApplicationCertification = (value: unknown): value is ApplicationCertification =>
  value === 'certified' || value === 'uncertified' || value === 'all'

export const isApplicationUserDomain = (value: unknown): value is ApplicationUserDomain =>
  value === 'any' || value === 'bound' || value === 'unbound'

export const getQueryStringParams = (
  pageNum: number,
  pageSize: number,
  textFilter: string | null,
  typeFilter: string[],
  versionFilter: string[],
  systemFilter: string[],
  organizationFilter: string[],
  sortBy: string | null,
  sortDescending: boolean,
  parentOrganizationFilter: string[] = [],
  certification: ApplicationCertification = 'certified',
  userDomain: ApplicationUserDomain = 'any',
) => {
  const searchParams = new URLSearchParams({
    // the list shows who an unassigned application is probably meant for
    include_suggestions: 'true',
    page: pageNum.toString(),
    page_size: pageSize.toString(),
    sort_by: sortBy || '',
    sort_direction: sortDescending ? 'desc' : 'asc',
  })
  appendFilterParams(
    searchParams,
    textFilter,
    typeFilter,
    versionFilter,
    systemFilter,
    organizationFilter,
    parentOrganizationFilter,
    certification,
    userDomain,
  )
  return searchParams.toString()
}

// the export takes the same filters as the list, so the file carries exactly
// the rows shown on screen
export const getQueryStringParamsForExport = (
  format: 'csv' | 'pdf',
  textFilter: string,
  typeFilter: string[],
  versionFilter: string[],
  systemFilter: string[],
  organizationFilter: string[],
  sortBy: string,
  sortDescending: boolean,
  parentOrganizationFilter: string[] = [],
  certification: ApplicationCertification = 'certified',
  userDomain: ApplicationUserDomain = 'any',
) => {
  const searchParams = new URLSearchParams({
    format,
    sort_by: sortBy,
    sort_direction: sortDescending ? 'desc' : 'asc',
  })
  appendFilterParams(
    searchParams,
    textFilter,
    typeFilter,
    versionFilter,
    systemFilter,
    organizationFilter,
    parentOrganizationFilter,
    certification,
    userDomain,
  )
  return searchParams.toString()
}

const appendFilterParams = (
  searchParams: URLSearchParams,
  textFilter: string | null,
  typeFilter: string[],
  versionFilter: string[],
  systemFilter: string[],
  organizationFilter: string[],
  parentOrganizationFilter: string[],
  certification: ApplicationCertification,
  userDomain: ApplicationUserDomain,
) => {
  if (textFilter?.trim()) {
    searchParams.append('search', textFilter)
  }

  typeFilter.forEach((product) => {
    searchParams.append('type', product)
  })

  versionFilter.forEach((version) => {
    searchParams.append('version', version)
  })

  systemFilter.forEach((systemId) => {
    searchParams.append('system_id', systemId)
  })

  organizationFilter.forEach((orgId) => {
    searchParams.append('organization_id', orgId)
  })

  // "Managed by": the applications whose company (or, unassigned, their
  // system's company) sits anywhere in the subtree of these organizations
  parentOrganizationFilter.forEach((orgId) => {
    searchParams.append('parent_organization_id', orgId)
  })

  // certified is the server default
  if (certification !== 'certified') {
    searchParams.append('certification', certification)
  }

  if (userDomain !== 'any') {
    searchParams.append('user_domain', userDomain)
  }
}

export const getDisplayName = (app: Application) => {
  if (app.display_name) {
    return `${app.display_name} (${app.module_id})`
  } else {
    return app.module_id
  }
}

export const getApplicationLogo = (appId: string) => {
  return (
    applicationLogos[`../../assets/application_logos/${appId}.svg`] ??
    new URL(`../../assets/system_logos/nethserver.svg`, import.meta.url).href
  )
}

export const saveShowUnassignedAppsNotificationToStorage = (show: boolean) => {
  const loginStore = useLoginStore()
  const username = loginStore.userInfo?.email

  if (username) {
    savePreference(SHOW_UNASSIGNED_APPS_NOTIFICATION, show, username)
  }
}

export const getApplications = (
  pageNum: number,
  pageSize: number,
  textFilter: string,
  typeFilter: string[],
  versionFilter: string[],
  systemFilter: string[],
  organizationFilter: string[],
  sortBy: string,
  sortDescending: boolean,
  parentOrganizationFilter: string[] = [],
  certification: ApplicationCertification = 'certified',
  userDomain: ApplicationUserDomain = 'any',
) => {
  const loginStore = useLoginStore()
  const params = getQueryStringParams(
    pageNum,
    pageSize,
    textFilter,
    typeFilter,
    versionFilter,
    systemFilter,
    organizationFilter,
    sortBy,
    sortDescending,
    parentOrganizationFilter,
    certification,
    userDomain,
  )

  return axios
    .get<ApplicationsResponse>(`${API_URL}/applications?${params}`, {
      headers: { Authorization: `Bearer ${loginStore.jwtToken}` },
    })
    .then((res) => res.data.data)
}

export const getExport = (
  format: 'csv' | 'pdf',
  textFilter: string,
  typeFilter: string[],
  versionFilter: string[],
  systemFilter: string[],
  organizationFilter: string[],
  sortBy: string,
  sortDescending: boolean,
  parentOrganizationFilter: string[] = [],
  certification: ApplicationCertification = 'certified',
  userDomain: ApplicationUserDomain = 'any',
) => {
  const loginStore = useLoginStore()
  const params = getQueryStringParamsForExport(
    format,
    textFilter,
    typeFilter,
    versionFilter,
    systemFilter,
    organizationFilter,
    sortBy,
    sortDescending,
    parentOrganizationFilter,
    certification,
    userDomain,
  )

  return axios
    .get<Blob>(`${API_URL}/applications/export?${params}`, {
      headers: { Authorization: `Bearer ${loginStore.jwtToken}` },
      // binary body: reading it as text would corrupt the PDF
      responseType: 'blob',
    })
    .then((res) => res.data)
}

export const assignOrganization = (organizationId: string, applicationId: string) => {
  const loginStore = useLoginStore()

  return axios.patch<Application>(
    `${API_URL}/applications/${applicationId}/assign`,
    { organization_id: organizationId },
    {
      headers: { Authorization: `Bearer ${loginStore.jwtToken}` },
    },
  )
}

export const putApplication = (application: Application) => {
  const loginStore = useLoginStore()

  return axios.put<Application>(`${API_URL}/applications/${application.id}`, application, {
    headers: { Authorization: `Bearer ${loginStore.jwtToken}` },
  })
}

export const getApplicationsTotal = () => {
  const loginStore = useLoginStore()

  return axios
    .get<ApplicationsTotalResponse>(`${API_URL}/applications/totals`, {
      headers: { Authorization: `Bearer ${loginStore.jwtToken}` },
    })
    .then((res) => res.data.data)
}
