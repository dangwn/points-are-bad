import React, { useEffect, useMemo, useState } from 'react';
import { useInfiniteQuery, useQuery, useQueryClient } from 'react-query';

import Error from '../shared/Error';
import {
  createAdminUser,
  getAdminUsers,
  getPredictionConfig,
  updateAdminUserPassword,
  updateNewUserAcceptance,
} from '@/lib/adminRequests';
import { QUERY_OPTIONS } from '@/lib/constants';
import { isCanonicalPhoneNumber, normalizePhoneNumber } from '@/lib/phone';
import type { PredictionCutoffConfig } from '@/types/config';
import type { AdminCreateUserPayload, AdminUser } from '@/types/user';
import styles from '@/styles/admin/UserAdmin.module.css';

interface UserAdminProps {}

const USER_PAGE_SIZE = 5;

const UserAdmin: React.FC<UserAdminProps> = ({}) => {
  const queryClient = useQueryClient();
  const [searchInput, setSearchInput] = useState<string>('');
  const [searchRegex, setSearchRegex] = useState<string>('');
  const [selectedUserPhoneNumber, setSelectedUserPhoneNumber] = useState<string>('');
  const [newPassword, setNewPassword] = useState<string>('');
  const [isPasswordModalOpen, setIsPasswordModalOpen] = useState<boolean>(false);
  const [isCreateUserModalOpen, setIsCreateUserModalOpen] = useState<boolean>(false);
  const [passwordError, setPasswordError] = useState<string>('');
  const [createUserError, setCreateUserError] = useState<string>('');
  const [newUserForm, setNewUserForm] = useState<AdminCreateUserPayload>({
    username: '',
    phone_number: '',
    password: '',
    is_admin: false,
  });
  const [acceptNewUsers, setAcceptNewUsers] = useState<boolean>(false);
  const [acceptNewUsersUpdating, setAcceptNewUsersUpdating] = useState<boolean>(false);
  const [toastMessage, setToastMessage] = useState<string>('');

  const { data: predictionConfig } = useQuery<PredictionCutoffConfig>(
    'predictionConfig',
    getPredictionConfig,
    QUERY_OPTIONS
  );

  useEffect(() => {
    if (predictionConfig?.accept_new_users !== undefined) {
      setAcceptNewUsers(predictionConfig.accept_new_users);
    }
  }, [predictionConfig]);

  useEffect(() => {
    const timeout = setTimeout(() => {
      setSearchRegex(searchInput);
    }, 300);

    return () => clearTimeout(timeout);
  }, [searchInput]);

  useEffect(() => {
    if (!isPasswordModalOpen && !isCreateUserModalOpen) {
      return;
    }

    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        closePasswordModal();
        closeCreateUserModal();
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [isPasswordModalOpen, isCreateUserModalOpen]);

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

  const { data, fetchNextPage, hasNextPage, isFetchingNextPage, isLoading, isError } =
    useInfiniteQuery(
      ['adminUsers', searchRegex],
      ({ pageParam = 0 }) => getAdminUsers(pageParam, USER_PAGE_SIZE, searchRegex),
      {
        getNextPageParam: (lastPage) => {
          return lastPage.hasMore ? lastPage.pageIndex + 1 : undefined;
        },
        enabled: regexValidation.isValid,
        refetchOnWindowFocus: false,
      }
    );

  const users: AdminUser[] = data ? data.pages.flatMap((page) => page.data) : [];

  const handlePasswordUpdate = async () => {
    setPasswordError('');

    if (newPassword.length < 8) {
      setPasswordError('New password must be at least 8 characters.');
      return;
    }

    try {
      await updateAdminUserPassword(selectedUserPhoneNumber, newPassword);
      closePasswordModal();
      showToast('User password changed successfully.');
    } catch (e: any) {
      setPasswordError(e.message || 'Unable to update password');
    }
  };

  const closePasswordModal = () => {
    setIsPasswordModalOpen(false);
    setSelectedUserPhoneNumber('');
    setNewPassword('');
    setPasswordError('');
  };

  const closeCreateUserModal = () => {
    setIsCreateUserModalOpen(false);
    setCreateUserError('');
    setNewUserForm({
      username: '',
      phone_number: '',
      password: '',
      is_admin: false,
    });
  };

  const showToast = (message: string) => {
    setToastMessage(message);
    setTimeout(() => setToastMessage(''), 3500);
  };

  const handleToggleNewUserAcceptance = async () => {
    setAcceptNewUsersUpdating(true);
    try {
      const updatedConfig = await updateNewUserAcceptance(!acceptNewUsers);
      setAcceptNewUsers(updatedConfig.accept_new_users);
      showToast(
        updatedConfig.accept_new_users
          ? 'New user signups are now enabled.'
          : 'New user signups are now disabled.'
      );
    } catch (e: any) {
      showToast(e?.message || 'Could not update signup acceptance.');
    } finally {
      setAcceptNewUsersUpdating(false);
    }
  };

  const openPasswordModal = (phoneNumber: string) => {
    setPasswordError('');
    setSelectedUserPhoneNumber(phoneNumber);
    setNewPassword('');
    setIsPasswordModalOpen(true);
  };

  const handleCreateUser = async () => {
    setCreateUserError('');

    const username = newUserForm.username.trim();
    const phoneNumber = newUserForm.phone_number.trim();
    const password = newUserForm.password;

    if (!username || !phoneNumber || !password) {
      setCreateUserError('Please fill all required fields.');
      return;
    }

    if (!isCanonicalPhoneNumber(phoneNumber)) {
      setCreateUserError('Please enter a valid canonical phone number.');
      return;
    }

    if (password.length < 8) {
      setCreateUserError('Password must be at least 8 characters.');
      return;
    }

    try {
      await createAdminUser({
        username,
        phone_number: phoneNumber,
        password,
        is_admin: newUserForm.is_admin,
      });
      closeCreateUserModal();
      await queryClient.invalidateQueries('adminUsers');
      showToast('User created successfully.');
    } catch (e: any) {
      setCreateUserError(e?.message || 'Unable to create user');
    }
  };

  if (isError) {
    return <Error />;
  }

  return (
    <div className={styles.container}>
      <div className={styles.signupToggleCard}>
        <span className={styles.signupToggleLabel}>New user signups</span>
        <span className={styles.signupToggleValue}>{acceptNewUsers ? 'Enabled' : 'Disabled'}</span>
        <button
          className={styles.signupToggleButton}
          onClick={handleToggleNewUserAcceptance}
          disabled={acceptNewUsersUpdating}
        >
          {acceptNewUsers ? 'Disable' : 'Enable'}
        </button>
      </div>

      <div className={styles.actionsRow}>
        <input
          className={styles.searchInput}
          type="text"
          placeholder="Search users..."
          value={searchInput}
          onChange={(e) => setSearchInput(e.target.value)}
        />
        <button
          className={styles.createButton}
          onClick={() => {
            setCreateUserError('');
            setIsCreateUserModalOpen(true);
          }}
        >
          + Create
        </button>
      </div>
      {regexValidation.error && <p className={styles.error}>{regexValidation.error}</p>}

      <div className={styles.userList}>
        {users.map((user, index) => (
          <div key={`${user.phone_number}-${index}`} className={styles.userCard}>
            <div className={styles.userInfo}>
              <span className={styles.username}>{user.username}</span>
              <span className={styles.phone}>{user.phone_number}</span>
            </div>
            <span className={styles.points}>{user.points} pts</span>
            <button
              className={styles.resetPwButton}
              onClick={() => openPasswordModal(user.phone_number)}
            >
              Reset PW
            </button>
          </div>
        ))}
      </div>

      {!isLoading && users.length === 0 && regexValidation.isValid && (
        <p className={styles.empty}>No users found.</p>
      )}

      {hasNextPage && (
        <button
          className={styles.loadMoreButton}
          onClick={() => fetchNextPage()}
          disabled={isFetchingNextPage}
        >
          {isFetchingNextPage ? 'Loading more...' : 'Load More'}
        </button>
      )}

      {toastMessage && <div className={styles.toast}>{toastMessage}</div>}

      {isPasswordModalOpen && (
        <div className={styles.modalBackdrop}>
          <div className={styles.modal}>
            <h3 className={styles.modalTitle}>Update Password</h3>
            <p className={styles.modalText}>{selectedUserPhoneNumber}</p>
            <div className={styles.formGroup}>
              <div>
                <label className={styles.fieldLabel}>New Password</label>
                <input
                  className={styles.input}
                  type="password"
                  placeholder="New password"
                  value={newPassword}
                  onChange={(e) => setNewPassword(e.target.value)}
                />
              </div>
            </div>
            {passwordError && <p className={styles.error}>{passwordError}</p>}
            <div className={styles.modalActions}>
              <button className={styles.primaryButton} onClick={handlePasswordUpdate}>
                Save
              </button>
              <button className={styles.cancelButton} onClick={closePasswordModal}>
                Cancel
              </button>
            </div>
          </div>
        </div>
      )}

      {isCreateUserModalOpen && (
        <div className={styles.modalBackdrop}>
          <div className={styles.modal}>
            <h3 className={styles.modalTitle}>Create User</h3>
            <div className={styles.formGroup}>
              <div>
                <label className={styles.fieldLabel}>Username</label>
                <input
                  className={styles.input}
                  type="text"
                  placeholder="Username"
                  value={newUserForm.username}
                  onChange={(e) =>
                    setNewUserForm((prev) => ({
                      ...prev,
                      username: e.target.value,
                    }))
                  }
                />
              </div>
              <div>
                <label className={styles.fieldLabel}>Phone Number</label>
                <input
                  className={styles.input}
                  type="tel"
                  placeholder="Phone number (digits only)"
                  value={newUserForm.phone_number}
                  onChange={(e) => {
                    const normalized = normalizePhoneNumber('', e.target.value);
                    setNewUserForm((prev) => ({
                      ...prev,
                      phone_number: normalized,
                    }));
                  }}
                />
              </div>
              <div>
                <label className={styles.fieldLabel}>Password</label>
                <input
                  className={styles.input}
                  type="password"
                  placeholder="Password"
                  value={newUserForm.password}
                  onChange={(e) =>
                    setNewUserForm((prev) => ({
                      ...prev,
                      password: e.target.value,
                    }))
                  }
                />
              </div>
              <label className={styles.checkboxRow}>
                <input
                  type="checkbox"
                  checked={newUserForm.is_admin}
                  onChange={(e) =>
                    setNewUserForm((prev) => ({
                      ...prev,
                      is_admin: e.target.checked,
                    }))
                  }
                />
                Admin user
              </label>
            </div>
            {createUserError && <p className={styles.error}>{createUserError}</p>}
            <div className={styles.modalActions}>
              <button className={styles.primaryButton} onClick={handleCreateUser}>
                Create
              </button>
              <button className={styles.cancelButton} onClick={closeCreateUserModal}>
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
