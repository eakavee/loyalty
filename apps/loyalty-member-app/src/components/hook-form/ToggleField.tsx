import { Controller, useFormContext } from 'react-hook-form';
import { InputToggleProps, InputToggle } from '@oolio-group/design-ui-react';
// ----------------------------------------------------------------------

type Props = InputToggleProps & {
  name: string;
};

export function ToggleField({ name, type, ...other }: Props) {
  const { control } = useFormContext();

  return (
    <Controller
      name={name}
      control={control}
      render={({ field }) => (
        <InputToggle
          {...field}
          state={field.value}
          onToggle={value => field.onChange(value)}
          {...other}
        />
      )}
    />
  );
}
