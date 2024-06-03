import {
  Option,
  OptionGroup,
  SelectMultiple as SelectMultipleDropdown,
  SelectMultipleProps,
} from '@oolio-group/design-ui-react';
import { useMemo } from 'react';
import { ALL_OPTIONS } from '~/constants/common';

type Props = SelectMultipleProps & {
  selectAllLabel?: string;
};

/**
 * transformData returns the selected values for multiple select component
 * @param fieldValue is the array of selections
 * @param allOptions is the array of all opitions available
 * @returns array of selected values
 */
export const getSelectionValue = (
  fieldValue: (string | number)[] | undefined,
  allOptions: Option[],
) => {
  if (fieldValue?.length === allOptions?.length) {
    // if all the values after manually selected, set selectedValue as ALL
    return [ALL_OPTIONS];
  } else if (
    // if ALL is present but we manually select values, remove ALL
    fieldValue?.includes(ALL_OPTIONS) &&
    fieldValue?.length > 1
  ) {
    return fieldValue?.filter(value => value !== ALL_OPTIONS);
  } else {
    // by default return fieldValue
    return fieldValue ?? [];
  }
};

export default function SelectMultiple(props: Props) {
  const {
    id,
    title,
    options,
    placeholder,
    containerStyles,
    errorMessage,
    selectedOptions,
    selectAllLabel,
  } = props;

  const flattenedOptions = useMemo(() => {
    return options
      .map(opt => {
        if ('options' in opt) {
          return opt.options;
        }
        return opt;
      })
      .flat();
  }, [options]);

  const optionWithDefault: Option[] = useMemo(() => {
    const defaultOption: Option = {
      label: selectAllLabel || 'Select All',
      value: ALL_OPTIONS,
    };

    return [defaultOption].concat(options as Option[]);
  }, [options, selectAllLabel]);

  const handleOnChange = (selected: (string | number)[]) => {
    if (selected.find(val => val === ALL_OPTIONS) && selected.length === 1) {
      //this case handle the scenario where only all options is selected
      return props.onChange?.(flattenedOptions.map(option => option.value));
    } else if (selected[selected?.length - 1] === ALL_OPTIONS) {
      //this case handle the scenario where all options is selected after other options
      return props.onChange?.(flattenedOptions.map(option => option.value));
    }
    return props.onChange?.(
      selected.filter(selection => selection !== ALL_OPTIONS),
    );
  };

  return (
    <SelectMultipleDropdown
      {...props}
      id={id}
      title={title}
      options={optionWithDefault}
      placeholder={placeholder}
      containerStyles={containerStyles}
      errorMessage={errorMessage}
      selectedOptions={getSelectionValue(selectedOptions, flattenedOptions)}
      onChange={selected => {
        handleOnChange(selected);
      }}
    />
  );
}
