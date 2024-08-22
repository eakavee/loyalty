'use client';

import { useState } from 'react';
import { useRouter } from 'next/navigation';

import { HomeContent } from '@/lib/enums';
import {
  Avatar,
  LoyaltyBalance,
  LoyaltyBanner,
  SegmentControl,
  SegmentTab,
} from '@oolio-group/design-ui-react';

import { paths } from '@/routes/paths';
import { Card } from '@/components/Card/Card';
import { Wallets } from '@/components/Wallets/Wallets';
import { RewardsList } from '@/components/RewardsList/RewardsList';
import { ActivityLog } from '@/components/ActivityLog/ActivityLog';
import { Instructions } from '@/components/Instructions/Instructions';
import { useProgramContext } from '@/components/program';
import { useMemberContext } from '@/components/member';

import styles from './home.module.css';
import HomeLayout from '@/layouts/home/layout';

const HOME_TABS: SegmentTab[] = [
  {
    label: 'Rewards',
    value: HomeContent.Rewards,
  },
  {
    label: 'Activity',
    value: HomeContent.Activity,
  },
];

// TODO: make this component a RSC for integration
export default function Home() {
  const router = useRouter();
  const { program, slug } = useProgramContext();
  const { member } = useMemberContext();

  const [activeTab, setActiveTab] = useState(HomeContent.Rewards);

  return (
    <HomeLayout title={program.name} program={program} member={member}>
      <section>
        <div className={styles.intro}>
          <Avatar name={member.firstName || member.lastName || ''} />
          <h1>Hello {member.firstName || member.lastName}! 👋</h1>
        </div>
        {/* TODO: Hide if all details are inputted. */}
        <LoyaltyBanner
          icon="arrow-right"
          message="Add details to complete your profile!"
          onClick={() => router.push(paths.profile(slug, member.id!))}
          containerStyles={styles.banner}
        />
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
        <SegmentControl
          id="segments-activty"
          tabs={HOME_TABS}
          selectedTab={activeTab}
          onClick={v => setActiveTab(v as HomeContent)}
          containerStyles={styles.segments}
        />
        {activeTab === HomeContent.Rewards ? <RewardsList /> : <ActivityLog />}
      </section>
      <Instructions />
    </HomeLayout>
  );
}
