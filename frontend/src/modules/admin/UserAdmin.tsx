import React, { useEffect, useMemo, useState } from 'react';
import { useInfiniteQuery, useQueryClient } from 'react-query';

import Error from '../shared/Error';
import { createAdminUser, getAdminUsers, updateAdminUserPassword } from '@/lib/adminRequests';
import { isCanonicalPhoneNumber, normalizePhoneNumber } from '@/lib/phone';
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
  const [toastMessage, setToastMessage] = useState<string>('');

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
      <h2 className={styles.title}>Users</h2>
      <div className={styles.actionsRow}>
        <input
          className={styles.searchInput}
          type="text"
          placeholder="Search users by regex (username/phone)"
          value={searchInput}
          onChange={(e) => setSearchInput(e.target.value)}
        />
        <button
          className={styles.button}
          onClick={() => {
            setCreateUserError('');
            setIsCreateUserModalOpen(true);
          }}
        >
          Create User
        </button>
      </div>
      {regexValidation.error && <p className={styles.error}>{regexValidation.error}</p>}

      <table className={styles.table}>
        <thead>
          <tr>
            <th className={styles.th}>Username</th>
            <th className={styles.th}>Phone number</th>
            <th className={styles.th}>Points</th>
            <th className={styles.th}>Password</th>
          </tr>
        </thead>
        <tbody>
          {users.map((user, index) => (
            <tr key={`${user.phone_number}-${index}`}>
              <td className={styles.tableElement}>{user.username}</td>
              <td className={styles.tableElement}>{user.phone_number}</td>
              <td className={styles.tableElement}>{user.points}</td>
              <td className={styles.tableElement}>
                <button
                  className={styles.button}
                  onClick={() => openPasswordModal(user.phone_number)}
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

      {toastMessage && <div className={styles.toast}>{toastMessage}</div>}
      {isPasswordModalOpen && (
        <div className={styles.modalBackdrop}>
          <div className={styles.modal}>
            <h3 className={styles.modalTitle}>Update User Password</h3>
            <p className={styles.modalText}>{selectedUserPhoneNumber}</p>
            <input
              className={styles.passwordInput}
              type="password"
              placeholder="New password"
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
            />
            {passwordError && <p className={styles.error}>{passwordError}</p>}
            <div className={styles.modalActions}>
              <button className={styles.button} onClick={handlePasswordUpdate}>
                Update Password
              </button>
              <button className={styles.button} onClick={closePasswordModal}>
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
            <div className={styles.formGrid}>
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
              <button className={styles.button} onClick={handleCreateUser}>
                Create
              </button>
              <button className={styles.button} onClick={closeCreateUserModal}>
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
