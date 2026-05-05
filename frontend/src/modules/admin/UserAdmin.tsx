import React, { useEffect, useMemo, useState } from 'react';
import { useInfiniteQuery } from 'react-query';

import Error from '../shared/Error';
import { getAdminUsers, updateAdminUserPassword } from '@/lib/adminRequests';
import type { AdminUser } from '@/types/user';
import styles from '@/styles/admin/UserAdmin.module.css';

interface UserAdminProps {}

const USER_PAGE_SIZE = 5;

const UserAdmin: React.FC<UserAdminProps> = ({}) => {
  const [searchInput, setSearchInput] = useState<string>('');
  const [searchRegex, setSearchRegex] = useState<string>('');
  const [selectedUserEmail, setSelectedUserEmail] = useState<string>('');
  const [newPassword, setNewPassword] = useState<string>('');
  const [isPasswordModalOpen, setIsPasswordModalOpen] = useState<boolean>(false);
  const [passwordError, setPasswordError] = useState<string>('');
  const [showPasswordUpdated, setShowPasswordUpdated] = useState<boolean>(false);

  useEffect(() => {
    const timeout = setTimeout(() => {
      setSearchRegex(searchInput);
    }, 300);

    return () => clearTimeout(timeout);
  }, [searchInput]);

  useEffect(() => {
    if (!isPasswordModalOpen) {
      return;
    }

    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setIsPasswordModalOpen(false);
        setSelectedUserEmail('');
        setNewPassword('');
        setPasswordError('');
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [isPasswordModalOpen]);

  const regexValidation = useMemo(() => {
    if (searchRegex === '') {
      return { isValid: true, error: '' };
    }

    try {
      new RegExp(searchRegex);
      return { isValid: true, error: '' };
    } catch {
      return { isValid: false, error: 'Invalid regex pattern' };
    }
  }, [searchRegex]);

  const { data, fetchNextPage, hasNextPage, isFetchingNextPage, isLoading, isError } = useInfiniteQuery(
    ['adminUsers', searchRegex],
    ({ pageParam = 0 }) => getAdminUsers(pageParam, USER_PAGE_SIZE, searchRegex),
    {
      getNextPageParam: (lastPage) => {
        return lastPage.hasMore ? lastPage.pageIndex + 1 : undefined;
      },
      enabled: regexValidation.isValid,
      refetchOnWindowFocus: false
    }
  );

  if (isError) {
    return <Error />;
  }

  const users: AdminUser[] = data ? data.pages.flatMap((page) => page.data) : [];

  const handlePasswordUpdate = async () => {
    setPasswordError('');

    if (newPassword.length < 8) {
      setPasswordError('New password must be at least 8 characters.');
      return;
    }

    try {
      await updateAdminUserPassword(selectedUserEmail, newPassword);
      setNewPassword('');
      setSelectedUserEmail('');
      setIsPasswordModalOpen(false);
      setShowPasswordUpdated(true);
      setTimeout(() => setShowPasswordUpdated(false), 3500);
    } catch (e: any) {
      setPasswordError(e.message || 'Unable to update password');
    }
  };

  const openPasswordModal = (email: string) => {
    setPasswordError('');
    setSelectedUserEmail(email);
    setNewPassword('');
    setIsPasswordModalOpen(true);
  };

  return (
    <div className={styles.container}>
      <h2 className={styles.title}>Users</h2>
      <input
        className={styles.searchInput}
        type='text'
        placeholder='Search users by regex (username/email)'
        value={searchInput}
        onChange={(e) => setSearchInput(e.target.value)}
      />
      {regexValidation.error && <p className={styles.error}>{regexValidation.error}</p>}
      {passwordError && <p className={styles.error}>{passwordError}</p>}

      <table className={styles.table}>
        <thead>
          <tr>
            <th className={styles.th}>Username</th>
            <th className={styles.th}>Email</th>
            <th className={styles.th}>Points</th>
            <th className={styles.th}>Password</th>
          </tr>
        </thead>
        <tbody>
          {users.map((user, index) => (
            <tr key={`${user.email}-${index}`}>
              <td className={styles.tableElement}>{user.username}</td>
              <td className={styles.tableElement}>{user.email}</td>
              <td className={styles.tableElement}>{user.points}</td>
              <td className={styles.tableElement}>
                <button
                  className={styles.button}
                  onClick={() => openPasswordModal(user.email)}
                >
                  Change Password
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>

      {!isLoading && users.length === 0 && regexValidation.isValid && (
        <p className={styles.empty}>No users found.</p>
      )}

      {hasNextPage && (
        <button
          className={styles.button}
          onClick={() => fetchNextPage()}
          disabled={isFetchingNextPage}
        >
          {isFetchingNextPage ? 'Loading more...' : 'Load More'}
        </button>
      )}

      {showPasswordUpdated && (
        <div className={styles.toast}>User password changed successfully.</div>
      )}

      {isPasswordModalOpen && (
        <div className={styles.modalBackdrop}>
          <div className={styles.modal}>
            <h3 className={styles.modalTitle}>Update User Password</h3>
            <p className={styles.modalText}>{selectedUserEmail}</p>
            <input
              className={styles.passwordInput}
              type='password'
              placeholder='New password'
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
            />
            {passwordError && <p className={styles.error}>{passwordError}</p>}
            <div className={styles.modalActions}>
              <button
                className={styles.button}
                onClick={handlePasswordUpdate}
              >
                Update Password
              </button>
              <button
                className={styles.button}
                onClick={() => {
                  setIsPasswordModalOpen(false);
                  setSelectedUserEmail('');
                  setNewPassword('');
                  setPasswordError('');
                }}
              >
                Cancel
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

export default UserAdmin;
