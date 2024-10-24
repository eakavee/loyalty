import { Icon } from '@oolio-group/design-ui-react';
import styles from './EngagementRewardRow.module.css';

type Props = {
  title: string;
  description?: string;
  onAction: () => void;
};

const EngagementRewardRow = ({ description, title, onAction }: Props) => (
  <button
    id={`btn-${title}`}
    type="button"
    onClick={onAction}
    className={styles.container}
  >
    <div className={styles.text}>
      <h1>{title}</h1>
      <p>{description}</p>
    </div>
    <div className={styles.icon}>
      <Icon name="setting" color="var(--neutral)" />
    </div>
  </button>
);

export default EngagementRewardRow;
