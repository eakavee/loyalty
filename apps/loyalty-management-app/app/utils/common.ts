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
export const transformData = <T extends Record<string, any>, K extends keyof T>(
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
