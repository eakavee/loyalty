import { notFound } from 'next/navigation';
import { LoyaltyBalance } from '@oolio-group/design-ui-react';

import { CONFIG } from '@/config-global';
import { paths } from '@/routes/paths';
import { Card } from '@/components/Card/Card';
import { Instructions } from '@/components/Instructions/Instructions';
import { Footer } from '@/components/Footer/Footer';
import HomeLayout from '@/layouts/home/layout';
import { getLoyaltyProgram } from '@/actions/program';
import { getMember } from '@/actions/member';
import { MemberTabControl } from './MemberTabControl';
import ProfileIntro from './ProfileIntro';
import styles from './home.module.css';

// ----------------------------------------------------------------------

export const metadata = { title: `Member - ${CONFIG.site.name}` };

interface Params {
  slug: string;
  memberId: string;
}

export default async function Member({
  params: { slug, memberId },
}: {
  params: Params;
}) {
  const program = await getLoyaltyProgram(slug);
  if (!program) {
    return notFound();
  }
  const member = await getMember(program?.orgId!, memberId);
  if (!member) {
    return notFound();
  }

  return (
    <HomeLayout
      title={program.name}
      program={program}
      backAction={{
        id: 'btn-logout',
        icon: 'lock-alt',
        path: paths.home(program.pageSlug!),
      }}
      forwardAction={{
        id: 'btn-profile',
        icon: 'user-circle',
        path: paths.profile(program.pageSlug!, member.id),
      }}
    >
      <section>
        <ProfileIntro member={member} />
      </section>
      <section>
        <Card name={program.name!} barcode={member.code} logo={program.logo} />
        <LoyaltyBalance
          term={program.pluralTerm}
          balance={`${member.balance?.availableBalance || 0}`}
          containerStyles={styles.points}
        />

        {/* TODO: Wallets will be enabled in next release */}
        {/* <Wallets /> */}
      </section>
      <section>
        <MemberTabControl program={program} memberId={memberId} />
      </section>
      <Instructions orgId={program.orgId} />
      <Footer />
    </HomeLayout>
  );
}
