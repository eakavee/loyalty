import { Controller, useFormContext } from 'react-hook-form';
import { SelectDate, SelectDateProps } from '@oolio-group/design-ui-react';
// ----------------------------------------------------------------------

type Props = SelectDateProps & {
  name: string;
};

export function SelectDateField({ name, ...other }: Props) {
  const { control, setValue } = useFormContext();

  return (
    <Controller
      name={name}
      control={control}
      render={({ field, fieldState: { error } }) => (
        <SelectDate
          {...field}
          title="Date"
          errorMessage={error?.message}
          containerStyles="inputHalf"
          placeholder="Enter date..."
          value={field.value}
          onChange={newValue =>
            setValue(name, newValue, { shouldValidate: true })
          }
          {...other}
        />
      )}
    />
  );
}
