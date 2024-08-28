import { notFound } from 'next/navigation';
import { LoyaltyBalance } from '@oolio-group/design-ui-react';

import { CONFIG } from '@/config-global';
import { paths } from '@/routes/paths';
import { Card } from '@/components/Card/Card';
import { Wallets } from '@/components/Wallets/Wallets';
import { RewardsList } from '@/components/RewardsList/RewardsList';
import { ActivityLog } from '@/components/ActivityLog/ActivityLog';
import { Instructions } from '@/components/Instructions/Instructions';
import { Tab, TabControl } from '@/components/TabControl/TabControl';
import { HomeContent } from '@/lib/enums';
import HomeLayout from '@/layouts/home/layout';
import { getLoyaltyProgram } from '@/actions/program';
import { getMember } from '@/actions/member';
import ProfileIntro from './ProfileIntro';
import styles from './home.module.css';

// ----------------------------------------------------------------------

export const metadata = { title: `Member - ${CONFIG.site.name}` };

interface Params {
  slug: string;
  memberId: string;
}

export default async function Member({
  params: { slug, memberId },
}: {
  params: Params;
}) {
  const program = await getLoyaltyProgram(slug);
  if (!program) {
    return notFound();
  }
  const member = await getMember(program?.orgId!, memberId);
  if (!member) {
    return notFound();
  }

  return (
    <HomeLayout
      title={program.name}
      program={program}
      backAction={{
        id: 'btn-logout',
        icon: 'lock-alt',
        path: paths.home(program.pageSlug!),
      }}
      forwardAction={{
        id: 'btn-profile',
        icon: 'user-circle',
        path: paths.profile(program.pageSlug!, member.id),
      }}
    >
      <section>
        <ProfileIntro member={member} />
      </section>
      <section>
        <Card name={program.name!} barcode={member.code} logo={program.logo} />
        <LoyaltyBalance
          term={program.pluralTerm}
          balance={`${member.balance?.availableBalance || 0}`}
          containerStyles={styles.points}
        />
        <Wallets />
      </section>
      <section>
        <TabControl>
          <Tab id={HomeContent.Rewards} label="Rewards">
            <RewardsList program={program} memberId={member.id} />
          </Tab>
          <Tab id={HomeContent.Activity} label="Activity">
            <ActivityLog memberId={member.id} />
          </Tab>
        </TabControl>
      </section>
      <Instructions orgId={program.orgId} />
    </HomeLayout>
  );
}
