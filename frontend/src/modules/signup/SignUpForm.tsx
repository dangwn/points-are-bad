import React, { useEffect, useState } from 'react';
import { useRouter } from 'next/router';
import { useMutation } from 'react-query';
import PhoneInput, { isValidPhoneNumber } from 'react-phone-number-input';
import type { Value } from 'react-phone-number-input';
import 'react-phone-number-input/style.css';

import { setAccessToken } from '@/lib/accessToken';
import { checkVerificationToken, createUser, sendVerificationWhatsApp } from '@/lib/requests';

import styles from '@/styles/SignUpPage.module.css';
import type { SignUpData } from '@/types/auth';
import type { Token } from '@/types/token';

interface SignUpFormProps {
  onSuccess: () => void;
}

const SignUpForm: React.FC<SignUpFormProps> = ({ onSuccess }) => {
  const [phoneValue, setPhoneValue] = useState<Value | undefined>(undefined);
  const [verificationToken, setVerificationToken] = useState<string>('');
  const [verificationSent, setVerificationSent] = useState<boolean>(false);
  const [formData, setFormData] = useState<SignUpData>({
    username: '',
    password: '',
    confirmPassword: '',
  });
  const [tokenInvalid, setTokenInvalid] = useState<boolean>(false);
  const [signUpError, setSignUpError] = useState<string>('');
  const router = useRouter();

  useEffect(() => {
    const { token } = router.query;
    if (typeof token === 'string') {
      checkVerificationToken(token).then((valid) => {
        if (valid) {
          setVerificationToken(token);
        } else {
          setTokenInvalid(true);
        }
      });
    }
    setVerificationSent(false);
  }, [router.query]);

  const createVerificationToken = useMutation(async () => {
    try {
      if (!phoneValue || !isValidPhoneNumber(phoneValue)) {
        throw new Error('Please enter a valid phone number.');
      }
      const digits = phoneValue.replace(/\D/g, '');
      await sendVerificationWhatsApp(digits);
      setVerificationSent(true);
    } catch (e: any) {
      setSignUpError(e.message);
    }
  });

  const signUpUser = useMutation(
    async () => {
      if (formData.password !== formData.confirmPassword) {
        setSignUpError('Passwords do not match!');
      } else if (formData.password.length < 8) {
        setSignUpError('Password must be at least 8 characters!');
      } else if (formData.username.length < 3) {
        setSignUpError('Username must be at least 3 characters long!');
      } else {
        try {
          const data: Token = await createUser(
            verificationToken,
            formData.username,
            formData.password
          );
          setAccessToken(data.access_token);
          return;
        } catch {
          setSignUpError('Could not sign user up. Please start again.');
        }
      }
      throw new Error('Could not sign up user.');
    },
    {
      onSuccess,
    }
  );

  const handleCreateVerificationTokenSubmit = (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    setSignUpError('');
    createVerificationToken.mutate();
  };

  const handleCreateUserSubmit = (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    setSignUpError('');
    signUpUser.mutate();
  };

  const handleCreateUserChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    setFormData((prevData) => ({
      ...prevData,
      [e.target.name]: e.target.value,
    }));
  };

  if (tokenInvalid) {
    return (
      <div className={styles.formWrapper}>
        <p className={styles.error}>This verification link is invalid or has expired.</p>
        <button className={styles.outlineButton} onClick={() => router.push('/login')}>
          Back to Login
        </button>
      </div>
    );
  }

  if (verificationSent) {
    return (
      <div className={styles.formWrapper}>
        <h3 className={styles.verificationSent}>Verification message sent to WhatsApp!</h3>
        <button className={styles.outlineButton} onClick={() => router.push('/login')}>
          Back to Login
        </button>
      </div>
    );
  }

  return (
    <div className={styles.formWrapper}>
      {verificationToken === '' ? (
        <>
          <div className={styles.card}>
            <form className={styles.signUpForm} onSubmit={handleCreateVerificationTokenSubmit}>
              <div className={styles.fieldGroup}>
                <label className={styles.label}>Phone number</label>
                <PhoneInput
                  className={styles.phoneInput}
                  defaultCountry="GB"
                  value={phoneValue}
                  onChange={setPhoneValue}
                  placeholder="Phone number"
                />
              </div>
              <button
                className={styles.button}
                type="submit"
                disabled={createVerificationToken.isLoading}
              >
                {createVerificationToken.isLoading ? 'Loading...' : 'Verify WhatsApp'}
              </button>
            </form>
          </div>
          <p className={styles.helperText}>We&apos;ll send a verification code to your WhatsApp</p>
          <div className={styles.divider}>
            <span className={styles.dividerLine} />
            <span className={styles.dividerText}>or</span>
            <span className={styles.dividerLine} />
          </div>
          <p className={styles.alreadyAccount}>Already got an account?</p>
          <button
            className={styles.outlineButton}
            onClick={() => {
              router.push('/login');
            }}
          >
            Log In
          </button>
        </>
      ) : (
        <div className={styles.card}>
          <form className={styles.signUpForm} onSubmit={handleCreateUserSubmit}>
            <div className={styles.fieldGroup}>
              <label className={styles.label}>Username</label>
              <input
                className={styles.input}
                type="text"
                name="username"
                value={formData.username}
                onChange={handleCreateUserChange}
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
                onChange={handleCreateUserChange}
                placeholder="Password"
              />
            </div>
            <div className={styles.fieldGroup}>
              <label className={styles.label}>Confirm Password</label>
              <input
                className={styles.input}
                type="password"
                name="confirmPassword"
                value={formData.confirmPassword}
                onChange={handleCreateUserChange}
                placeholder="Confirm Password"
              />
            </div>
            <button className={styles.button} type="submit" disabled={signUpUser.isLoading}>
              {signUpUser.isLoading ? 'Loading...' : 'Create Account'}
            </button>
          </form>
        </div>
      )}
      {signUpError === '' ? null : <div className={styles.error}>{signUpError}</div>}
    </div>
  );
};

export default SignUpForm;
