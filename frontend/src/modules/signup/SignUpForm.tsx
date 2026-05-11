import React, { useEffect, useState } from 'react';
import { useRouter } from 'next/router';
import { useMutation } from 'react-query';

import { setAccessToken } from '@/lib/accessToken';
import { isCanonicalPhoneNumber, normalizePhoneNumber } from '@/lib/phone';
import { createUser, sendVerificationWhatsApp } from '@/lib/requests';

import styles from '@/styles/SignUpPage.module.css';
import type { SignUpData } from '@/types/auth';
import type { Token } from '@/types/token';

interface SignUpFormProps {
  onSuccess: () => void
}

const SignUpForm: React.FC<SignUpFormProps> = ({ onSuccess }) => {
  const [countryCode, setCountryCode] = useState<string>('+44');
  const [phoneNumber, setPhoneNumber] = useState<string>('');
  const [verificationToken, setVerificationToken] = useState<string>('');
  const [verificationSent, setVerificationSent] = useState<boolean>(false)
  const [formData, setFormData] = useState<SignUpData>({
    username:'',
    password:'',
    confirmPassword:''
  })
  const [signUpError, setSignUpError] = useState<string>('');
  const router = useRouter();

  useEffect(() => {
    const { token } = router.query;
    if (typeof(token) === 'string') {
      // @TODO add token verification
      setVerificationToken(token);
    };
    setVerificationSent(false);
  }, [router.query]);

  const createVerificationToken = useMutation(
    async () => {
      try {
        const normalizedPhone = normalizePhoneNumber(countryCode, phoneNumber);
        if (!isCanonicalPhoneNumber(normalizedPhone)) {
          throw new Error('Please enter a valid phone number.');
        }
        await sendVerificationWhatsApp(normalizedPhone);
        setVerificationSent(true);
      } catch (e: any) {
        setSignUpError(e.message);
      }
    }
  )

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
          setSignUpError('Could not sign user up. Please start again.')
        };
      };
      throw new Error('Could not sign up user.')
    },
    {
      onSuccess
    }
  )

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

  if (verificationSent) {
    return <h3>Verification message sent to WhatsApp!</h3>
  }

  return (
      <div>
        {
          (verificationToken === '') ?
          <div className={styles.signUpForm}>
          <form className={styles.signUpForm} onSubmit={handleCreateVerificationTokenSubmit}>
            <div className={styles.phoneNumberRow}>
              <input
                className={`${styles.input} ${styles.phonePrefixInput}`}
                type='text'
                name='countryCode'
                value={countryCode}
                onChange={(e) => setCountryCode(e.target.value)}
                placeholder='+44'
              />
              <input
                className={`${styles.input} ${styles.phoneNumberInput}`}
                type='tel'
                name='phoneNumber'
                value={phoneNumber}
                onChange={(e) => setPhoneNumber(e.target.value)}
                placeholder='Phone number'
              />
            </div>
            <button
              className={styles.button}
              type='submit'
              disabled={createVerificationToken.isLoading}
            >
              {createVerificationToken.isLoading ? 'Loading...' : 'Verify WhatsApp'}
            </button>
          </form>
          <hr className={styles.signUpHR}/>
          <p className={styles.h3}>Already got an account?</p>
          <button className={styles.button} onClick={() => {
            router.push('/login');
          }}>
            Log In
          </button>
          </div> :
          <form className={styles.signUpForm} onSubmit={handleCreateUserSubmit}>
              <input
                className={styles.input}
                type='text'
                name='username'
                value={formData.username}
                onChange={handleCreateUserChange}
                placeholder='Username'
              />
              <input
                className={styles.input}
                type='password'
                name='password'
                value={formData.password}
                onChange={handleCreateUserChange}
                placeholder='Password'
              />
              <input
                className={styles.input}
                type='password'
                name='confirmPassword'
                value={formData.confirmPassword}
                onChange={handleCreateUserChange}
                placeholder='Confirm Password'
              />
            <button
              className={styles.button}
              type='submit'
              disabled={signUpUser.isLoading}
            >
              {signUpUser.isLoading ? 'Loading...': 'Create Account'}
            </button>
          </form>
        }
        {(signUpError === '') ? null : (<div className={styles.error}>{signUpError}</div>)}
      </div>
  )
}

export default SignUpForm;
