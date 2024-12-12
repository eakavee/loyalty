import { type RouteConfig } from '@react-router/dev/routes';
import { flatRoutes } from '@react-router/fs-routes';

//auto-generate paths using file routing

export default flatRoutes() satisfies RouteConfig;
