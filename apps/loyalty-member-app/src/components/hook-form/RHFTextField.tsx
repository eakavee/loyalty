import { Controller, useFormContext } from 'react-hook-form';
import { InputText, InputTextProps } from '@oolio-group/design-ui-react';
// ----------------------------------------------------------------------

type Props = InputTextProps & {
  name: string;
};

export function RHFTextField({ name, type, ...other }: Props) {
  const { control } = useFormContext();

  return (
    <Controller
      name={name}
      control={control}
      render={({ field, fieldState: { error } }) => (
        <InputText
          {...field}
          type={type}
          title="Name"
          errorMessage={error?.message}
          containerStyles="inputHalf"
          placeholder="Enter name..."
          {...other}
        />
      )}
    />
  );
}
