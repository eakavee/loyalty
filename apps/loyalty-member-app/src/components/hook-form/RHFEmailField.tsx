import { Controller, useFormContext } from 'react-hook-form';
import { InputEmail, InputEmailProps } from '@oolio-group/design-ui-react';
// ----------------------------------------------------------------------

type Props = InputEmailProps & {
  name: string;
};

export function RHFEmailField({ name, type, ...other }: Props) {
  const { control } = useFormContext();

  return (
    <Controller
      name={name}
      control={control}
      render={({ field, fieldState: { error } }) => (
        <InputEmail
          {...field}
          type={type}
          title="Email Address"
          errorMessage={error?.message}
          containerStyles="inputHalf"
          placeholder="Enter email..."
          {...other}
        />
      )}
    />
  );
}
