'use client';

import { Chip, LoadingIndicator } from '@oolio-group/design-ui-react';
import styles from '../ActivityLog.module.css';
import { useState } from 'react';
import { Activity, LoyaltyProgram } from '@oolio-group/loyalty-sdk';
import { getMemberActivity } from '@/actions/activity';
import { ActivityRow } from '../ActivityRow/ActivityRow';

interface Props {
  program: LoyaltyProgram;
  memberId: string;
  cursor: string;
}

export const ClientList = ({ program, memberId, cursor }: Props) => {
  const [records, setRecords] = useState<Array<Activity>>([]);
  const [nextCursor, setNextCursor] = useState(cursor);
  const [loading, setLoading] = useState(false);

  const onLoadMore = async () => {
    setLoading(true);
    try {
      const moreItems = await getMemberActivity(
        program.orgId,
        memberId,
        5,
        nextCursor,
      );
      setRecords(prev => prev?.concat(moreItems.items));
      setNextCursor(moreItems.nextCursor);
    } catch (error) {
      console.error(error);
      // TODO: handle error
    } finally {
      setLoading(false);
    }
  };

  return (
    <div>
      {records.map((log, i) => (
        <ActivityRow key={`client-${i}`} program={program} activity={log} />
      ))}
      {nextCursor && (
        <center>
          {loading ? (
            <div className={styles.loading}>
              <LoadingIndicator loading={loading} />
            </div>
          ) : (
            <Chip
              id="btn-loadmore"
              compact
              label="Load More"
              onClick={onLoadMore}
              containerStyles={styles.btnLoad}
            />
          )}
        </center>
      )}
    </div>
  );
};
