import Image from 'next/image';
import styles from './Card.module.css';

export const Card: React.FC = () => {
  return (
    <div className={styles.container}>
      <div className={styles.block}>
        <Image
          loading="eager"
          alt="Program Name"
          width={200}
          height={60}
          style={{ objectFit: 'contain' }}
          priority={true}
          src="https://www.starbucks.com.au/assets/uploads/2023/06/logo-starbucks-wordmark.svg"
        />
        <h2>Helena Brauer</h2>
      </div>
      <div className={styles.block}>
        <div className={styles.barcode} />
        <p>0000 0000 00000</p>
      </div>
    </div>
  );
};
