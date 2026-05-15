import React, { useState } from 'react';
import { useMutation } from 'react-query';

import { setAccessToken } from '../../lib/accessToken';
import { logUserIn } from '../../lib/requests';
import styles from '@/styles/LoginPage.module.css';
import type { Token } from '../../types/token';
import type { LoginData } from '../../types/auth';

type LoginFormProps = {
  onSuccess: () => void;
};

const LoginForm: React.FC<LoginFormProps> = ({ onSuccess }) => {
  const [formData, setFormData] = useState<LoginData>({
    username: '',
    password: '',
  });
  const [logInError, setLogInError] = useState<string>('');

  const mutation = useMutation(
    async () => {
      const username = formData.username.trim();
      if (!username) {
        throw new Error('Please enter your username.');
      }

      const token: Token = await logUserIn(username, formData.password);

      setAccessToken(token.access_token);
    },
    {
      onSuccess,
    }
  );

  const handleSubmit = (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    setLogInError('');
    mutation.mutate();
  };

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    setFormData((prevData) => ({
      ...prevData,
      [e.target.name]: e.target.value,
    }));
  };

  return (
    <div className={styles.card}>
      <form className={styles.loginForm} onSubmit={handleSubmit}>
        <div className={styles.fieldGroup}>
          <label className={styles.label}>Username</label>
          <input
            className={styles.input}
            type="text"
            name="username"
            value={formData.username}
            onChange={handleChange}
            placeholder="Enter username"
          />
        </div>
        <div className={styles.fieldGroup}>
          <label className={styles.label}>Password</label>
          <input
            className={styles.input}
            type="password"
            name="password"
            value={formData.password}
            onChange={handleChange}
            placeholder="Enter password"
          />
        </div>
        <button className={styles.button} type="submit" disabled={mutation.isLoading}>
          {mutation.isLoading ? 'Loading...' : 'Sign In'}
        </button>
      </form>
      {logInError === '' ? null : <div className={styles.error}>{logInError}</div>}
    </div>
  );
};

export default LoginForm;
