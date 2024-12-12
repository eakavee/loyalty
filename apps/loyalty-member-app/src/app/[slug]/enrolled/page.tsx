'use client';

import {
  useRouter,
  useSearchParams,
  redirect,
  RedirectType,
} from 'next/navigation';
import {
  ButtonIcon,
  ButtonText,
  IconStatus,
} from '@oolio-group/design-ui-react';
import styles from './enrolled.module.css';
import { useProgramContext } from '@/components/program';
import { getButtonTextStyles } from '../../../../utils/color';

export default function Enrolled() {
  const router = useRouter();
  const { program, slug } = useProgramContext();
  const searchParams = useSearchParams();
  const memberId = searchParams.get('id');
  const memberCode = searchParams.get('memberCode');

  if (!memberId || !memberCode) {
    // redirect to home page if member ID/Code is not provided
    return redirect(`/${slug}`, RedirectType.replace);
  }

  return (
    <main className={styles.screen}>
      <ButtonIcon
        id="btn-back"
        size={44}
        icon="times"
        buttonStyle="cancel"
        onClick={() => router.push(`/${slug}`)}
        containerStyles={styles.btnClose}
      />
      <div className={styles.content}>
        <div className={styles.header}>
          <IconStatus name="success" />
          <h2>You&apos;ve been enrolled!</h2>
        </div>
        <div className={styles.body}>
          <p>
            We are thrilled to have you on board. As a valued member, you will
            enjoy exclusive benefits, special discounts, and other offers.
          </p>
          <p>
            Your Member ID is <span>{memberCode}</span>
          </p>
          <p>
            Start earning points with every purchase from now on. Press the
            button below to view your points balance and available rewards.
          </p>
        </div>
        <div className={styles.action}>
          <ButtonText
            id="btn-viewPoints"
            height={50}
            label="View My Points"
            onClick={() => router.push(`/${slug}/member/${memberId}`)}
            containerStyles={`${styles.btnSend} ${getButtonTextStyles(
              program?.brandColor,
            )}`}
          />
        </div>
      </div>
    </main>
  );
}
