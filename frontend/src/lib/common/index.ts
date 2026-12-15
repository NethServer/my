import { isAxiosError } from 'axios'
import type { NeDropdownItem } from '@nethesis/vue-components'

export const MIN_SEARCH_LENGTH = 2

export const OPTIONS_PAGE_SIZE = 50

// The ids of the options selected in a filter, as one value to watch: a combobox
// of the all filters drawer gives back an equal copy of its selection when it
// mounts, and comparing the arrays would take that copy for a change
export const joinOptionIds = (options: { id: string }[]) =>
  options.map((option) => option.id).join(',')

export interface Pagination {
  has_next: boolean
  has_prev: boolean
  page: number
  page_size: number
  total_count: number
  total_pages: number
}

export type Focusable = { focus(): void }

// utility to build query string params for pagination, filtering and sorting
export const getQueryStringParams = (
  pageNum: number,
  pageSize: number,
  textFilter: string | null,
  sortBy: string | null,
  sortDescending: boolean,
) => {
  const searchParams = new URLSearchParams({
    page: pageNum.toString(),
    page_size: pageSize.toString(),
    sort_by: sortBy || '',
    sort_direction: sortDescending ? 'desc' : 'asc',
  })

  if (textFilter?.trim()) {
    searchParams.append('search', textFilter)
  }
  return searchParams.toString()
}

// normalize a string: lowercase and remove spaces
export const normalize = (str: string) => {
  return str.toLowerCase().replace(/\s+/g, '_')
}

export interface TextToken {
  type: 'text' | 'url'
  value: string
}

// Splits a free-form string into ordered text/URL tokens, so callers can
// render the text with the URLs turned into inline links. Only http/https
// URLs (validated via the URL constructor, trailing sentence punctuation
// stripped) become `url` tokens, so their value is safe to bind to an anchor
// href without risking javascript:/data: injection; anything else stays inside
// `text` tokens.
export const tokenizeText = (text: string): TextToken[] => {
  if (!text) return []

  const tokens: TextToken[] = []
  let lastIndex = 0

  for (const match of text.matchAll(/\bhttps?:\/\/[^\s<>"']+/gi)) {
    // Trailing punctuation is usually sentence punctuation, not part of the URL.
    const raw = match[0].replace(/[.,;:!?)\]}]+$/, '')
    const start = match.index

    try {
      const url = new URL(raw)
      if (url.protocol !== 'http:' && url.protocol !== 'https:') continue
    } catch {
      // Not a valid URL — leave it as plain text.
      continue
    }

    if (start > lastIndex) {
      tokens.push({ type: 'text', value: text.slice(lastIndex, start) })
    }
    tokens.push({ type: 'url', value: raw })
    lastIndex = start + raw.length
  }

  if (lastIndex < text.length) {
    tokens.push({ type: 'text', value: text.slice(lastIndex) })
  }

  return tokens
}

// Extracts the http(s) URLs found in a free-form string, in order and
// de-duplicated. Safe to bind to an anchor href (see tokenizeText).
export const extractUrls = (text: string): string[] => {
  const seen = new Set<string>()
  const urls: string[] = []

  for (const token of tokenizeText(text)) {
    if (token.type === 'url' && !seen.has(token.value)) {
      seen.add(token.value)
      urls.push(token.value)
    }
  }

  return urls
}

export const abbreviateNumber = (
  value: number,
  locale = navigator.language,
  minValue = 10_000,
  decimals = 1,
): string => {
  if (Math.abs(value) < minValue) {
    return String(value)
  }
  return new Intl.NumberFormat(locale, {
    notation: 'compact',
    minimumFractionDigits: 0,
    maximumFractionDigits: decimals,
  }).format(value)
}

// name of a downloaded export, e.g. "users-2026-09-29.pdf": the resource name
// as a slug plus the local date of the export
export const exportFileName = (name: string, format: 'pdf' | 'csv', date = new Date()) => {
  const slug = name
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
  const day = [
    date.getFullYear(),
    String(date.getMonth() + 1).padStart(2, '0'),
    String(date.getDate()).padStart(2, '0'),
  ].join('-')
  return `${slug || 'export'}-${day}.${format}`
}

// the backend refuses an export whose filters match more rows than a file
// may hold, and says how many rows matched and what the limit is
export const getExportLimitError = (error: unknown): { total: number; max: number } | undefined => {
  if (!isAxiosError(error) || error.response?.status !== 400) {
    return undefined
  }
  const payload = error.response.data as
    { data?: { total_count?: unknown; max_limit?: unknown } } | undefined
  const total = payload?.data?.total_count
  const max = payload?.data?.max_limit
  if (typeof total !== 'number' || typeof max !== 'number') {
    return undefined
  }
  return { total, max }
}

export const downloadFile = (fileData: Blob | string, filename: string, type: 'pdf' | 'csv') => {
  const mimeType = type === 'pdf' ? 'application/pdf' : 'text/csv;charset=utf-8;'

  // a Blob keeps binary bodies (PDF) byte for byte; text is wrapped as is
  const blob = fileData instanceof Blob ? fileData : new Blob([fileData], { type: mimeType })

  // Create a download link
  const link = document.createElement('a')
  link.href = URL.createObjectURL(blob)
  link.download = filename

  // Trigger the download
  link.click()

  // Clean up the URL object
  URL.revokeObjectURL(link.href)
}

// Kebab menu items with the danger ones last, behind a divider when other items
// precede them. NeDropdown renders an item whose id contains "divider" as a
// separator line.
export const withDangerItemsLast = (items: NeDropdownItem[]): NeDropdownItem[] => {
  const safeItems = items.filter((item) => !item.danger)
  const dangerItems = items.filter((item) => item.danger)
  if (safeItems.length === 0 || dangerItems.length === 0) {
    return [...safeItems, ...dangerItems]
  }
  return [...safeItems, { id: 'divider' }, ...dangerItems]
}
