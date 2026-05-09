import React, { useState } from 'react';
import { useRouter } from 'next/router';
import { useQuery } from 'react-query';

import withUser from '../auth/withUser';
import MatchAdmin from './MatchAdmin';
import UserAdmin from './UserAdmin';
import WhatsAppAuthAdmin from './WhatsAppAuthAdmin';
import Error from '../shared/Error';
import Loading from '../shared/Loading';
import { getSessionUser } from '@/lib/requests';
import { QUERY_OPTIONS } from '@/lib/constants';
import { SessionUser } from '@/types/user';
import styles from '@/styles/admin/AdminPage.module.css';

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
  return (
    <button className={styles.navButton} onClick={onClick}>
      {text}
    </button>
  )
}

const AdminPage: React.FC<AdminPageProps> = ({}) => {
  const [adminState, setAdminState] = useState<string>('user');
  const [showPointsUpdated, setShowPointsUpdated] = useState<boolean>(false);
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
    <div className={styles.page}>
      <div className={styles.navActions}>
        <NavigationButton text='PAB Home' onClick={() => router.push('/')} />
        <NavigationButton text='Users' onClick={() => setAdminState('user')} />
        <NavigationButton text='Matches' onClick={() => setAdminState('match')} />
        <NavigationButton text='WhatsApp Auth' onClick={() => setAdminState('whatsapp')} />
        <button
          className={styles.navButton}
          onClick={async () => {
            try {
              await updatePoints()
              setShowPointsUpdated(true)
              setTimeout(() => setShowPointsUpdated(false), 3500)
            } catch (e) {
              console.log(e);
            }
          }}
        >
          Update Points
        </button>
      </div>
      {
        (adminState === 'match') &&
        <MatchAdmin />
      }
      {
        (adminState === 'user') &&
        <UserAdmin />
      }
      {
        (adminState === 'whatsapp') &&
        <WhatsAppAuthAdmin />
      }
      {showPointsUpdated && (
        <div className={styles.toast}>Points have been recalculated.</div>
      )}
    </div>
  )
};

export default withUser(AdminPage);
