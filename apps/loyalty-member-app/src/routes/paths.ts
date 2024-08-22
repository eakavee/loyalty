export const paths = {
  root: '/',
  home: (slug: string) => `/${slug}`,
  member: (slug: string, memberId: string) => `/${slug}/member/${memberId}`,
  profile: (slug: string, memberId: string) =>
    `/${slug}/member/${memberId}/profile`,
};
