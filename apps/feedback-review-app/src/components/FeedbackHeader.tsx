import Image from 'next/image';
import { ProgressBar } from '@oolio-group/design-ui-react';
import { FeedbackStep } from '@/types';
import styles from './styles.module.css';
import { stepNavigator } from '@/helper/stepNavigation';

interface FeedbackHeaderProps {
  step: FeedbackStep;
  logoUrl?: string | null;
  storeName: string;
  showProgressBar: boolean;
  themeColor?: string;
}

export function FeedbackHeader({
  step,
  logoUrl,
  storeName,
  showProgressBar,
  themeColor,
}: FeedbackHeaderProps) {
  return (
    <div className={styles.header}>
      {logoUrl ? (
        <Image
          priority
          loading="eager"
          width={300}
          height={70}
          alt={storeName}
          src={logoUrl}
          style={{ objectFit: 'contain' }}
        />
      ) : null}
      <h1>
        {storeName}
        <br />
        <span>Help us improve your experience</span>
      </h1>
      {showProgressBar && (
        <ProgressBar
          value={stepNavigator.getProgressValue(step)}
          containerStyles={styles.progress}
          color={themeColor}
        />
      )}
    </div>
  );
}
