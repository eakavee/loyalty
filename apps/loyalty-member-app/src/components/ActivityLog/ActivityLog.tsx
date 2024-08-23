import styles from './ActivityLog.module.css';
import { ActivityRow } from './ActivityRow/ActivityRow';
import { Chip, Empty } from '@oolio-group/design-ui-react';

const DATA = [
  {
    title: 'Earning Points',
    subtitle: '+24 Points',
    balance: '6,393',
    date: '31 Dec 2024, 20:23',
  },
  {
    title: 'Redeemed Reward',
    subtitle: '10% Off Coffees',
    balance: '6,369',
    date: '31 Dec 2024, 20:23',
  },
];

interface Props {
  memberId: string;
}

export const ActivityLog: React.FC<Props> = ({ memberId }) => {
  // TODO: use member Id to make activity logs request

  return (
    <div className={styles.list}>
      <div className={styles.header}>
        <p className="tableHeaderText">Event</p>
        <p className="tableHeaderText">Balance</p>
      </div>
      <div>
        {DATA.length > 0 ? (
          DATA.map((log, i) => {
            return (
              <ActivityRow
                key={i}
                title={log.title}
                subtitle={log.subtitle}
                balance={log.balance}
                date={log.date}
              />
            );
          })
        ) : (
          <Empty label="No activity to show." />
        )}
      </div>
      <center>
        <Chip
          id="btn-loadmore"
          compact
          label="Load More"
          // TODO: make this work with RSC
          // onClick={() => 'Load more!'}
          containerStyles={styles.btnLoad}
        />
      </center>
    </div>
  );
};
