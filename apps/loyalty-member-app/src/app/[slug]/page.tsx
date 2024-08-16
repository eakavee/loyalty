import { CONFIG } from '@/config-global';
import MainLayout from '@/layouts/main/layout';
import { ClientActions } from './ClientActions';
import { ProgramDescription } from './ProgramDescription';
// ----------------------------------------------------------------------

export const metadata = { title: `Home Page - ${CONFIG.site.name}` };

export default async function Home() {
  return (
    <MainLayout>
      <ProgramDescription />
      <ClientActions />
    </MainLayout>
  );
}
