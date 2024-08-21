import styles from './not-found.module.css';
import { IconStatus } from '@oolio-group/design-ui-react';

export default function NotFound() {
  return (
    <main className={styles.screen}>
      <div className={styles.content}>
        <IconStatus name="warning" />
        <div className={styles.text}>
          <h2>Page Not Found</h2>
          <p>
            Sorry, we could not find what you were looking for.
            <br />
            Please check your URL and try again!
          </p>
        </div>
      </div>
    </main>
  );
}
