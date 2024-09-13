import { ButtonIcon } from '@oolio-group/design-ui-react';
import styles from './style.module.css';
import { useProgramContext } from '../program';
import { useRouter } from 'next/navigation';

export default function ButtonHome() {
  const router = useRouter();
  const { slug } = useProgramContext();

  const baseUrl =
    typeof window !== 'undefined' && window.location.origin
      ? window.location.origin
      : '';

  return (
    <ButtonIcon
      containerStyles={styles.btnHome}
      icon="times"
      buttonStyle="interface"
      onClick={() => router.push(`${baseUrl}/${slug}`)}
    />
  );
}
