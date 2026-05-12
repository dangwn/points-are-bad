import Cookies from 'js-cookie';
import { useRouter } from 'next/router';
import React, { useEffect, useState } from 'react';

import { setAccessToken } from '../../lib/accessToken';
import { refreshAccessToken } from '../../lib/requests';
import { invalidateSession } from '../../lib/session';
import type { Token } from '../../types/token';

import jwt_decode from 'jwt-decode';

interface WithAuthProps {}

type DecodedAccessToken = {
  iat: number;
  exp: number;
  is_admin: boolean;
  username: string;
  sub: string;
};

/*
 * Component wrapper to keep access token updated
 * Wrapper checks if the expire time of the token is after the current time
 *  - If it is, just return component
 *  - If not, hit refresh endpoint to get a new refresh token
 *      If an error is thrown, log the user out and send them to login
 */
const withAuth = (WrappedComponent: React.FC<WithAuthProps>) => {
  const AuthWrapper: React.FC = (props) => {
    const router = useRouter();
    const [isReady, setIsReady] = useState<boolean>(false);

    useEffect(() => {
      let mounted = true;

      const bootstrapSession = async (): Promise<void> => {
        const refreshToken: string | undefined = Cookies.get('X-Refresh-Token');
        if (refreshToken === undefined) {
          await invalidateSession({ router });
          return;
        }

        try {
          const { access_token }: Token = await refreshAccessToken();

          const decodedToken: DecodedAccessToken = jwt_decode(access_token);
          if (decodedToken.exp <= Date.now() / 1000) {
            await invalidateSession({ router });
            return;
          }

          setAccessToken(access_token);
          if (mounted) {
            setIsReady(true);
          }
        } catch {
          await invalidateSession({ router });
        }
      };

      void bootstrapSession();
      return () => {
        mounted = false;
      };
    }, [router]);

    if (!isReady) {
      return null;
    }

    return <WrappedComponent {...props} />;
  };

  return AuthWrapper;
};

export default withAuth;
