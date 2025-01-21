import { Suspense } from 'react';
import { notFound } from 'next/navigation';
import { LoadingIndicator, LoyaltyBalance } from '@oolio-group/design-ui-react';

import { CONFIG } from '@/config-global';
import { paths } from '@/routes/paths';
import { Card } from '@/components/Card/Card';
import { Instructions } from '@/components/Instructions/Instructions';
import { Footer } from '@/components/Footer/Footer';
import HomeLayout from '@/layouts/home/layout';
import { getLoyaltyProgram } from '@/actions/program';
import { getMember } from '@/actions/member';
import ProfileIntro from './ProfileIntro';
import styles from './home.module.css';
import { Tab, TabControl } from '@/components/TabControl/TabControl';
import { HomeContent } from '@/lib/enums';
import { RewardsList } from '@/components/RewardsList/RewardsList';
import { ActivityLog } from '@/components/ActivityLog/ActivityLog';
import { Wallets } from '@/components/Wallets/Wallets';
import { getBirthdayRewardEnablement } from '@/actions/reward';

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

  const member = await getMember(program.orgId, memberId);

  if (!member || !member.enrolled) {
    return notFound();
  }

  const birthdayRewardRuleEnabled = await getBirthdayRewardEnablement(
    program.orgId,
  );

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
        <ProfileIntro
          member={member}
          birthdayRewardRuleEnabled={birthdayRewardRuleEnabled}
        />
      </section>
      <section>
        <Card name={program.name!} barcode={member.code} logo={program.logo} />
        <LoyaltyBalance
          term={program.pluralTerm}
          balance={`${member.balance?.availableBalance || 0}`}
          containerStyles={styles.points}
        />

        <Wallets orgId={program.orgId} memberId={member.id} />
      </section>
      <section>
        <TabControl id="segments-activty">
          <Tab id={HomeContent.Rewards} label="Rewards">
            <Suspense
              fallback={
                <center>
                  <LoadingIndicator loading={true} />
                </center>
              }
            >
              <RewardsList program={program} memberId={member.id} />
            </Suspense>
          </Tab>
          <Tab id={HomeContent.Activity} label="Activity">
            <Suspense
              fallback={
                <center>
                  <LoadingIndicator loading={true} />
                </center>
              }
            >
              <ActivityLog memberId={member.id} program={program} />
            </Suspense>
          </Tab>
        </TabControl>
      </section>
      <Instructions
        orgId={program.orgId}
        birthdayRewardRuleEnabled={birthdayRewardRuleEnabled}
      />
      <Footer />
    </HomeLayout>
  );
}
