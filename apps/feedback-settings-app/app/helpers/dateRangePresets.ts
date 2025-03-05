import { subDays } from 'date-fns/subDays';
import { DatePreset } from '~/types/dateRange';

export const dateRangePreset = [
  {
    label: 'Today',
    value: DatePreset.TODAY,
  },
  {
    label: 'Yesterday',
    value: DatePreset.YESTERDAY,
  },
  {
    label: 'This Week',
    value: DatePreset.THIS_WEEK,
  },
  {
    label: 'Last Week',
    value: DatePreset.LAST_WEEK,
  },
  {
    label: 'This Month',
    value: DatePreset.THIS_MONTH,
  },
  {
    label: 'Last Month',
    value: DatePreset.LAST_MONTH,
  },
  {
    label: 'This Year',
    value: DatePreset.THIS_YEAR,
  },
  {
    label: 'Last Year',
    value: DatePreset.LAST_YEAR,
  },
];

export const getDateRangePresets = (value: DatePreset) => {
  const today = new Date();
  let start = today;
  let end = today;
  switch (value) {
    case DatePreset.TODAY:
      start = today;
      break;
    case DatePreset.YESTERDAY:
      start = subDays(today, 2);
      end = subDays(today, 1);
      break;
    case DatePreset.THIS_WEEK:
      start = subDays(today, today.getDay());
      break;
    case DatePreset.LAST_WEEK:
      start = subDays(today, today.getDay() + 7);
      end = subDays(today, today.getDay() + 1);
      break;
    case DatePreset.THIS_MONTH:
      start = new Date(today.getFullYear(), today.getMonth(), 1);
      break;
    case DatePreset.LAST_MONTH:
      start = new Date(today.getFullYear(), today.getMonth() - 1, 1);
      end = new Date(today.getFullYear(), today.getMonth(), 0);
      break;
    case DatePreset.THIS_YEAR:
      start = new Date(today.getFullYear(), 0, 1);
      break;
    case DatePreset.LAST_YEAR:
      start = new Date(today.getFullYear() - 1, 0, 1);
      end = new Date(today.getFullYear(), 0, 0);
      break;
  }
  return { start, end };
};
