import React from 'react';

import Header from '../shared/Header';
import DangerZone from '../settings/DangerZone';
import EditUser from './EditUser';
import withUser from '../auth/withUser';
import styles from '@/styles/settings/SettingsPage.module.css';

interface LeaderboardProps {
  username: string;
  isAdmin: boolean;
}

const LeaderboardPage: React.FC<LeaderboardProps> = ({ username, isAdmin }) => {
  return (
    <div>
      <Header isAdmin={isAdmin} />
      <div className={styles.container}>
        <h2 className={styles.pageTitle}>Settings</h2>
        <div className={styles.sections}>
          <EditUser username={username} />
          <DangerZone />
        </div>
      </div>
    </div>
  );
};

export default withUser(LeaderboardPage);
