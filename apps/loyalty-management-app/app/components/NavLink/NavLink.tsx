import { Link, LinkProps, useSearchParams } from '@remix-run/react';
import { ReactNode } from 'react';

type Props = LinkProps & { children: ReactNode };

export const NavLink = ({ children, ...props }: Props) => {
  const [params] = useSearchParams();
  const orgId = params.get('orgId');
  const dest =
    typeof props.to === 'string' ? props.to : (props.to.pathname as string);

  if (dest.match(/^https?:\/\//)) {
    // use 'a' tag to navigate outside the app
    return (
      <a {...props} href={dest}>
        {children}
      </a>
    );
  }
  // else, use Remix link to navigate within the app
  const to: LinkProps['to'] =
    typeof props.to === 'string'
      ? { pathname: props.to, search: orgId ? `?orgId=${orgId}` : undefined }
      : {
          ...props.to,
          search: orgId
            ? props.to?.search
              ? `${props.to?.search}&orgId=${orgId}`
              : `?orgId=${orgId}`
            : props.to?.search,
        };

  return (
    <Link {...props} to={to}>
      {children}
    </Link>
  );
};
