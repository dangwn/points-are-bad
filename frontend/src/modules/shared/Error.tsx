import React, { useEffect } from 'react';
import { useRouter } from 'next/router';

import { deleteAccessToken } from '../../lib/accessToken';

import styles from '@/styles/shared/Error.module.css';

const Error: React.FC = () => {
  const router = useRouter();

  useEffect(() => {
    deleteAccessToken();
  }, []);

  const handleBackToLogin = () => {
    void router.push('/login');
  };

  return (
    <div className={styles.container}>
      <div className={styles.card}>
        <div className={styles.icon}>!</div>
        <h1 className={styles.title}>Something went wrong...</h1>
        <button type="button" className={styles.button} onClick={handleBackToLogin}>
          Back to Login
        </button>
      </div>
    </div>
  );
};

export default Error;
