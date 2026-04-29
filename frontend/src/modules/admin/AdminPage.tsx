import React, { useState } from 'react';
import { useRouter } from 'next/router';
import { useQuery } from 'react-query';

import withUser from '../auth/withUser';
import MatchAdmin from './MatchAdmin';
import Error from '../shared/Error';
import Loading from '../shared/Loading';
import { getSessionUser } from '@/lib/requests';
import { QUERY_OPTIONS } from '@/lib/constants';
import { SessionUser } from '@/types/user';

import { updatePoints } from '@/lib/adminRequests';

interface AdminPageProps {
  username: string;
  isAdmin: boolean
}

interface NavigationButtonProps {
  text: string;
  onClick: () => void
}

const NavigationButton: React.FC<NavigationButtonProps> = ({text, onClick}) => {
  return <button onClick={onClick}>{text}</button>
}

const AdminPage: React.FC<AdminPageProps> = ({}) => {
  const [adminState, setAdminState] = useState<string>('');
  const router = useRouter();

  const { data, isLoading, isError } = useQuery<SessionUser>(
    'sessionUser',
    getSessionUser,
    QUERY_OPTIONS
  );
  
  if (isLoading) {
    return <Loading />;
  };

  if (isError || data?.is_admin != true) {
    return <Error />
  };

  return (
    <div>
      <NavigationButton text='PAB Home' onClick={() => router.push('/')} />
      <NavigationButton text='Users' onClick={() => setAdminState('user')} />
      <NavigationButton text='Matches' onClick={() => setAdminState('match')} />
      <button
        onClick={async () => {
          try {
            await updatePoints()
          } catch (e) {
            console.log(e);
          }
        }}
      >
        Update Points
      </button>
      {
        (adminState === 'match') &&
        <MatchAdmin />
      }
    </div>
  )
};

export default withUser(AdminPage);
