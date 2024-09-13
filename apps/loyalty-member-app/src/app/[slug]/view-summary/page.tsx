import { CONFIG } from '@/config-global';
import MainLayout from '@/layouts/main/layout';
import { ViewSummary } from './ViewSummary';

export const metadata = { title: `View Summary - ${CONFIG.site.name}` };

export default function Enrol() {
  return (
    <MainLayout showProgramName={false}>
      <ViewSummary />
    </MainLayout>
  );
}
