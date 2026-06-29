import React, { useEffect, useMemo, useState } from 'react';
import { useQuery } from 'react-query';

import Loading from '../shared/Loading';
import ErrorComponent from '../shared/Error';
import TeamSearchDropdown from './TeamSearchDropdown';
import {
  createMatch,
  deleteMatch,
  getAllTeams,
  getFullMatchesByMatchDay,
  getPredictionConfig,
  updatePredictionCutoff,
  updateMatch,
} from '@/lib/adminRequests';
import {
  preventNonIntegerInput,
  toLocalDateFromUTC,
  toLocalDateTimeInputFromUTC,
  toLocalTimeFromUTC,
  toUTCDateTimeFromLocalInput,
} from '@/lib/change';
import { QUERY_OPTIONS } from '@/lib/constants';
import { getAllMatchDays } from '@/lib/requests';
import styles from '@/styles/admin/MatchAdmin.module.css';
import type { PredictionCutoffConfig } from '@/types/config';
import type { AllMatchDays, MatchWithId } from '@/types/match';
import type { Team } from '@/types/team';

interface MatchAdminProps {}

type MatchEditForm = {
  match_id: string;
  home: string;
  away: string;
  match_datetime_local: string;
  match_day: number;
  home_goals: string;
  away_goals: string;
  can_have_penalties: boolean;
  penalties: boolean | null;
};

type NewMatchForm = {
  home: string;
  away: string;
  match_datetime_local: string;
  match_day: number | '';
  can_have_penalties: boolean;
};

const buildEditForm = (match: MatchWithId): MatchEditForm => {
  return {
    match_id: match.match_id,
    home: match.home,
    away: match.away,
    match_datetime_local: toLocalDateTimeInputFromUTC(match.match_datetime_utc),
    match_day: match.match_day,
    home_goals:
      match.home_goals === null || Number.isNaN(match.home_goals) ? '' : String(match.home_goals),
    away_goals:
      match.away_goals === null || Number.isNaN(match.away_goals) ? '' : String(match.away_goals),
    can_have_penalties: match.can_have_penalties,
    penalties: match.penalties,
  };
};

const parseGoalsInput = (value: string): number | null => {
  const trimmedValue = value.trim();
  if (trimmedValue === '') {
    return null;
  }

  const parsedValue = Number(trimmedValue);
  if (!Number.isInteger(parsedValue) || parsedValue < 0) {
    throw new Error('Goals must be a whole number or empty.');
  }

  return parsedValue;
};

