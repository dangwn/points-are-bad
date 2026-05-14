import { invalidateSession } from '@/lib/session';
import Link from 'next/link';
import { useRouter } from 'next/router';
import React, { useState } from 'react';
import { useMutation, useQueryClient } from 'react-query';

import styles from '@/styles/Header.module.css';

interface DropdownButtonProps {
  text: string;
  onClick: () => void;
}
interface HeaderProps {
  isAdmin: boolean;
}

const DropdownButton: React.FC<DropdownButtonProps> = ({ text, onClick }) => {
  return (
    <button className={styles.dropdownButton} onClick={onClick}>
      {text}
    </button>
  );
};

const Header: React.FC<HeaderProps> = ({ isAdmin }) => {
  const [showDropdown, setShowDropdown] = useState<boolean>(false);
  const queryClient = useQueryClient();
  const router = useRouter();

  const handleLogout = useMutation(async () => {
    await invalidateSession({ router, queryClient });
  });

  const handleDropdownClick = () => {
    setShowDropdown(!showDropdown);
  };

  return (
    <header className={styles.header}>
      <div className={styles.title}>
        <Link className={styles.a} href="/">
          Points Are Bad
        </Link>
      </div>
      <div>
        <button
          className={`${styles.menu} ${showDropdown ? styles.menuOpen : ''}`}
          onClick={handleDropdownClick}
          aria-label="Menu"
        >
          <span className={styles.menuLine}></span>
          <span className={styles.menuLine}></span>
          <span className={styles.menuLine}></span>
        </button>
        {showDropdown && (
          <div className={styles.dropdown}>
            <button className={styles.dropdownButtonTop} onClick={() => router.push('/')}>
              Home
            </button>
            <DropdownButton text="Rules" onClick={() => router.push('/rules')} />
            <DropdownButton text="Predictions" onClick={() => router.push('/predictions')} />
            <DropdownButton text="Leaderboard" onClick={() => router.push('/leaderboard')} />
            <DropdownButton text="Settings" onClick={() => router.push('/settings')} />
            {isAdmin && <DropdownButton text="Admin" onClick={() => router.push('/admin')} />}
            <button className={styles.dropdownButtonBottom} onClick={() => handleLogout.mutate()}>
              Logout
            </button>
          </div>
        )}
      </div>
    </header>
  );
};

export default Header;
