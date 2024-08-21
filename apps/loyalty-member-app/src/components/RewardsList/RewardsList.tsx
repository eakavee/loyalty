'use client';

import { useCallback } from 'react';
import styles from './RewardsList.module.css';
import { Empty } from '@oolio-group/design-ui-react';
import { RewardRow } from './RewardRow/RewardRow';

const DATA = [
  {
    id: 'R1',
    title: '$10.00 Off Entire Sale',
    subtitle: '200 Points',
  },
  {
    id: 'R2',
    title: 'Free Coffee',
    subtitle: '5/10 Completed',
  },
];

export const RewardsList: React.FC = () => {
  const handlePress = useCallback((id: string) => {
    console.log(`${id} pressed!`);
  }, []);

  return (
    <div className={styles.container}>
      {DATA.length > 0 ? (
        DATA.map((reward, i) => {
          return (
            <RewardRow
              key={i}
              title={reward.title}
              subtitle={reward.subtitle}
              onClick={() => handlePress(reward.id)}
            />
          );
        })
      ) : (
        <Empty label="No rewards to show." />
      )}
    </div>
  );
};
