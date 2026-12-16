//  Copyright (C) 2026 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import type { LocationQuery } from 'vue-router'
import type { NeDropdownFilterV2Option } from '@nethesis/vue-components'
import {
  isApplicationCertification,
  isApplicationUserDomain,
  type ApplicationCertification,
  type ApplicationUserDomain,
} from '@/lib/applications/applications'

export interface ApplicationsLinkFilters {
  organization?: NeDropdownFilterV2Option
  parentOrganization?: NeDropdownFilterV2Option
  type?: NeDropdownFilterV2Option
  // undefined keeps the default level
  certifications?: ApplicationCertification[]
  userDomains: ApplicationUserDomain[]
}

const getOption = (id: unknown, label: unknown): NeDropdownFilterV2Option | undefined =>
  typeof id === 'string' && !!id && typeof label === 'string' && !!label ? { id, label } : undefined

// The filters a link to the applications asks for, such as the NethVoice license card;
// undefined when it asks for none. The filters render the label carried by the
// selection: the links pass the organization and type names, as they may not be
// among the options the dropdowns loaded.
export function getApplicationsLinkFilters(
  query: LocationQuery,
): ApplicationsLinkFilters | undefined {
  const organization = getOption(query.organization_id, query.organization_name)
  const parentOrganization = getOption(query.parent_organization_id, query.parent_organization_name)
  const type = getOption(query.type, query.type_name)
  const { certification, user_domain: userDomain } = query

  // `all` clears the certification filter, which shows every application
  let certifications: ApplicationCertification[] | undefined
  if (certification === 'all') {
    certifications = []
  } else if (isApplicationCertification(certification)) {
    certifications = [certification]
  }
  const hasUserDomain = isApplicationUserDomain(userDomain)

  if (!organization && !parentOrganization && !type && !certifications && !hasUserDomain) {
    return undefined
  }
  return {
    organization,
    parentOrganization,
    type,
    certifications,
    // a link opens the list on what it counts: every application, unless it asks
    // for the ones bound to a user domain or the others
    userDomains: hasUserDomain ? [userDomain] : [],
  }
}
