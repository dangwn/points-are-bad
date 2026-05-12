import Cookies from 'js-cookie';
import { useRouter } from 'next/router';
import React, { useEffect } from 'react';

import { setAccessToken } from '@/lib/accessToken';
import { refreshAccessToken } from '@/lib/requests';
import { invalidateSession } from '@/lib/session';
import type { Token } from '@/types/token';

/*
 * Component wrapper to verify whether a user is logged in or not
 * If the refresh token is present, push them to the home page
 */
const withLogin = (WrappedComponent: React.FC) => {
  const LoginWrapper: React.FC = (props) => {
    const router = useRouter();

    useEffect(() => {
      const bootstrapSession = async (): Promise<void> => {
        const refreshToken = Cookies.get('X-Refresh-Token');

        if (refreshToken === undefined) {
          return;
        }

        try {
          const { access_token }: Token = await refreshAccessToken();
          setAccessToken(access_token);
          await router.replace('/');
        } catch {
          await invalidateSession({ router });
        }
      };

      void bootstrapSession();
    }, [router]);

    return <WrappedComponent {...props} />;
  };

  return LoginWrapper;
};

export default withLogin;
