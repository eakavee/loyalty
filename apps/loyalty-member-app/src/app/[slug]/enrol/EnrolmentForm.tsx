'use client';

import { useRouter } from 'next/navigation';
import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';

import { ButtonText, showNotification } from '@oolio-group/design-ui-react';
import { Member } from '@oolio-group/loyalty-sdk';

import { Form } from '@/components/hook-form';
import { Field } from '@/components/hook-form/Fields';
import { useProgramContext } from '@/components/program';
import {
  EnrolmentSchema,
  EnrolmentSchemaType,
} from '@/components/hook-form/schemas/enrol.schema';
import { createMember } from '@/actions/member';
import styles from './enrol.module.css';
import { getButtonTextStyles } from '../../../../utils/color';
// ----------------------------------------------------------------------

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

      const response = await createMember(program.orgId, data);

      if ('error' in response && response.error) {
        showNotification({
          message: response.message,
          type: 'toast',
          style: 'negative',
        });
      } else {
        const { status, data } = response as { status: string; data: Member };
        if (status === 'PRE_ENROLLED') {
          router.push(`/${slug}/pre-enrolled/${data.id}`);
        } else {
          router.push(
            `/${slug}/enrolled?id=${data.id}&memberCode=${data.code}`,
          );
        }
      }
    } catch (err) {
      showNotification({
        message: 'Error',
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
        <Field.PickerDate name="dob" id="pick-birthday" title="Birthday" />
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
          containerStyles={getButtonTextStyles(program?.brandColor)}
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
