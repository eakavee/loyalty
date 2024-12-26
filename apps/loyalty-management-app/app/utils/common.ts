import type { SubmitTarget } from 'react-router-dom/dist/dom';

/**
 * convert FormData to a typed object
 * @param data the form data to convert
 * @returns the object after convertion
 */
export const formDataToObject = <T = unknown>(data: FormData): T => {
  const keys = Array.from(data.keys());

  return keys.reduce(
    (acc, key) => ({
      ...acc,
      [key]: data.get(key),
    }),
    {} as T,
  );
};

/**
 * Use this method to convert object to submit target, avoid null values to end up as "null"
 * @param data the object to filter
 * @returns final object without null fields
 */
export const filterNullableToSubmit = <T extends { [key: string]: unknown }>(
  data: T,
) => {
  Object.keys(data).forEach(key => {
    if (data[key] == null) {
      delete data[key];
    }
  });
  return data as SubmitTarget;
};

/**
 * transformData converts array of objects into an array usable for Select component
 * @param data is the array of object
 * @param labelKey is the label key
 * @param valueKey is the value key
 * @returns final array of object with label and value keys
 */
export const transformData = <T, K extends keyof T>(
  data: T[],
  labelKey: K,
  valueKey: K,
) => {
  if (!data) {
    return [];
  }
  return data.map(item => ({
    label: item[labelKey],
    value: item[valueKey],
  }));
};

const MINUS_SIGN = '-';
const DECIMAL_POINT = '.';

/**
 * Formats a given string to a digits-only string, optionally allowing a negative sign and limiting decimal places.
 *
 * @param {string} value - The input string to be formatted.
 * @param {boolean} [allowNegative=false] - Whether to allow negative numbers.
 * @param {number} [maxLength=8] - The maximum length of the resulting string, excluding the decimal point and decimals.
 * @param {number} [decimals=2] - The maximum number of decimal places allowed.
 * @returns {string} The formatted digits-only string.
 */
export const formatToDigitsStr = (
  value: string,
  allowNegative?: boolean,
  maxLength = 8,
  decimals = 2,
): string => {
  // Create a regular expression to remove unwanted characters.
  const regex = new RegExp(allowNegative ? '[^0-9\\.-]' : '[^0-9\\.]', 'gi');

  // If negative numbers are allowed, remove any additional minus signs.
  if (allowNegative) {
    value = value[0] + value.substr(1).replace(MINUS_SIGN, '');
  }
  // Find the index of the decimal point in the value.
  const indexOfDecimalPoint = value.indexOf(DECIMAL_POINT);
  // If a decimal point exists, ensure there is only one in the string.
  if (indexOfDecimalPoint >= 0) {
    value =
      value.substr(0, indexOfDecimalPoint + 1) +
      value.substr(indexOfDecimalPoint + 1).replace(DECIMAL_POINT, '');
  }
  // Remove all non-digit characters (except allowed ones) from the value.
  let onlyDigitValue = (value || '').replace(regex, '');
  // Calculate the number of decimals currently in the value.
  const numberOfDecimals =
    indexOfDecimalPoint >= 0
      ? onlyDigitValue.substr(indexOfDecimalPoint + 1).length
      : 0;
  // If the number of decimals exceeds the allowed limit, trim the excess.
  if (numberOfDecimals > decimals) {
    onlyDigitValue = onlyDigitValue.substring(
      0,
      onlyDigitValue.length - (numberOfDecimals - decimals),
    );
  }
  // If no decimals are allowed, remove the decimal point.
  if (decimals == 0) {
    onlyDigitValue = onlyDigitValue.replace(/\./g, '');
  }
  // Check if the first character is a minus sign.
  const isHavingMinus = onlyDigitValue[0] === MINUS_SIGN;
  // Return the formatted string, ensuring it does not exceed the maximum length.
  return onlyDigitValue.substr(0, isHavingMinus ? maxLength + 1 : maxLength);
};

export const convertFileToBase64 = (
  file: File,
): Promise<string | ArrayBuffer | null> => {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.readAsDataURL(file);
    reader.onload = () => resolve(reader.result);
    reader.onerror = reject;
  });
};

/**
 * Converts an epoch timestamp (in milliseconds) to a formatted date string.
 *
 * @param {number} epochMillis - The epoch timestamp in milliseconds.
 * @returns {string} A formatted date string in the format "MMM DD, YYYY" (e.g., "Dec 31, 2024").
 *
 * @example
 * // returns "Dec 31, 2024"
 * formatEpochToDateString(1735689600000);
 */
export const formatEpochToDateString = (epochMillis: number): string => {
  const date = new Date(epochMillis); // Convert milliseconds to a Date object
  // Format the date to "Dec 31, 2024"

  return date.toLocaleDateString('en-US', {
    month: 'short',
    day: '2-digit',
    year: 'numeric',
  });
};
