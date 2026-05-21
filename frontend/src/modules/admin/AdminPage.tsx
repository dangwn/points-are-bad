import React, { useState } from 'react';
import { useRouter } from 'next/router';
import { useQuery } from 'react-query';

import withUser from '../auth/withUser';
import MatchAdmin from './MatchAdmin';
import PredictAdmin from './PredictAdmin';
import TeamAdmin from './TeamAdmin';
import UserAdmin from './UserAdmin';
import Error from '../shared/Error';
import Loading from '../shared/Loading';
import { getSessionUser } from '@/lib/requests';
import { QUERY_OPTIONS } from '@/lib/constants';
import { SessionUser } from '@/types/user';
import styles from '@/styles/admin/AdminPage.module.css';

import { updatePoints } from '@/lib/adminRequests';

interface AdminPageProps {
  username: string;
  isAdmin: boolean;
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
  }

  if (isError || data?.is_admin != true) {
    return <Error />;
  }

  return (
    <div className={styles.page}>
      <h1 className={styles.title}>Admin</h1>
      <div className={styles.tabBar}>
        <button className={styles.tab} onClick={() => router.push('/')}>
          Home
        </button>
        <button
          className={`${styles.tab} ${adminState === 'user' ? styles.tabActive : ''}`}
          onClick={() => setAdminState('user')}
        >
          Users
        </button>
        <button
          className={`${styles.tab} ${adminState === 'match' ? styles.tabActive : ''}`}
          onClick={() => setAdminState('match')}
        >
          Matches
        </button>
        <button
          className={`${styles.tab} ${adminState === 'team' ? styles.tabActive : ''}`}
          onClick={() => setAdminState('team')}
        >
          Teams
        </button>
        <button
          className={`${styles.tab} ${adminState === 'predict' ? styles.tabActive : ''}`}
          onClick={() => setAdminState('predict')}
        >
          Predict
        </button>
        <button
          className={styles.tab}
          onClick={async () => {
            try {
              await updatePoints();
              setShowPointsUpdated(true);
              setTimeout(() => setShowPointsUpdated(false), 3500);
            } catch (e) {
              console.log(e);
            }
          }}
        >
          Update Pts
        </button>
      </div>
      {adminState === 'match' && <MatchAdmin />}
      {adminState === 'predict' && <PredictAdmin />}
      {adminState === 'team' && <TeamAdmin />}
      {adminState === 'user' && <UserAdmin />}
      {showPointsUpdated && <div className={styles.toast}>Points have been recalculated.</div>}
    </div>
  );
};

export default withUser(AdminPage);
