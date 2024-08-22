'use client';

import { useState } from 'react';
import { useRouter } from 'next/navigation';

import { HomeContent } from '@/lib/enums';
import {
  Avatar,
  LoyaltyBalance,
  LoyaltyBanner,
  NavigationBar,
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

export default function Home() {
  const router = useRouter();
  const { program, slug } = useProgramContext();
  const { member } = useMemberContext();

  const [activeTab, setActiveTab] = useState(HomeContent.Rewards);

  return (
    <main className={styles.screen}>
      <div className={styles.navigation}>
        <NavigationBar
          title={program?.name || ''}
          bgColor="#673AB6"
          actionLeft={{
            id: 'btn-logout',
            icon: 'lock-alt',
            action: () => router.push(paths.home(slug)),
          }}
          actionRight={{
            id: 'btn-profile',
            icon: 'user-circle',
            action: () => router.push(paths.profile(slug, member?.id!)),
          }}
        />
      </div>
      <div className={styles.content}>
        <section>
          <div className={styles.intro}>
            <Avatar name={member?.firstName || member?.lastName || ''} />
            <h1>Hello {member?.firstName || member?.lastName}! 👋</h1>
          </div>
          {/* TODO: Hide if all details are inputted. */}
          <LoyaltyBanner
            icon="arrow-right"
            message="Add details to complete your profile!"
            onClick={() => router.push(paths.profile(slug, member?.id!))}
            containerStyles={styles.banner}
          />
        </section>
        <section>
          <Card name={program?.name!} barcode={member?.code} />
          <LoyaltyBalance
            term={program?.pluralTerm}
            balance={`${member?.balance?.availableBalance || 0}`}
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
          {activeTab === HomeContent.Rewards ? (
            <RewardsList />
          ) : (
            <ActivityLog />
          )}
        </section>
        <Instructions />
      </div>
    </main>
  );
}
