import Image from 'next/image';
import styles from './enrol.module.css';
import { EnrolmentForm } from './EnrolmentForm';

export default function Home() {
  return (
    <main className={styles.screen}>
      <div className={styles.header}>
        <Image
          loading="eager"
          alt="Ritz Rewards"
          width={300}
          height={100}
          style={{ objectFit: 'contain' }}
          src="https://www.ritzcarltonhkshop.com/upload/img/202402/23/img_17086814044474.png"
        />
        <h1>Enrol to Ritz Rewards</h1>
      </div>
      <div className={styles.content}>
        <EnrolmentForm />
      </div>
    </main>
  );
}
