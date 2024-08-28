'use client';

import { useEffect, useState } from 'react';
import { SegmentControl, SegmentTab } from '@oolio-group/design-ui-react';
import {
  Activity,
  AvailableRewards,
  LoyaltyProgram,
  Pageable,
} from '@oolio-group/loyalty-sdk';

import styles from './home.module.css';
import { Tab } from '@/components/TabControl/TabControl';
import { RewardsList } from '@/components/RewardsList/RewardsList';
import { ActivityLog } from '@/components/ActivityLog/ActivityLog';
import { HomeContent } from '@/lib/enums';
import { getMemberRewards } from '@/actions/reward';
import { getMemberActivity } from '@/actions/activity';

interface Props {
  program: LoyaltyProgram;
  memberId: string;
}

export const MemberTabControl = ({ program, memberId }: Props) => {
  // active first tab
  const [activeTab, setActiveTab] = useState('Rewards');
  const [rewards, setRewards] = useState<AvailableRewards>();
  const [activities, setActivities] = useState<Pageable<Activity>>();
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(false);

  const controlTabs: Array<SegmentTab> = [
    {
      value: HomeContent.Rewards,
      label: 'Rewards',
    },
    {
      value: HomeContent.Activity,
      label: 'Activity',
    },
  ];

  useEffect(() => {
    if (activeTab === HomeContent.Rewards && !rewards) {
      fetchRewards();
    }
    if (activeTab === HomeContent.Activity && !activities) {
      fetchActivities();
    }
  }, [activeTab]);

  const fetchRewards = async () => {
    setLoading(true);
    try {
      const newRewards = await getMemberRewards(program.orgId, memberId);
      setRewards(newRewards);
    } catch (error) {
      setError(true);
    } finally {
      setLoading(false);
    }
  };

  const fetchActivities = async () => {
    setLoading(true);
    try {
      const activities = await getMemberActivity(program.orgId, memberId);
      setActivities(activities);
    } catch (error) {
      setError(true);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div>
      <SegmentControl
        id="segments-activty"
        tabs={controlTabs}
        selectedTab={activeTab}
        onClick={v => setActiveTab(v)}
        containerStyles={styles.segments}
      />
      {activeTab === HomeContent.Rewards && (
        <Tab id={HomeContent.Rewards} label="Rewards">
          <RewardsList
            rewards={rewards}
            program={program}
            loading={loading}
            error={error}
          />
        </Tab>
      )}
      {activeTab === HomeContent.Activity && (
        <Tab id={HomeContent.Activity} label="Activity">
          <ActivityLog
            program={program}
            initialActivities={activities}
            loading={loading}
            error={error}
          />
        </Tab>
      )}
    </div>
  );
};
