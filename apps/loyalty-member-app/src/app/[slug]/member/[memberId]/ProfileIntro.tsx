'use client';

import { Avatar, LoyaltyBanner } from '@oolio-group/design-ui-react';
import styles from './home.module.css';
import { Member } from '@oolio-group/loyalty-sdk';
import { paths } from '@/routes/paths';
import { useRouter } from 'next/navigation';
import { useProgramContext } from '@/components/program';
import { getBackgroundColorBrightness } from '../../../../../utils/color';

interface Props {
  member: Member;
}

export default function ProfileIntro({ member }: Props) {
  const router = useRouter();
  const { program, slug } = useProgramContext();
  const backgroundBrightness = getBackgroundColorBrightness(
    program?.brandColor,
  );
  return (
    <>
      <div className={styles.intro}>
        <Avatar
          name={member.firstName || member.lastName || ''}
          imageUrl=""
          color={backgroundBrightness > 120 ? 'black' : 'white'}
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
          message="Add details to complete your profile!"
          onClick={() => router.push(paths.profile(slug, member.id!))}
          containerStyles={styles.banner}
        />
      )}
    </>
  );
}
