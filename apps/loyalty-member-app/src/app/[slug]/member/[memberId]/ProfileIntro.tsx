'use client';

import { Avatar, LoyaltyBanner } from '@oolio-group/design-ui-react';
import styles from './home.module.css';
import { Member } from '@oolio-group/loyalty-sdk';
import { paths } from '@/routes/paths';
import { useRouter } from 'next/navigation';
import { useProgramContext } from '@/components/program';
import { getButtonTextStyles } from '../../../../../utils/color';
import { MSG_SHARE_BIRTHDAY } from '@/lib/content';

interface Props {
  member: Member;
  birthdayRewardRuleEnabled: boolean;
}

export default function ProfileIntro({
  member,
  birthdayRewardRuleEnabled,
}: Props) {
  const router = useRouter();
  const { program, slug } = useProgramContext();
  const textStyles = getButtonTextStyles(program?.brandColor);

  return (
    <>
      <div className={styles.intro}>
        <Avatar
          name={member.firstName || member.lastName || ''}
          imageUrl=""
          containerStyles={textStyles}
        />
        <h1>Hello {member.firstName || member.lastName}! 👋</h1>
      </div>
      {(!member.firstName ||
        !member.lastName ||
        !member.email ||
        !member.phone ||
        !member.dob ||
        !member.preferredAddress?.postalCode) && (
        <LoyaltyBanner
          icon="arrow-right"
          message={
            birthdayRewardRuleEnabled && !member.dob
              ? MSG_SHARE_BIRTHDAY
              : 'Add details to complete your profile!'
          }
          onClick={() => router.push(paths.profile(slug, member.id!))}
          containerStyles={styles.banner}
        />
      )}
    </>
  );
}