const MatchAdmin: React.FC<MatchAdminProps> = ({}) => {
  const [matches, setMatches] = useState<MatchWithId[]>([]);
  const [selectedMatchDay, setSelectedMatchDay] = useState<number | null>(null);
  const [matchesByDay, setMatchesByDay] = useState<Record<number, MatchWithId[]>>({});
  const [isMatchesByDayLoading, setIsMatchesByDayLoading] = useState<boolean>(false);
  const [isMatchesByDayError, setIsMatchesByDayError] = useState<boolean>(false);
  const [searchInput, setSearchInput] = useState<string>('');
  const [searchRegex, setSearchRegex] = useState<string>('');
  const [isEditModalOpen, setIsEditModalOpen] = useState<boolean>(false);
  const [isCreateModalOpen, setIsCreateModalOpen] = useState<boolean>(false);
  const [isCutoffEditing, setIsCutoffEditing] = useState<boolean>(false);
  const [selectedMatchForm, setSelectedMatchForm] = useState<MatchEditForm | null>(null);
  const [newMatchForm, setNewMatchForm] = useState<NewMatchForm>({
    home: '',
    away: '',
    match_datetime_local: '',
    match_day: '',
    can_have_penalties: false,
  });
  const [predictionCutoffHours, setPredictionCutoffHours] = useState<number>(4);
  const [predictionCutoffError, setPredictionCutoffError] = useState<string>('');
  const [message, setMessage] = useState<string>('');
  const [errorMessage, setErrorMessage] = useState<string>('');

  const {
    data: allMatchDays,
    isLoading: isAllMatchDaysLoading,
    isError: isAllMatchDaysError,
    refetch: refetchAllMatchDays,
  } = useQuery<AllMatchDays>('adminAllMatchDays', getAllMatchDays, QUERY_OPTIONS);

  const {
    data: predictionConfig,
    isLoading: isPredictionConfigLoading,
    isError: isPredictionConfigError,
  } = useQuery<PredictionCutoffConfig>('predictionConfig', getPredictionConfig, QUERY_OPTIONS);

  const { data: teams } = useQuery<Team[]>('adminTeams', getAllTeams, QUERY_OPTIONS);

  useEffect(() => {
    if (!allMatchDays) {
      return;
    }

    const availableDays = [...allMatchDays.upcoming_matchdays, ...allMatchDays.complete_matchdays]
      .filter((value, index, self) => self.indexOf(value) === index)
      .sort((a, b) => a - b);

    if (availableDays.length === 0) {
      if (selectedMatchDay !== null) {
        setSelectedMatchDay(null);
      }
      return;
    }

    if (selectedMatchDay === null || !availableDays.includes(selectedMatchDay)) {
      if (allMatchDays.upcoming_matchdays.length > 0) {
        setSelectedMatchDay(allMatchDays.upcoming_matchdays[0]);
      } else {
        setSelectedMatchDay(availableDays[0]);
      }
    }
  }, [allMatchDays, selectedMatchDay]);

  useEffect(() => {
    let cancelled = false;

    const fetchMatchesForDay = async () => {
      if (selectedMatchDay === null || matchesByDay[selectedMatchDay]) {
        return;
      }

      setIsMatchesByDayLoading(true);
      setIsMatchesByDayError(false);
      try {
        const payload = await getFullMatchesByMatchDay(selectedMatchDay);
        if (!cancelled) {
          setMatchesByDay((prev) => ({
            ...prev,
            [selectedMatchDay]: payload,
          }));
        }
      } catch {
        if (!cancelled) {
          setIsMatchesByDayError(true);
        }
      } finally {
        if (!cancelled) {
          setIsMatchesByDayLoading(false);
        }
      }
    };

    fetchMatchesForDay();

    return () => {
      cancelled = true;
    };
  }, [selectedMatchDay, matchesByDay]);

  useEffect(() => {
    if (selectedMatchDay === null) {
      setMatches([]);
      return;
    }

    setMatches(matchesByDay[selectedMatchDay] || []);
  }, [selectedMatchDay, matchesByDay]);

  useEffect(() => {
    if (predictionConfig?.prediction_cutoff_hours_before !== undefined) {
      setPredictionCutoffHours(predictionConfig.prediction_cutoff_hours_before);
    }
  }, [predictionConfig]);

  useEffect(() => {
    const timeout = setTimeout(() => {
      setSearchRegex(searchInput);
    }, 300);

    return () => clearTimeout(timeout);
  }, [searchInput]);

  useEffect(() => {
    if (!isEditModalOpen && !isCreateModalOpen) {
      return;
    }

    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setIsEditModalOpen(false);
        setIsCreateModalOpen(false);
        setSelectedMatchForm(null);
        setErrorMessage('');
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [isEditModalOpen, isCreateModalOpen]);

  const regexValidation = useMemo(() => {
    if (searchRegex === '') {
      return { isValid: true, error: '' };
    }

    try {
      new RegExp(searchRegex, 'i');
      return { isValid: true, error: '' };
    } catch {
      return { isValid: false, error: 'Invalid regex pattern' };
    }
  }, [searchRegex]);

  const availableMatchDays: number[] = useMemo(() => {
    if (!allMatchDays) {
      return [];
    }

    const values = [...allMatchDays.complete_matchdays, ...allMatchDays.upcoming_matchdays];
    return Array.from(new Set(values)).sort((a, b) => a - b);
  }, [allMatchDays]);

  const filteredMatches = useMemo(() => {
    if (!regexValidation.isValid || searchRegex === '') {
      return matches;
    }

    const regex = new RegExp(searchRegex, 'i');
    return matches.filter((match) => {
      return (
        regex.test(match.home) || regex.test(match.away) || regex.test(match.match_datetime_utc)
      );
    });
  }, [matches, regexValidation.isValid, searchRegex]);

  const closeEditModal = () => {
    setIsEditModalOpen(false);
    setSelectedMatchForm(null);
    setErrorMessage('');
  };

  const closeCreateModal = () => {
    setIsCreateModalOpen(false);
    setNewMatchForm({
      home: '',
      away: '',
      match_datetime_local: '',
      match_day: '',
      can_have_penalties: false,
    });
    setErrorMessage('');
  };

  const showToast = (newMessage: string) => {
    setMessage(newMessage);
    setTimeout(() => setMessage(''), 3500);
  };

  const refreshMatchData = async () => {
    setMatchesByDay({});
    setMatches([]);
    await refetchAllMatchDays();
  };

  const handleUpdatePredictionCutoff = async () => {
    if (predictionCutoffHours < 0 || !Number.isInteger(predictionCutoffHours)) {
      setPredictionCutoffError('Hours must be a non-negative whole number.');
      return;
    }

    try {
      const updatedConfig = await updatePredictionCutoff(predictionCutoffHours);
      setPredictionCutoffHours(updatedConfig.prediction_cutoff_hours_before);
      setPredictionCutoffError('');
      setIsCutoffEditing(false);
      showToast(
        `Predictions now lock ${updatedConfig.prediction_cutoff_hours_before}h before kickoff.`
      );
    } catch (e: any) {
      setPredictionCutoffError(e?.message || 'Could not update prediction cutoff.');
    }
  };

  const handleOpenEditModal = (match: MatchWithId) => {
    setSelectedMatchForm(buildEditForm(match));
    setErrorMessage('');
    setIsEditModalOpen(true);
  };

  const handleUpdateMatch = async () => {
    if (!selectedMatchForm) {
      return;
    }

    if (
      !selectedMatchForm.home.trim() ||
      !selectedMatchForm.away.trim() ||
      !selectedMatchForm.match_datetime_local
    ) {
      setErrorMessage('Please fill all required fields.');
      return;
    }

    if (!Number.isInteger(selectedMatchForm.match_day) || selectedMatchForm.match_day < -1) {
      setErrorMessage('Match day must be a whole number greater than or equal to -1.');
      return;
    }

    try {
      const payload: MatchWithId = {
        match_id: selectedMatchForm.match_id,
        home: selectedMatchForm.home.trim(),
        away: selectedMatchForm.away.trim(),
        match_datetime_utc: toUTCDateTimeFromLocalInput(selectedMatchForm.match_datetime_local),
        match_day: selectedMatchForm.match_day,
        home_goals: parseGoalsInput(selectedMatchForm.home_goals),
        away_goals: parseGoalsInput(selectedMatchForm.away_goals),
        can_have_penalties: selectedMatchForm.can_have_penalties,
        penalties: selectedMatchForm.can_have_penalties ? selectedMatchForm.penalties : null,
      };

      await updateMatch(payload);
      await refreshMatchData();
      closeEditModal();
      showToast('Match updated successfully.');
    } catch (e: any) {
      setErrorMessage(e?.message || 'Could not update match.');
    }
  };

  const handleDeleteMatch = async () => {
    if (!selectedMatchForm) {
      return;
    }

    try {
      await deleteMatch(selectedMatchForm.match_id);
      await refreshMatchData();
      closeEditModal();
      showToast('Match deleted successfully.');
    } catch {
      setErrorMessage('Could not delete match.');
    }
  };

  const handleCreateMatch = async () => {
    if (
      !newMatchForm.home.trim() ||
      !newMatchForm.away.trim() ||
      !newMatchForm.match_datetime_local ||
      newMatchForm.match_day === ''
    ) {
      setErrorMessage('Please fill all required fields.');
      return;
    }

    if (!Number.isInteger(newMatchForm.match_day) || newMatchForm.match_day < 1) {
      setErrorMessage('Match day must be a positive whole number.');
      return;
    }

    try {
      await createMatch({
        home: newMatchForm.home.trim(),
        away: newMatchForm.away.trim(),
        match_datetime_utc: toUTCDateTimeFromLocalInput(newMatchForm.match_datetime_local),
        match_day: newMatchForm.match_day,
        can_have_penalties: newMatchForm.can_have_penalties,
      });
      await refreshMatchData();
      closeCreateModal();
      showToast('Match created successfully.');
    } catch {
      setErrorMessage('Could not create match.');
    }
  };

  if (isAllMatchDaysLoading || isPredictionConfigLoading || isMatchesByDayLoading) {
    return <Loading />;
  }

  if (isAllMatchDaysError || isPredictionConfigError || isMatchesByDayError) {
    return <ErrorComponent />;
  }

  const formatPenalties = (match: MatchWithId): string => {
    if (!match.can_have_penalties) return 'N/A';
    if (match.penalties === null) return '?';
    return match.penalties ? 'Yes' : 'No';
  };

  const formatScore = (match: MatchWithId): string => {
    const home = match.home_goals ?? '-';
    const away = match.away_goals ?? '-';
    return `${home} - ${away}`;
  };

  return (
    <div className={styles.container}>
      {/* Cutoff config */}
      {!isCutoffEditing ? (
        <div className={styles.cutoffCard}>
          <span className={styles.cutoffLabel}>Prediction cutoff</span>
          <span className={styles.cutoffValue}>
            {predictionConfig?.prediction_cutoff_hours_before !== undefined
              ? `${predictionConfig.prediction_cutoff_hours_before}h before kickoff`
              : '--'}
          </span>
          <button className={styles.cutoffEditLink} onClick={() => setIsCutoffEditing(true)}>
            Edit
          </button>
        </div>
      ) : (
        <div className={styles.cutoffEditRow}>
          <button
            className={styles.cutoffCancelButton}
            onClick={() => {
              setIsCutoffEditing(false);
              setPredictionCutoffError('');
            }}
          >
            Cancel
          </button>
          <input
            className={styles.cutoffInput}
            type="number"
            min="0"
            step="1"
            value={predictionCutoffHours}
            onChange={(e) => {
              setPredictionCutoffHours(Number(e.target.value));
              setPredictionCutoffError('');
            }}
          />
          <button className={styles.cutoffSaveButton} onClick={handleUpdatePredictionCutoff}>
            Save
          </button>
        </div>
      )}
      {predictionCutoffError && <p className={styles.errorText}>{predictionCutoffError}</p>}

      {/* Filters row */}
      <div className={styles.filtersRow}>
        <input
          className={styles.searchInput}
          type="text"
          placeholder="Search matches..."
          value={searchInput}
          onChange={(e) => setSearchInput(e.target.value)}
        />
        <select
          className={styles.matchDaySelect}
          value={selectedMatchDay ?? ''}
          disabled={availableMatchDays.length === 0}
          onChange={(e) => {
            const nextValue = e.target.value;
            setSelectedMatchDay(nextValue === '' ? null : Number(nextValue));
          }}
        >
          {availableMatchDays.length === 0 && <option value="">No days</option>}
          {availableMatchDays.map((matchDay) => (
            <option key={matchDay} value={matchDay}>
              Day {matchDay}
            </option>
          ))}
        </select>
        <button
          className={styles.createMatchButton}
          onClick={() => {
            setErrorMessage('');
            setIsCreateModalOpen(true);
          }}
        >
          + Match
        </button>
      </div>

      {regexValidation.error && <p className={styles.errorText}>{regexValidation.error}</p>}

      {/* Match cards */}
      <div className={styles.matchList}>
        {filteredMatches.map((match) => (
          <div key={match.match_id} className={styles.matchCard}>
            <div className={styles.matchTeams}>
              <span className={styles.homeTeam}>{match.home}</span>
              <span className={styles.awayTeam}>{match.away}</span>
            </div>
            <div className={styles.matchCenter}>
              <span className={styles.matchDate}>
                {`${toLocalDateFromUTC(match.match_datetime_utc)} ${toLocalTimeFromUTC(
                  match.match_datetime_utc
                )}`}
              </span>
              <span className={styles.matchDay}>Day {match.match_day}</span>
            </div>
            <div className={styles.matchRight}>
              <div className={styles.matchStat}>
                <span className={styles.matchStatLabel}>Score</span>
                <span
                  className={
                    match.home_goals !== null ? styles.matchStatValue : styles.matchStatValueEmpty
                  }
                >
                  {formatScore(match)}
                </span>
              </div>
              <button className={styles.editLink} onClick={() => handleOpenEditModal(match)}>
                Edit
              </button>
              <div className={styles.matchStat}>
                <span className={styles.matchStatLabel}>Pens</span>
                <span
                  className={
                    match.can_have_penalties && match.penalties !== null
                      ? styles.matchStatValue
                      : styles.matchStatValueEmpty
                  }
                >
                  {formatPenalties(match)}
                </span>
              </div>
            </div>
          </div>
        ))}
      </div>

      {filteredMatches.length === 0 && regexValidation.isValid && (
        <p className={styles.empty}>No matches found.</p>
      )}

      {message && <div className={styles.toast}>{message}</div>}

      {/* Edit modal */}
      {isEditModalOpen && selectedMatchForm && (
        <div className={styles.modalBackdrop}>
          <div className={styles.modal}>
            <h3 className={styles.modalTitle}>Edit Match</h3>
            <div className={styles.formGroup}>
              <div>
                <label className={styles.fieldLabel}>Home</label>
                <TeamSearchDropdown
                  teams={teams || []}
                  value={selectedMatchForm.home}
                  onChange={(name) =>
                    setSelectedMatchForm((prev) => (prev ? { ...prev, home: name } : null))
                  }
                  placeholder="Home"
                />
              </div>
              <div>
                <label className={styles.fieldLabel}>Away</label>
                <TeamSearchDropdown
                  teams={teams || []}
                  value={selectedMatchForm.away}
                  onChange={(name) =>
                    setSelectedMatchForm((prev) => (prev ? { ...prev, away: name } : null))
                  }
                  placeholder="Away"
                />
              </div>
              <div>
                <label className={styles.fieldLabel}>Date & Time</label>
                <input
                  className={styles.input}
                  type="datetime-local"
                  value={selectedMatchForm.match_datetime_local}
                  onChange={(e) =>
                    setSelectedMatchForm((prev) =>
                      prev ? { ...prev, match_datetime_local: e.target.value } : null
                    )
                  }
                />
              </div>
              <div>
                <label className={styles.fieldLabel}>Match Day</label>
                <input
                  className={styles.input}
                  type="number"
                  min={-1}
                  placeholder="Match day"
                  value={selectedMatchForm.match_day}
                  onChange={(e) =>
                    setSelectedMatchForm((prev) =>
                      prev ? { ...prev, match_day: Number(e.target.value) } : null
                    )
                  }
                />
              </div>
              <div>
                <label className={styles.fieldLabel}>Home Goals</label>
                <input
                  className={styles.input}
                  type="number"
                  min={0}
                  onKeyDown={preventNonIntegerInput}
                  placeholder="Home goals"
                  value={selectedMatchForm.home_goals}
                  onChange={(e) =>
                    setSelectedMatchForm((prev) =>
                      prev ? { ...prev, home_goals: e.target.value } : null
                    )
                  }
                />
              </div>
              <div>
                <label className={styles.fieldLabel}>Away Goals</label>
                <input
                  className={styles.input}
                  type="number"
                  min={0}
                  onKeyDown={preventNonIntegerInput}
                  placeholder="Away goals"
                  value={selectedMatchForm.away_goals}
                  onChange={(e) =>
                    setSelectedMatchForm((prev) =>
                      prev ? { ...prev, away_goals: e.target.value } : null
                    )
                  }
                />
              </div>
              {selectedMatchForm.can_have_penalties && (
                <div>
                  <label className={styles.fieldLabel}>Penalties occurred</label>
                  <div className={styles.penaltyToggleGroup}>
                    <label className={styles.penaltyToggleLabel}>
                      <input
                        type="checkbox"
                        checked={selectedMatchForm.penalties === true}
                        onChange={() =>
                          setSelectedMatchForm((prev) =>
                            prev ? { ...prev, penalties: prev.penalties === true ? null : true } : null
                          )
                        }
                      />
                      Yes
                    </label>
                    <label className={styles.penaltyToggleLabel}>
                      <input
                        type="checkbox"
                        checked={selectedMatchForm.penalties === false}
                        onChange={() =>
                          setSelectedMatchForm((prev) =>
                            prev ? { ...prev, penalties: prev.penalties === false ? null : false } : null
                          )
                        }
                      />
                      No
                    </label>
                  </div>
                </div>
              )}
            </div>

            {errorMessage && <p className={styles.errorText}>{errorMessage}</p>}

            <div className={styles.modalActions}>
              <button className={styles.primaryButton} onClick={handleUpdateMatch}>
                Save
              </button>
              <button className={styles.deleteButton} onClick={handleDeleteMatch}>
                Delete
              </button>
              <button className={styles.cancelButton} onClick={closeEditModal}>
                Cancel
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Create modal */}
      {isCreateModalOpen && (
        <div className={styles.modalBackdrop}>
          <div className={styles.modal}>
            <h3 className={styles.modalTitle}>Create Match</h3>
            <div className={styles.formGroup}>
              <div>
                <label className={styles.fieldLabel}>Home</label>
                <TeamSearchDropdown
                  teams={teams || []}
                  value={newMatchForm.home}
                  onChange={(name) => setNewMatchForm((prev) => ({ ...prev, home: name }))}
                  placeholder="Home"
                />
              </div>
              <div>
                <label className={styles.fieldLabel}>Away</label>
                <TeamSearchDropdown
                  teams={teams || []}
                  value={newMatchForm.away}
                  onChange={(name) => setNewMatchForm((prev) => ({ ...prev, away: name }))}
                  placeholder="Away"
                />
              </div>
              <div>
                <label className={styles.fieldLabel}>Date & Time</label>
                <input
                  className={styles.input}
                  type="datetime-local"
                  value={newMatchForm.match_datetime_local}
                  onChange={(e) =>
                    setNewMatchForm((prev) => ({
                      ...prev,
                      match_datetime_local: e.target.value,
                    }))
                  }
                />
              </div>
              <div>
                <label className={styles.fieldLabel}>Match Day</label>
                <input
                  className={styles.input}
                  type="number"
                  min={1}
                  placeholder="Match day"
                  value={newMatchForm.match_day}
                  onChange={(e) =>
                    setNewMatchForm((prev) => ({
                      ...prev,
                      match_day: e.target.value === '' ? '' : Number(e.target.value),
                    }))
                  }
                />
              </div>
              <label className={styles.checkboxLabel}>
                <input
                  type="checkbox"
                  checked={newMatchForm.can_have_penalties}
                  onChange={(e) =>
                    setNewMatchForm((prev) => ({ ...prev, can_have_penalties: e.target.checked }))
                  }
                />
                Can have penalties
              </label>
            </div>

            {errorMessage && <p className={styles.errorText}>{errorMessage}</p>}

            <div className={styles.modalActions}>
              <button className={styles.primaryButton} onClick={handleCreateMatch}>
                Create
              </button>
              <button className={styles.cancelButton} onClick={closeCreateModal}>
                Cancel
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

export default MatchAdmin;
