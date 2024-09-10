import { useNavigate } from '@remix-run/react';
import styles from './AdminLayout.module.css';
import { ScreenHeader } from '@oolio-group/design-ui-react';
import { ReactNode } from 'react';

export interface LayoutProps {
  children: React.ReactNode;
  title: string;
  footer?: ReactNode;
}

export default function Layout({ children, title, footer }: LayoutProps) {
  const navigate = useNavigate();

  return (
    <div className={styles.main}>
      <ScreenHeader onClickBack={() => navigate(-1)} title={title} />
      <div className={styles.content}>{children}</div>
      {footer}
    </div>
  );
}
