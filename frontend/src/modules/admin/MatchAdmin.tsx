import React, { useEffect, useMemo, useState } from 'react';
import { useQuery } from 'react-query';

import Loading from '../shared/Loading';
import ErrorComponent from '../shared/Error';
import {
  createMatch,
  deleteMatch,
  getPredictionConfig,
  getFullMatches,
  updatePredictionCutoffTime,
  updateMatch,
} from '@/lib/adminRequests';
import {
  toLocalTimeFromUTC,
  toLocalTimeInputFromUTC,
  toLocalTimeOfDayFromUTC,
  toUTCTimeFromLocalInput,
} from '@/lib/change';
import { QUERY_OPTIONS } from '@/lib/constants';
import styles from '@/styles/admin/MatchAdmin.module.css';
import type { PredictionCutoffConfig } from '@/types/config';
import type { MatchWithId, MatchWithoutGoals } from '@/types/match';

interface MatchAdminProps {}

type MatchEditForm = {
  match_id: number;
  home: string;
  away: string;
  match_date: string;
  match_time_utc: string;
  match_day: number;
  home_goals: string;
  away_goals: string;
};

const buildEditForm = (match: MatchWithId): MatchEditForm => {
  return {
    match_id: match.match_id,
    home: match.home,
    away: match.away,
    match_date: match.match_date,
    match_time_utc: match.match_time_utc,
    match_day: match.match_day,
    home_goals:
      match.home_goals === null || Number.isNaN(match.home_goals) ? '' : String(match.home_goals),
    away_goals:
      match.away_goals === null || Number.isNaN(match.away_goals) ? '' : String(match.away_goals),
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
  const [searchInput, setSearchInput] = useState<string>('');
  const [searchRegex, setSearchRegex] = useState<string>('');
  const [isEditModalOpen, setIsEditModalOpen] = useState<boolean>(false);
  const [isCreateModalOpen, setIsCreateModalOpen] = useState<boolean>(false);
  const [selectedMatchForm, setSelectedMatchForm] = useState<MatchEditForm | null>(null);
  const [newMatchForm, setNewMatchForm] = useState<MatchWithoutGoals>({
    home: '',
    away: '',
    match_date: '',
    match_time_utc: '00:00',
    match_day: -1,
  });
  const [predictionCutoffTime, setPredictionCutoffTime] = useState<string>('00:00');
  const [predictionCutoffError, setPredictionCutoffError] = useState<string>('');
  const [message, setMessage] = useState<string>('');
  const [errorMessage, setErrorMessage] = useState<string>('');

  const { data, isLoading, isError } = useQuery(
    'allMatches',
    async () => getFullMatches(),
    QUERY_OPTIONS
  );

  const {
    data: predictionConfig,
    isLoading: isPredictionConfigLoading,
    isError: isPredictionConfigError,
  } = useQuery<PredictionCutoffConfig>('predictionConfig', getPredictionConfig, QUERY_OPTIONS);

  useEffect(() => {
    setMatches(data || []);
  }, [data]);

  useEffect(() => {
    if (predictionConfig?.prediction_cutoff_time_utc) {
      setPredictionCutoffTime(toLocalTimeInputFromUTC(predictionConfig.prediction_cutoff_time_utc));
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

  const filteredMatches = useMemo(() => {
    if (!regexValidation.isValid || searchRegex === '') {
      return matches;
    }

    const regex = new RegExp(searchRegex, 'i');
    return matches.filter((match) => {
      return (
        regex.test(match.home) ||
        regex.test(match.away) ||
        regex.test(match.match_date) ||
        regex.test(match.match_time_utc)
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
      match_date: '',
      match_time_utc: '00:00',
      match_day: -1,
    });
    setErrorMessage('');
  };

  const showToast = (newMessage: string) => {
    setMessage(newMessage);
    setTimeout(() => setMessage(''), 3500);
  };

  const handleUpdatePredictionCutoff = async () => {
    if (predictionCutoffTime.trim() === '') {
      setPredictionCutoffError('Please choose a cutoff time.');
      return;
    }

    const predictionCutoffTimeUTC = toUTCTimeFromLocalInput(predictionCutoffTime);

    try {
      const updatedConfig = await updatePredictionCutoffTime(predictionCutoffTimeUTC);
      setPredictionCutoffTime(toLocalTimeInputFromUTC(updatedConfig.prediction_cutoff_time_utc));
      setPredictionCutoffError('');
      showToast(
        `Prediction cutoff set to ${toLocalTimeOfDayFromUTC(
          updatedConfig.prediction_cutoff_time_utc
        )} (local time).`
      );
    } catch (e: any) {
      setPredictionCutoffError(e?.message || 'Could not update prediction cutoff time.');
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
      !selectedMatchForm.match_date ||
      !selectedMatchForm.match_time_utc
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
        match_date: selectedMatchForm.match_date,
        match_time_utc: selectedMatchForm.match_time_utc,
        match_day: selectedMatchForm.match_day,
        home_goals: parseGoalsInput(selectedMatchForm.home_goals),
        away_goals: parseGoalsInput(selectedMatchForm.away_goals),
      };

      const updatedMatch = await updateMatch(payload);
      setMatches((prev) =>
        prev.map((match) => (match.match_id === updatedMatch.match_id ? updatedMatch : match))
      );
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
      setMatches((prev) => prev.filter((match) => match.match_id !== selectedMatchForm.match_id));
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
      !newMatchForm.match_date ||
      !newMatchForm.match_time_utc
    ) {
      setErrorMessage('Please fill all required fields.');
      return;
    }

    if (
      !Number.isInteger(newMatchForm.match_day) ||
      newMatchForm.match_day < -1 ||
      newMatchForm.match_day == 0
    ) {
      setErrorMessage('Match day must be a positive integer (or -1)');
      return;
    }

    try {
      const createdMatch = await createMatch({
        home: newMatchForm.home.trim(),
        away: newMatchForm.away.trim(),
        match_date: newMatchForm.match_date,
        match_time_utc: newMatchForm.match_time_utc,
        match_day: newMatchForm.match_day,
      });
      setMatches((prev) => [createdMatch, ...prev]);
      closeCreateModal();
      showToast('Match created successfully.');
    } catch {
      setErrorMessage('Could not create match.');
    }
  };

  if (isLoading || isPredictionConfigLoading) {
    return <Loading />;
  }

  if (isError || isPredictionConfigError) {
    return <ErrorComponent />;
  }

  return (
    <div className={styles.container}>
      <div className={styles.cutoffPanel}>
        <h3 className={styles.cutoffTitle}>Prediction Cutoff (Local Time)</h3>
        <p className={styles.cutoffDescription}>This applies globally to all users and matches.</p>
        <div className={styles.cutoffControls}>
          <input
            className={styles.input}
            type="time"
            value={predictionCutoffTime}
            onChange={(e) => {
              setPredictionCutoffTime(e.target.value);
              setPredictionCutoffError('');
            }}
          />
          <button className={styles.button} onClick={handleUpdatePredictionCutoff}>
            Save Cutoff
          </button>
        </div>
        {predictionCutoffError && <p className={styles.errorText}>{predictionCutoffError}</p>}
      </div>

      <h2 className={styles.tableTitle}>Matches</h2>

      <div className={styles.actionsRow}>
        <input
          className={styles.searchInput}
          type="text"
          placeholder="Search matches by regex (home/away/date/time)"
          value={searchInput}
          onChange={(e) => setSearchInput(e.target.value)}
        />
        <button
          className={styles.button}
          onClick={() => {
            setErrorMessage('');
            setIsCreateModalOpen(true);
          }}
        >
          Create Match
        </button>
      </div>

      {regexValidation.error && <p className={styles.errorText}>{regexValidation.error}</p>}

      <div className={styles.tableWrapper}>
        <table className={styles.table}>
          <thead>
            <tr>
              <th className={styles.tableHead}>H</th>
              <th className={styles.tableHead}>HG</th>
              <th className={styles.tableHead}>AG</th>
              <th className={styles.tableHead}>A</th>
              <th className={styles.tableHead}>Day</th>
              <th className={styles.tableHead}>Date</th>
              <th className={styles.tableHead}>Time (Local)</th>
              <th className={styles.tableHead}>Action</th>
            </tr>
          </thead>
          <tbody>
            {filteredMatches.map((match) => (
              <tr key={match.match_id}>
                <td className={styles.tableElement}>{match.home}</td>
                <td className={styles.tableElement}>{match.home_goals ?? '-'}</td>
                <td className={styles.tableElement}>{match.away_goals ?? '-'}</td>
                <td className={styles.tableElement}>{match.away}</td>
                <td className={styles.tableElement}>{match.match_day}</td>
                <td className={styles.tableElement}>{match.match_date}</td>
                <td className={styles.tableElement}>
                  {toLocalTimeFromUTC(match.match_date, match.match_time_utc)}
                </td>
                <td className={styles.tableElement}>
                  <button className={styles.button} onClick={() => handleOpenEditModal(match)}>
                    Edit Match
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {filteredMatches.length === 0 && regexValidation.isValid && (
        <p className={styles.empty}>No matches found.</p>
      )}

      {message && <div className={styles.toast}>{message}</div>}

      {isEditModalOpen && selectedMatchForm && (
        <div className={styles.modalBackdrop}>
          <div className={styles.modal}>
            <h3 className={styles.modalTitle}>Edit Match</h3>
            <div className={styles.formGrid}>
              <input
                className={styles.input}
                type="text"
                placeholder="Home"
                value={selectedMatchForm.home}
                onChange={(e) =>
                  setSelectedMatchForm((prev) => (prev ? { ...prev, home: e.target.value } : null))
                }
              />
              <input
                className={styles.input}
                type="number"
                min={0}
                placeholder="Home goals"
                value={selectedMatchForm.home_goals}
                onChange={(e) =>
                  setSelectedMatchForm((prev) =>
                    prev ? { ...prev, home_goals: e.target.value } : null
                  )
                }
              />
              <input
                className={styles.input}
                type="date"
                value={selectedMatchForm.match_date}
                onChange={(e) =>
                  setSelectedMatchForm((prev) =>
                    prev ? { ...prev, match_date: e.target.value } : null
                  )
                }
              />
              <input
                className={styles.input}
                type="time"
                value={selectedMatchForm.match_time_utc}
                onChange={(e) =>
                  setSelectedMatchForm((prev) =>
                    prev ? { ...prev, match_time_utc: e.target.value } : null
                  )
                }
              />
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
              <input
                className={styles.input}
                type="number"
                min={0}
                placeholder="Away goals"
                value={selectedMatchForm.away_goals}
                onChange={(e) =>
                  setSelectedMatchForm((prev) =>
                    prev ? { ...prev, away_goals: e.target.value } : null
                  )
                }
              />
              <input
                className={styles.input}
                type="text"
                placeholder="Away"
                value={selectedMatchForm.away}
                onChange={(e) =>
                  setSelectedMatchForm((prev) => (prev ? { ...prev, away: e.target.value } : null))
                }
              />
            </div>

            {errorMessage && <p className={styles.errorText}>{errorMessage}</p>}

            <div className={styles.modalActions}>
              <button className={styles.button} onClick={handleUpdateMatch}>
                Save Changes
              </button>
              <button className={styles.button} onClick={handleDeleteMatch}>
                Delete Match
              </button>
              <button className={styles.button} onClick={closeEditModal}>
                Cancel
              </button>
            </div>
          </div>
        </div>
      )}

      {isCreateModalOpen && (
        <div className={styles.modalBackdrop}>
          <div className={styles.modal}>
            <h3 className={styles.modalTitle}>Create Match</h3>
            <div className={styles.formGrid}>
              <input
                className={styles.input}
                type="text"
                placeholder="Home"
                value={newMatchForm.home}
                onChange={(e) => setNewMatchForm((prev) => ({ ...prev, home: e.target.value }))}
              />
              <input
                className={styles.input}
                type="number"
                min={-1}
                placeholder="Match day"
                value={newMatchForm.match_day}
                onChange={(e) =>
                  setNewMatchForm((prev) => ({
                    ...prev,
                    match_day: Number(e.target.value),
                  }))
                }
              />
              <input
                className={styles.input}
                type="date"
                value={newMatchForm.match_date}
                onChange={(e) =>
                  setNewMatchForm((prev) => ({
                    ...prev,
                    match_date: e.target.value,
                  }))
                }
              />
              <input
                className={styles.input}
                type="time"
                value={newMatchForm.match_time_utc}
                onChange={(e) =>
                  setNewMatchForm((prev) => ({
                    ...prev,
                    match_time_utc: e.target.value,
                  }))
                }
              />
              <input
                className={styles.input}
                type="text"
                placeholder="Away"
                value={newMatchForm.away}
                onChange={(e) => setNewMatchForm((prev) => ({ ...prev, away: e.target.value }))}
              />
            </div>

            {errorMessage && <p className={styles.errorText}>{errorMessage}</p>}

            <div className={styles.modalActions}>
              <button className={styles.button} onClick={handleCreateMatch}>
                Create
              </button>
              <button className={styles.button} onClick={closeCreateModal}>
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
