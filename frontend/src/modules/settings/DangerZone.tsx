import { useRouter } from 'next/router';
import React, { useState } from 'react';
import { useMutation, useQueryClient } from 'react-query';

import { deleteCurrentUser } from '@/lib/requests';
import styles from '@/styles/settings/DangerZone.module.css';

const DangerZone: React.FC = () => {
  const queryClient = useQueryClient();
  const router = useRouter();
  const [showConfirmation, setShowConfirmation] = useState<boolean>(false);
  const [deleteUserError, setDeleteUserError] = useState<string>('');

  const handleDeleteUser = useMutation(async () => {
    const response = await deleteCurrentUser();
    if (!response.ok) {
      if (response.status === 403) {
        setDeleteUserError(
          'You are the only remaining admin user. Please make someone else admin before deleting your account.'
        );
      } else {
        setDeleteUserError('Unable to delete user.');
      }

      return;
    }

    queryClient.removeQueries();

    router.push('/login');
  });

  return (
    <>
      <div className={styles.dangerZoneContainer}>
        <p className={styles.sectionLabel}>DANGER ZONE</p>
        <button className={styles.dangerRow} onClick={() => setShowConfirmation(true)}>
          <span className={styles.dangerText}>Delete Account</span>
          <span className={styles.chevron}>&rsaquo;</span>
        </button>
      </div>
      {showConfirmation ? (
        <div className={styles.deleteUserPopup}>
          <div className={styles.deleteUserPopupContainer}>
            <p className={styles.popupTitle}>Delete account? This action cannot be undone.</p>
            <button className={styles.popupButton} onClick={() => handleDeleteUser.mutate()}>
              Confirm
            </button>
            <button
              className={styles.popupCancel}
              onClick={() => {
                setShowConfirmation(false);
                setDeleteUserError('');
              }}
            >
              Cancel
            </button>
            {deleteUserError ? <p className={styles.deleteUserError}>{deleteUserError}</p> : null}
          </div>
        </div>
      ) : null}
    </>
  );
};

export default DangerZone;
