'use client';

import { useState } from 'react';
import { useRouter } from 'next/navigation';
import { HomeContent } from '@/lib/enums';

import styles from './home.module.css';
import {
  Avatar,
  LoyaltyBalance,
  LoyaltyBanner,
  NavigationBar,
  SegmentControl,
  SegmentTab,
} from '@oolio-group/design-ui-react';
import { Card } from '@/components/Card/Card';
import { Footer } from '@/components/Footer/Footer';
import { Wallets } from '@/components/Wallets/Wallets';
import { RewardsList } from '@/components/RewardsList/RewardsList';
import { ActivityLog } from '@/components/ActivityLog/ActivityLog';
import { Instructions } from '@/components/Instructions/Instructions';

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

  const [activeTab, setActiveTab] = useState(HomeContent.Rewards);

  return (
    <main className={styles.screen}>
      <div className={styles.navigation}>
        <NavigationBar
          title="Program Name"
          bgColor="#673AB6"
          actionLeft={{
            id: 'btn-logout',
            icon: 'lock-alt',
            action: () => router.push('/'),
          }}
          actionRight={{
            id: 'btn-profile',
            icon: 'user-circle',
            action: () => router.push('/profile'),
          }}
        />
      </div>
      <div className={styles.content}>
        <section>
          <div className={styles.intro}>
            <Avatar name="H" />
            <h1>Hello Helena! 👋</h1>
          </div>
          {/* TODO: Hide if all details are inputted. */}
          <LoyaltyBanner
            icon="arrow-right"
            message="Add details to complete your profile!"
            onClick={() => router.push('/profile')}
            containerStyles={styles.banner}
          />
        </section>
        <section>
          <Card />
          <LoyaltyBalance
            term="Points"
            balance="2,268"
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
      <Footer />
    </main>
  );
}
