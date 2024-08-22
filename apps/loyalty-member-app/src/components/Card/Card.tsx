import Image from 'next/image';
import { Barcode, Renderer } from '../Barcode';

import styles from './Card.module.css';

interface Props {
  name: string;
  logo?: string;
  barcode?: string;
}

export const Card: React.FC<Props> = ({ name, logo, barcode }) => {
  return (
    <div className={styles.container}>
      <div className={styles.block}>
        {logo && (
          <Image
            loading="eager"
            alt={name}
            width={200}
            height={60}
            style={{ objectFit: 'contain' }}
            priority={true}
            src={logo}
          />
        )}
        <h2>{name}</h2>
      </div>
      {barcode && (
        <div className={styles.block}>
          <Barcode
            value={barcode}
            renderer={Renderer.CANVAS}
            className={styles.barcode}
            options={{ displayValue: false }}
          />
          <p>{barcode}</p>
        </div>
      )}
    </div>
  );
};
