//  Copyright (C) 2026 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

/**
 * The locale and the translated labels of the date pickers of
 * @nethesis/vue-components, whose defaults are English. Bind `calendarProps`
 * to NeDateRangeFilter and `fieldProps` to NeDatePicker: the filter does not
 * accept the labels of the field, which would land on its root element.
 */
export function useDatePickerProps() {
  const { t, locale } = useI18n()

  const calendarProps = computed(() => ({
    locale: locale.value,
    cancelLabel: t('common.cancel'),
    selectLabel: t('ne_date_picker.select'),
    presetsLabel: t('ne_date_picker.presets'),
    previousMonthLabel: t('ne_date_picker.previous_month'),
    nextMonthLabel: t('ne_date_picker.next_month'),
    previousYearLabel: t('ne_date_picker.previous_year'),
    nextYearLabel: t('ne_date_picker.next_year'),
    previousYearsLabel: t('ne_date_picker.previous_years'),
    nextYearsLabel: t('ne_date_picker.next_years'),
    chooseMonthLabel: t('ne_date_picker.choose_month'),
    chooseYearLabel: t('ne_date_picker.choose_year'),
    chooseEndDateLabel: t('ne_date_picker.choose_end_date'),
  }))

  const fieldProps = computed(() => ({
    ...calendarProps.value,
    optionalLabel: t('common.optional'),
    chooseDateLabel: t('ne_date_picker.choose_date'),
    chooseTimeLabel: t('ne_date_picker.choose_time'),
    clearLabel: t('ne_date_picker.clear'),
    invalidDateLabel: t('ne_date_picker.invalid_date'),
    invalidRangeLabel: t('ne_date_picker.invalid_range'),
    invalidDateTimeLabel: t('ne_date_picker.invalid_date_time'),
    invalidTimeLabel: t('ne_date_picker.invalid_time'),
    unavailableDateLabel: t('ne_date_picker.unavailable_date'),
    unavailableTimeLabel: t('ne_date_picker.unavailable_time'),
    hoursLabel: t('ne_date_picker.hours'),
    minutesLabel: t('ne_date_picker.minutes'),
    secondsLabel: t('ne_date_picker.seconds'),
    dayPeriodLabel: t('ne_date_picker.day_period'),
    increaseHoursLabel: t('ne_date_picker.increase_hours'),
    decreaseHoursLabel: t('ne_date_picker.decrease_hours'),
    increaseMinutesLabel: t('ne_date_picker.increase_minutes'),
    decreaseMinutesLabel: t('ne_date_picker.decrease_minutes'),
    increaseSecondsLabel: t('ne_date_picker.increase_seconds'),
    decreaseSecondsLabel: t('ne_date_picker.decrease_seconds'),
  }))

  return { calendarProps, fieldProps }
}
