'use client';

import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { z as zod } from 'zod';
import { zodResolver } from '@hookform/resolvers/zod';

import { ButtonText, showNotification } from '@oolio-group/design-ui-react';

import { Form } from '@/components/hook-form';
import { Field } from '@/components/hook-form/Fields';
import { useProgramContext } from '@/components/program';

import styles from './enrol.module.css';
import { EnrolmentSchema } from './enrol.schema';
import { Member } from '@oolio-group/loyalty-sdk';
import { useRouter } from 'next/navigation';
// ----------------------------------------------------------------------

export type EnrolmentSchemaType = zod.infer<typeof EnrolmentSchema>;

export function EnrolmentForm() {
  const { program, slug } = useProgramContext();
  const [loading, setLoading] = useState(false);
  const router = useRouter();

  const defaultValues = {
    firstName: '',
    lastName: '',
    phone: undefined,
    email: '',
    bod: undefined,
    postalCode: '',
  };

  const methods = useForm<EnrolmentSchemaType>({
    resolver: zodResolver(EnrolmentSchema),
    defaultValues,
    mode: 'all',
  });

  const {
    handleSubmit,
    formState: { errors },
  } = methods;

  const onSubmit = handleSubmit(async data => {
    try {
      setLoading(true);
      const response = await fetch(`/api/${program?.orgId}/member`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(data),
      });

      if (response.ok) {
        const member = (await response.json()) as Member;
        router.push(
          `/${slug}/enrolled?id=${member.id}&memberCode=${member.code}`,
        );
      } else {
        const err = await response.json();
        showNotification({
          message: err?.message || 'Error',
          type: 'toast',
          style: 'negative',
        });
      }
    } catch (err) {
      showNotification({
        message: err instanceof Error ? err.message : 'Error',
        type: 'toast',
        style: 'negative',
      });
    } finally {
      setLoading(false);
    }
  });

  return (
    <>
      <Form methods={methods} onSubmit={onSubmit} className={styles.form}>
        <Field.Text
          name="firstName"
          id="input-firstName"
          title="First Name"
          placeholder="Enter first name..."
          errorMessage={errors.firstName?.message && errors.lastName?.message}
        />
        <Field.Text
          name="lastName"
          id="input-lastName"
          title="Last Name"
          placeholder="Enter last name..."
          errorMessage={errors.firstName?.message && errors.lastName?.message}
        />
        <Field.Phone name="phone" id="input-phone" title="Phone Number" />
        <Field.Email name="email" id="input-email" title="Email Address" />
        <Field.Date name="dob" id="pick-birthday" title="Birthday" />
        <Field.Text
          name="postalCode"
          id="input-postalCode"
          title="Postal Code"
          placeholder="Enter postal code..."
        />
        <ButtonText
          type="submit"
          id="btn-enrol"
          height={50}
          label="Enrol"
          buttonStyle="primary"
          loading={loading}
        />
      </Form>
      <div className={styles.footer}>
        <p>
          By joining our loyalty program, you understand that your personal
          information will be handled in accordance with our{' '}
          <a
            target="_blank"
            href="https://www.oolio.com/legal/oolio-platform/privacy-policy"
          >
            Privacy Policy
          </a>
          .
        </p>
      </div>
    </>
  );
}
