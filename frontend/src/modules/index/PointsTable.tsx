import React from 'react';

import { createPositionString } from '@/lib/change';

import styles from '@/styles/HomePage.module.css';

interface PointsTableProps {
  username: string;
  points: number;
  correctScores: number;
  largestError: number;
  position: number | null;
}

const PointsTable: React.FC<PointsTableProps> = ({
  username,
  points,
  correctScores,
  largestError,
  position,
}) => {
  return (
    <div className={styles.profileCard}>
      <div className={styles.profileTopSection}>
        <div className={styles.profileAvatar}>
          <span className={styles.profileAvatarLetter}>{username ? username.charAt(0) : ''}</span>
        </div>
        <div className={styles.profileInfo}>
          <div className={styles.profileUsername}>{username}</div>
          <div className={styles.profilePosition}>{createPositionString(position)}</div>
        </div>
      </div>
      <div className={styles.statsRow}>
        <div className={styles.statBox}>
          <div className={styles.statValuePrimary}>{points}</div>
          <div className={styles.statLabel}>Points</div>
        </div>
        <div className={styles.statBox}>
          <div className={styles.statValue}>{correctScores}</div>
          <div className={styles.statLabel}>Correct Scores</div>
        </div>
        <div className={styles.statBox}>
          <div className={styles.statValue}>{largestError}</div>
          <div className={styles.statLabel}>Largest Error</div>
        </div>
      </div>
    </div>
  );
};

export default PointsTable;
