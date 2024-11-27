import { Icon } from '@oolio-group/design-ui-react';
import styles from './RewardRow.module.css';

interface Props {
  title: string;
  subtitle?: string;
  onClick?: () => void;
  expiryDate?: number;
}

function formatEpochToDateString(epochMillis: number): string {
  const date = new Date(epochMillis); // Convert milliseconds to a Date object
  // Format the date to "Dec 31, 2024"
  return date.toLocaleDateString('en-US', {
    month: 'short',
    day: '2-digit',
    year: 'numeric',
  });
}

export const RewardRow: React.FC<Props> = ({
  title,
  subtitle,
  onClick,
  expiryDate,
}) => {
  return (
    <div role="button" onClick={onClick} className={styles.container}>
      <p>
        {title}
        {subtitle && <span>{subtitle}</span>}
        {expiryDate && (
          <span>Expires {formatEpochToDateString(expiryDate)}</span>
        )}
      </p>
      {/* <div className={styles.icon}>
        <Icon name="qrcode-scan" color="var(--text)" />
      </div> */}
    </div>
  );
};
