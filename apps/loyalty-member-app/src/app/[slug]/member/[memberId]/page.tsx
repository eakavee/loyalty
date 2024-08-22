import { CONFIG } from '@/config-global';
import Home from './Home';

// ----------------------------------------------------------------------

export const metadata = { title: `Member - ${CONFIG.site.name}` };

export default function Member() {
  return <Home />;
}
