import Image from 'next/image';
import styles from './page.module.css';
import { Icon } from '@oolio-group/design-ui-react';
import { ClientActions } from './ClientActions';

export default function Home() {
  // TODO: data fetching logic leveraging RSC
  // const program = await getLoyaltyProgram(slug);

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
        <h1>Ritz Rewards</h1>
      </div>
      <div className={styles.content}>
        <div className={styles.group}>
          <div className={styles.icon}>
            <Icon name="check-circle" size={24} color="var(--text)" />
          </div>
          <h2>
            Earn points on purchases and unlock exclusive benefits and special
            discounts while you order with us.
          </h2>
        </div>
        <div className={styles.group}>
          <div className={styles.icon}>
            <Icon name="star" size={24} color="var(--text)" />
          </div>
          <h2>
            Redeem your points for exciting rewards and exclusive perks designed
            to make you feel valued.
          </h2>
        </div>
      </div>
      <ClientActions />
    </main>
  );
}
