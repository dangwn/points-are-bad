import { invalidateSession } from '@/lib/session';
import Link from 'next/link';
import { useRouter } from 'next/router';
import React, { useEffect, useRef, useState } from 'react';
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
  const menuRef = useRef<HTMLDivElement>(null);
  const queryClient = useQueryClient();
  const router = useRouter();

  useEffect(() => {
    if (!showDropdown) return;

    const handleClickOutside = (e: MouseEvent) => {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) {
        setShowDropdown(false);
      }
    };

    document.addEventListener('mousedown', handleClickOutside);
    return () => document.removeEventListener('mousedown', handleClickOutside);
  }, [showDropdown]);

  const handleLogout = useMutation(async () => {
    await invalidateSession({ router, queryClient });
  });

  const handleDropdownClick = () => {
    setShowDropdown(!showDropdown);
  };

  const navigateTo = (path: string) => {
    setShowDropdown(false);
    if (router.pathname !== path) {
      router.push(path);
    }
  };

  return (
    <header className={styles.header}>
      <div className={styles.title}>
        <Link className={styles.a} href="/">
          Points Are Bad
        </Link>
      </div>
      <div ref={menuRef}>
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
            <button className={styles.dropdownButtonTop} onClick={() => navigateTo('/')}>
              Home
            </button>
            <DropdownButton text="Rules" onClick={() => navigateTo('/rules')} />
            <DropdownButton text="Predictions" onClick={() => navigateTo('/predictions')} />
            <DropdownButton text="Leaderboard" onClick={() => navigateTo('/leaderboard')} />
            <DropdownButton text="Settings" onClick={() => navigateTo('/settings')} />
            {isAdmin && <DropdownButton text="Admin" onClick={() => navigateTo('/admin')} />}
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
