import { Activity, LoyaltyProgram } from '@oolio-group/loyalty-sdk';
import styles from './ActivityLog.module.css';
import { ActivityRow } from './ActivityRow/ActivityRow';
import { Empty } from '@oolio-group/design-ui-react';
import { getMemberActivity } from '@/actions/activity';
import { ClientList } from './ClientList/ClientList';

interface Props {
  program: LoyaltyProgram;
  memberId: string;
}

export const ActivityLog: React.FC<Props> = async ({ memberId, program }) => {
  const response = await getMemberActivity(program.orgId, memberId, 5);
  const activities: Array<Activity> = response.items;

  return (
    <div className={styles.list}>
      <div className={styles.header}>
        <p className="tableHeaderText">Event</p>
        <p className="tableHeaderText">Timestamp</p>
      </div>
      <div>
        {activities.length > 0 ? (
          activities.map((log, i) => {
            return <ActivityRow key={i} activity={log} program={program} />;
          })
        ) : (
          <Empty label="No activity to show." />
        )}
      </div>
      <ClientList
        program={program}
        memberId={memberId}
        cursor={response.nextCursor}
      />
    </div>
  );
};
