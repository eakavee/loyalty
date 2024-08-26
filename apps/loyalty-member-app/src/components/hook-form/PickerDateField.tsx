import { Controller, useFormContext } from 'react-hook-form';
import { PickerDate, PickerDateProps } from '@oolio-group/design-ui-react';
// ----------------------------------------------------------------------

type Props = Omit<PickerDateProps, 'onChange'> & {
  name: string;
};

export function PickerDateField({ name, ...other }: Props) {
  const { control } = useFormContext();

  return (
    <Controller
      name={name}
      control={control}
      render={({ field, fieldState: { error } }) => (
        <PickerDate
          {...field}
          title="Date"
          errorMessage={error?.message}
          value={field.value}
          onChange={date =>
            field.onChange(date, { shouldValidate: true })
          }
          {...other}
        />
      )}
    />
  );
}
