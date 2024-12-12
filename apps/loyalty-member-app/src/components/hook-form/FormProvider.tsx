import { FormHTMLAttributes } from 'react';
import type { UseFormReturn } from 'react-hook-form';
import { FormProvider as RHFForm } from 'react-hook-form';
// ----------------------------------------------------------------------

type Props = {
  children: React.ReactNode;
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  methods: UseFormReturn<any>;
} & FormHTMLAttributes<HTMLFormElement>;

export function Form({ children, methods, ...other }: Props) {
  return (
    <RHFForm {...methods}>
      <form {...other}>{children}</form>
    </RHFForm>
  );
}
