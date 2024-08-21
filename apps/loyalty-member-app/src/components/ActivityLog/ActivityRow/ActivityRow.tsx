import styles from './ActivityRow.module.css';

interface Props {
  title: string;
  subtitle: string;
  balance: string;
  date: string;
}

export const ActivityRow: React.FC<Props> = ({
  title,
  subtitle,
  balance,
  date,
}) => {
  return (
    <div className={styles.container}>
      <p>
        {title}
        <span>{subtitle}</span>
      </p>
      <p>
        {balance}
        <span>{date}</span>
      </p>
    </div>
  );
};
