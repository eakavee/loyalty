import styles from '@/styles/home.module.css';

interface FeedbackInfoProps {
  message: string | React.ReactNode;
}

export function FeedbackInfo({ message }: FeedbackInfoProps) {
  return (
    <div className={styles.group}>
      <h1>{message}</h1>
    </div>
  );
} 