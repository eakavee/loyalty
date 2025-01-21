import { notFound } from 'next/navigation';

import { CONFIG } from '@/config-global';
import { paths } from '@/routes/paths';
import { getMember } from '@/actions/member';
import { getLoyaltyProgram } from '@/actions/program';
import styles from './profile.module.css';
import { Footer } from '@/components/Footer/Footer';
import ProfileForm from './ProfileForm';
import HomeLayout from '@/layouts/home/layout';
import { getBirthdayRewardEnablement } from '@/actions/reward';
// ----------------------------------------------------------------------

export const metadata = { title: `Profile - ${CONFIG.site.name}` };

interface Props {
  params: { slug: string; memberId: string };
}

export default async function Profile({ params }: Props) {
  const { slug, memberId } = params;

  const program = await getLoyaltyProgram(slug);
  if (!program) {
    return notFound();
  }
  const member = await getMember(program.orgId, memberId);
  if (!member || !member.enrolled) {
    return notFound();
  }

  const birthdayRewardRuleEnabled = await getBirthdayRewardEnablement(
    program.orgId,
  );

  return (
    <main className={styles.screen}>
      <HomeLayout
        title={program.name}
        program={program}
        backAction={{
          id: 'btn-home',
          icon: 'arrow-left',
          path: paths.member(slug, memberId),
        }}
      >
        <ProfileForm
          member={member}
          birthdayRewardRuleEnabled={birthdayRewardRuleEnabled}
        />
      </HomeLayout>
      <Footer />
    </main>
  );
}
