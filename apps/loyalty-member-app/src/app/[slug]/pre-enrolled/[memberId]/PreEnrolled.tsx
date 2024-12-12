'use client';

import { useCallback, useState } from 'react';
import {
  ButtonText,
  IconStatus,
  showNotification,
} from '@oolio-group/design-ui-react';

import { sendRewardSummary } from '@/actions/reward';
import styles from './pre-enrolled.module.css';
import ButtonHome from '@/components/Button/ButtonHome';
import { getButtonTextStyles } from '../../../../../utils/color';
import { useProgramContext } from '@/components/program';

// ----------------------------------------------------------------------

interface Props {
  orgId: string;
  memberEmail: string;
}

export default function PreEnrolled({ orgId, memberEmail }: Props) {
  const [sending, setSending] = useState(false);
  const { program } = useProgramContext();

  const sendSummary = useCallback(async () => {
    setSending(true);
    try {
      // Send summary email
      const res = await sendRewardSummary(orgId, memberEmail);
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
          message:
            'Your rewards summary has been sent and will be delivered shortly!',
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
      setSending(false);
    }
  }, [memberEmail, orgId]);

  return (
    <main className={styles.screen}>
      <ButtonHome />
      <div className={styles.content}>
        <div className={styles.header}>
          <IconStatus name="success" />
          <h2>You&apos;re already a member!</h2>
        </div>
        <div className={styles.body}>
          <p>
            You have already started to earn points! Press the button below to
            receive a summary of your points balance, available rewards and get
            access to the member app.
          </p>
        </div>
        <div className={styles.action}>
          <ButtonText
            id="btn-viewPoints"
            height={50}
            label="Send Summary"
            loading={sending}
            onClick={sendSummary}
            containerStyles={`${styles.btnSend} ${getButtonTextStyles(
              program?.brandColor,
            )}`}
          />
        </div>
      </div>
    </main>
  );
}
