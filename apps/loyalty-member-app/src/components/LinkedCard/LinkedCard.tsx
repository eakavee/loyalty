import styles from './LinkedCard.module.css';

interface Props {
  type: string;
  digits: string;
}

export const LinkedCard: React.FC<Props> = ({ type, digits }) => {
  return (
    <div className={styles.container}>
      <p>
        {type}
        <span>{`•••• •••• •••• ${digits}`}</span>
      </p>
    </div>
  );
};
