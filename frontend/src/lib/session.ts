import type { NextRouter } from 'next/router';
import type { QueryClient } from 'react-query';

import { deleteAccessToken } from './accessToken';
import { logUserOut } from './requests';

type InvalidateSessionOptions = {
  router: NextRouter;
  queryClient?: QueryClient;
};

export const invalidateSession = async ({
  router,
  queryClient,
}: InvalidateSessionOptions): Promise<void> => {
  try {
    await logUserOut();
  } catch {}

  queryClient?.removeQueries();
  deleteAccessToken();
  await router.replace('/login');
};
