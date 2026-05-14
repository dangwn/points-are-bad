import React from 'react';
import { useRouter } from 'next/router';

import LoginForm from './LoginForm';
import styles from '@/styles/LoginPage.module.css';

interface LoginPageProps {}

const LoginPage: React.FC<LoginPageProps> = ({}) => {
  const router = useRouter();

  return (
    <div className={styles.container}>
      <div className={styles.loginPageContainer}>
        <h1 className={styles.loginHeader}>Points Are Bad</h1>
        <p className={styles.subtitle}>Sign in to continue</p>
        <LoginForm onSuccess={() => router.push('/')} />
        <div className={styles.divider}>
          <span className={styles.dividerLine} />
          <span className={styles.dividerText}>or</span>
          <span className={styles.dividerLine} />
        </div>
        <button
          className={styles.outlineButton}
          onClick={() => {
            router.push('/signup');
          }}
        >
          Create an Account
        </button>
      </div>
    </div>
  );
};

export default LoginPage;
