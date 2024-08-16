import { Controller, useFormContext } from 'react-hook-form';
import { InputPhone, InputPhoneProps } from '@oolio-group/design-ui-react';
// ----------------------------------------------------------------------

type Props = InputPhoneProps & {
  name: string;
};

export function RHFPhoneField({ name, type, ...other }: Props) {
  const { control } = useFormContext();

  return (
    <Controller
      name={name}
      control={control}
      render={({ field, fieldState: { error, invalid, isDirty } }) => (
        <InputPhone
          {...field}
          name={name}
          type={type}
          title="Phone number"
          errorMessage={error?.message}
          containerStyles="inputHalf"
          placeholder="Enter phone..."
          verified={!isDirty ? undefined : !invalid}
          {...other}
        />
      )}
    />
  );
}
