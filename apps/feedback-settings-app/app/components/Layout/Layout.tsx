import { PropsWithChildren, useCallback, useState } from 'react';
import { useNavigate, useLocation } from '@remix-run/react';
import {
  ButtonText,
  FixedLink,
  MenuBar,
  MenuTab,
  Navigation,
  ScreenFooter,
  ScreenHeader,
} from '@oolio-group/design-ui-react';
import styles from './Layout.module.css';
import { OolioProfile, Organization } from '@oolio-group/sso-sdk';

interface Props extends PropsWithChildren {
  title: string;
  tabs?: MenuTab[];
  btnSave?: {
    label?: string;
    loading?: boolean;
    disabled?: boolean;
    action: () => void;
  };
  org?: Organization;
  user?: OolioProfile;
  logoutUrl?: string;
}

export default function Layout({
  title,
  tabs,
  btnSave,
  children,
  org,
  user,
  logoutUrl,
}: Props) {
  const navigate = useNavigate();
  const location = useLocation();
  const [currentOrg, setCurrentOrg] = useState<Organization>(
    org || user?.organizations?.[0] || ({} as Organization),
  );
  const currentPath = location.pathname;
  const orgId = org?.id;

  const FIXED_LINKS: FixedLink[] = [
    {
      id: 'home',
      icon: 'apps',
      title: 'Home',
      route: `/admin/${orgId}/home`,
    },
    {
      id: 'responses',
      icon: 'comment-alt-lines',
      title: 'Responses',
      route: `/admin/${orgId}/responses`,
    },
    {
      id: 'settings',
      icon: 'setting',
      title: 'Settings',
      route: `/admin/${orgId}/settings`,
    },
  ];

  const onClickLogout = useCallback(() => {
    if (logoutUrl) {
      window.location.href = logoutUrl;
    }
  }, [logoutUrl]);

  const onPressSupport = useCallback(() => {
    console.log('Support!');
  }, []);

  const onOrgSwitch = useCallback(
    (orgId: string | number) => {
      const org = user?.organizations?.find(x => x.id == String(orgId));
      if (org?.id) {
        setCurrentOrg(org);
        navigate(`/${org.id}/home`);
      }
    },
    [navigate, user],
  );

  return (
    <main className={styles.main}>
      <Navigation
        user={{ org: currentOrg?.name || '', email: user?.email || '' }}
        switcher={{
          options: (user?.organizations || []).map(org => ({
            label: org.name,
            value: org.id,
          })),
          selectedOption: currentOrg.id as string,
          onSelectOption: onOrgSwitch,
        }}
        currentPath={currentPath}
        fixedLinks={FIXED_LINKS}
        links={[]}
        onPressLogout={onClickLogout}
        onPressSupport={onPressSupport}
      />
      <div className={styles.content}>
        <ScreenHeader title={title} onClickBack={() => navigate(-1)} />
        {tabs && <MenuBar id="menu-bar" tabs={tabs} />}
        <div className={styles.body}>{children}</div>
        {btnSave && (
          <ScreenFooter
            rhs={
              <ButtonText
                id="btn-save"
                height={44}
                buttonStyle="positive"
                loading={btnSave.loading}
                disabled={btnSave.disabled}
                label={btnSave.label ?? 'Save'}
                onClick={btnSave.action}
              />
            }
          />
        )}
      </div>
    </main>
  );
}
