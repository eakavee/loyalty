import { useNavigate } from '@remix-run/react';
import styles from './AdminLayout.module.css';
import { ScreenHeader } from '@oolio-group/design-ui-react';

export interface LayoutProps {
  children: React.ReactNode;
  title: string;
}

export default function Layout({ children, title }: LayoutProps) {
  const navigate = useNavigate();

  return (
    <div className={styles.main}>
      <ScreenHeader onClickBack={() => navigate(-1)} title={title} />
      <div className={styles.content}>{children}</div>
    </div>
  );
}
