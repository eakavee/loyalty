import { Icon } from '@oolio-group/design-ui-react';
import styles from './RewardRow.module.css';

interface Props {
  title: string;
  subtitle?: string;
  onClick?: () => void;
}

export const RewardRow: React.FC<Props> = ({ title, subtitle, onClick }) => {
  return (
    <div role="button" onClick={onClick} className={styles.container}>
      <p>
        {title}
        {subtitle && <span>{subtitle}</span>}
      </p>
      {/* <div className={styles.icon}>
        <Icon name="qrcode-scan" color="var(--text)" />
      </div> */}
    </div>
  );
};
