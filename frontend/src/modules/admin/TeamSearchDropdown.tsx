import React, { useEffect, useRef, useState } from 'react';

import styles from '@/styles/admin/TeamSearchDropdown.module.css';
import type { Team } from '@/types/team';

interface TeamSearchDropdownProps {
  teams: Team[];
  value: string;
  onChange: (teamName: string) => void;
  placeholder: string;
}

const TeamSearchDropdown: React.FC<TeamSearchDropdownProps> = ({
  teams,
  value,
  onChange,
  placeholder,
}) => {
  const [isOpen, setIsOpen] = useState<boolean>(false);
  const [highlightedIndex, setHighlightedIndex] = useState<number>(-1);
  const blurTimeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const listRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    return () => {
      if (blurTimeoutRef.current) {
        clearTimeout(blurTimeoutRef.current);
      }
    };
  }, []);

  const filteredTeams = teams.filter((team) =>
    team.team_name.toLowerCase().includes(value.toLowerCase())
  );

  useEffect(() => {
    setHighlightedIndex(-1);
  }, [value]);

  useEffect(() => {
    if (!isOpen) {
      setHighlightedIndex(-1);
    }
  }, [isOpen]);

  const handleBlur = () => {
    blurTimeoutRef.current = setTimeout(() => {
      setIsOpen(false);
    }, 150);
  };

  const handleSelect = (teamName: string) => {
    onChange(teamName);
    setIsOpen(false);
  };

  const handleKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (!isOpen || filteredTeams.length === 0) {
      return;
    }

    if (e.key === 'ArrowDown') {
      e.preventDefault();
      setHighlightedIndex((prev) => (prev < filteredTeams.length - 1 ? prev + 1 : 0));
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      setHighlightedIndex((prev) => (prev > 0 ? prev - 1 : filteredTeams.length - 1));
    } else if (e.key === 'Enter') {
      e.preventDefault();
      if (highlightedIndex >= 0 && highlightedIndex < filteredTeams.length) {
        handleSelect(filteredTeams[highlightedIndex].team_name);
      }
    } else if (e.key === 'Escape') {
      setIsOpen(false);
    }
  };

  useEffect(() => {
    if (highlightedIndex >= 0 && listRef.current) {
      const items = listRef.current.children;
      if (items[highlightedIndex]) {
        (items[highlightedIndex] as HTMLElement).scrollIntoView({
          block: 'nearest',
        });
      }
    }
  }, [highlightedIndex]);

  return (
    <div className={styles.wrapper}>
      <input
        className={styles.input}
        type="text"
        placeholder={placeholder}
        value={value}
        onChange={(e) => {
          onChange(e.target.value);
          setIsOpen(true);
        }}
        onFocus={() => setIsOpen(true)}
        onBlur={handleBlur}
        onKeyDown={handleKeyDown}
      />
      {isOpen && value.length > 0 && filteredTeams.length > 0 && (
        <div className={styles.dropdownList} ref={listRef}>
          {filteredTeams.map((team, index) => (
            <div
              key={team.team_id}
              className={`${styles.dropdownItem}${
                index === highlightedIndex ? ` ${styles.highlighted}` : ''
              }`}
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => handleSelect(team.team_name)}
              onMouseEnter={() => setHighlightedIndex(index)}
            >
              {team.team_name}
            </div>
          ))}
        </div>
      )}
    </div>
  );
};

export default TeamSearchDropdown;
