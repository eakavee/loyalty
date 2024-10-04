'use client';

import { Field } from '@/components/hook-form/Fields';
import styles from './page.module.css';
import {
  ViewSummarySchema,
  ViewSummarySchemaType,
} from '@/components/hook-form/schemas/summary.schema';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Form } from '@/components/hook-form';
import { ButtonText, showNotification } from '@oolio-group/design-ui-react';
import { useState } from 'react';
import { sendRewardSummary } from '@/actions/reward';
import { useProgramContext } from '@/components/program';
import { getButtonTextStyles } from '../../../../utils/color';

export const ViewSummary = () => {
  const { program } = useProgramContext();
  const [loading, setLoading] = useState(false);

  const defaultValues = {
    email: '',
  };

  const methods = useForm<ViewSummarySchemaType>({
    resolver: zodResolver(ViewSummarySchema),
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
      const res = await sendRewardSummary(program.orgId, data.email);
      if (
        res &&
        typeof res === 'object' &&
        'message' in res &&
        'error' in res
      ) {
        showNotification({
          message: res.message as string,
          type: 'toast',
          style: 'negative',
        });
      } else {
        showNotification({
          message: 'Your rewards summary has been sent your email address!',
          type: 'toast',
          style: 'positive',
        });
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
    <div className={styles.desc}>
      <h2>View Rewards Summary</h2>
      <p>
        Enter your email to receive a summary of your membership details such as
        your points balance and redeemable rewards
      </p>
      <Form methods={methods} onSubmit={onSubmit} className={styles.form}>
        <Field.Email
          name="email"
          id="input-email"
          title="Email Address"
          containerStyles={styles.formField}
        />
        <ButtonText
          type="submit"
          id="btn-sendSummary"
          height={50}
          label="Send Summary"
          buttonStyle="primary"
          loading={loading}
          containerStyles={getButtonTextStyles(program?.brandColor)}
        />
      </Form>
    </div>
  );
};
