import { CONFIG } from '@/config-global';
import MainLayout from '@/layouts/main/layout';
import { EnrolmentForm } from './EnrolmentForm';
// ----------------------------------------------------------------------

export const metadata = { title: `Enrol Page - ${CONFIG.site.name}` };

export default function Enrol() {
  return (
    <MainLayout>
      <EnrolmentForm />
    </MainLayout>
  );
}
