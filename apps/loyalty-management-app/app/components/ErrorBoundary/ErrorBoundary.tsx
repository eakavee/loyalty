import { Icon } from '@oolio-group/design-ui-react';
import { useRouteError } from '@remix-run/react';
import styles from './ErrorBoundary.module.css';

const FETCH_FAILURE_MSG = 'failed to fetch';

export function ErrorBoundary() {
  const error = useRouteError();
  // log out to console for debugging purposes
  console.error(error);

  if (
    error instanceof Error &&
    error.message.toLowerCase().match(FETCH_FAILURE_MSG)
  ) {
    // reload when session expires (failed to fetch - due to CORS)
    return location.reload();
  }

  return (
    <div className={styles.errorContainer}>
      <Icon name="image-broken" color="var(--negative)" />
      <h1 className={styles.errorTitle}>Something went wrong!</h1>
    </div>
  );
}
