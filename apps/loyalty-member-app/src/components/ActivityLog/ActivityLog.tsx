'use client';

import { Chip, Empty, LoadingIndicator } from '@oolio-group/design-ui-react';
import { Activity, LoyaltyProgram, Pageable } from '@oolio-group/loyalty-sdk';

import { ActivityRow } from './ActivityRow/ActivityRow';
import styles from './ActivityLog.module.css';
import { useEffect, useState } from 'react';

interface Props {
  program: LoyaltyProgram;
  initialActivities: Pageable<Activity> | undefined;
  loading?: boolean;
  error?: boolean;
}

export const ActivityLog: React.FC<Props> = ({
  initialActivities,
  program,
  loading,
  error,
}) => {
  const [page, setPage] = useState(1);
  const [activities, setActivities] = useState<Activity[]>(
    initialActivities ? initialActivities?.items.slice(0, 5) : [],
  );

  useEffect(() => {
    if (initialActivities && initialActivities.items.length > 0) {
      setActivities(initialActivities?.items.slice(0, page * 5));
    }
  }, [page, initialActivities]);

  return (
    <div className={styles.list}>
      <div className={styles.header}>
        <p className="tableHeaderText">Event</p>
        <p className="tableHeaderText">Timestamp</p>
      </div>
      {activities && activities.length > 0
        ? activities.map((log, i) => {
            return <ActivityRow key={i} activity={log} program={program} />;
          })
        : !loading && (
            <Empty
              label={
                error
                  ? 'An error occurred while fetching your activities. Try again later."'
                  : 'No activities.'
              }
            />
          )}
      <center className={styles.loading}>
        <LoadingIndicator loading={loading} />
      </center>
      {!loading &&
        initialActivities &&
        initialActivities.items.length / 5 > page && (
          <center>
            <Chip
              id="btn-loadmore"
              compact
              label={'Load More'}
              onClick={() => setPage(page + 1)}
              containerStyles={styles.btnLoad}
            />
          </center>
        )}
    </div>
  );
};
