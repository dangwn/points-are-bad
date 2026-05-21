import React, { useCallback, useEffect, useMemo, useState } from 'react';

import { getPredictStatus, refreshPredictor, requestPrediction } from '@/lib/predictRequests';
import styles from '@/styles/admin/PredictAdmin.module.css';
import type { PredictResponse, PredictStatus } from '@/types/predict';

const formatTimestamp = (value: string | null): string => {
  if (!value) {
    return 'N/A';
  }

  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return 'N/A';
  }
  return date.toLocaleString();
};

const getErrorMessage = (error: unknown, fallback: string): string => {
  if (error instanceof Error && error.message.trim() !== '') {
    return error.message;
  }
  return fallback;
};

const PredictAdmin: React.FC = () => {
  const [status, setStatus] = useState<PredictStatus | null>(null);
  const [isStatusLoading, setIsStatusLoading] = useState<boolean>(true);
  const [statusError, setStatusError] = useState<string>('');

  const [isRefreshing, setIsRefreshing] = useState<boolean>(false);
  const [refreshMessage, setRefreshMessage] = useState<string>('');

  const [homeTeam, setHomeTeam] = useState<string>('');
  const [awayTeam, setAwayTeam] = useState<string>('');
  const [nSimsInput, setNSimsInput] = useState<string>('100');
  const [useBestEv, setUseBestEv] = useState<boolean>(false);

  const [isPredicting, setIsPredicting] = useState<boolean>(false);
  const [predictionError, setPredictionError] = useState<string>('');
  const [prediction, setPrediction] = useState<PredictResponse | null>(null);

  const hasEnoughTeams = (status?.team_names.length || 0) >= 2;

  const applyDefaultTeams = useCallback((nextStatus: PredictStatus) => {
    const [firstTeam, secondTeam] = nextStatus.team_names;

    setHomeTeam((current) => {
      if (nextStatus.team_names.includes(current)) {
        return current;
      }
      return firstTeam || '';
    });

    setAwayTeam((current) => {
      if (nextStatus.team_names.includes(current) && current !== firstTeam) {
        return current;
      }
      return secondTeam || firstTeam || '';
    });
  }, []);

  const loadStatus = useCallback(async () => {
    setIsStatusLoading(true);
    setStatusError('');

    try {
      const nextStatus = await getPredictStatus();
      setStatus(nextStatus);
      applyDefaultTeams(nextStatus);
    } catch (error: unknown) {
      setStatusError(getErrorMessage(error, 'Could not load predictor status.'));
    } finally {
      setIsStatusLoading(false);
    }
  }, [applyDefaultTeams]);

  useEffect(() => {
    void loadStatus();
  }, [loadStatus]);

  const statusReasonLabel = useMemo(() => {
    if (!status?.last_refresh_reason) {
      return 'N/A';
    }

    if (status.last_refresh_reason === 'startup') {
      return 'startup';
    }
    if (status.last_refresh_reason === 'manual') {
      return 'manual';
    }
    return 'poll';
  }, [status?.last_refresh_reason]);

  const handleRefresh = async () => {
    setIsRefreshing(true);
    setRefreshMessage('');
    setStatusError('');

    try {
      const nextStatus = await refreshPredictor();
      setStatus(nextStatus);
      applyDefaultTeams(nextStatus);
      setRefreshMessage('Predictor refreshed successfully.');
    } catch (error: unknown) {
      setStatusError(getErrorMessage(error, 'Could not refresh predictor.'));
    } finally {
      setIsRefreshing(false);
    }
  };

  const handlePredict = async () => {
    setPredictionError('');
    setPrediction(null);

    if (homeTeam.trim() === '' || awayTeam.trim() === '') {
      setPredictionError('Select both teams before predicting.');
      return;
    }

    if (homeTeam.toLowerCase() === awayTeam.toLowerCase()) {
      setPredictionError('Home and away teams must be different.');
      return;
    }

    const parsedNSims = Number(nSimsInput);
    if (!Number.isInteger(parsedNSims) || parsedNSims < 1) {
      setPredictionError('Simulation count must be a whole number >= 1.');
      return;
    }

    setIsPredicting(true);
    try {
      const result = await requestPrediction({
        home_team: homeTeam,
        away_team: awayTeam,
        n_sims: parsedNSims,
        use_best_ev: useBestEv,
      });
      setPrediction(result);
    } catch (error: unknown) {
      setPredictionError(getErrorMessage(error, 'Could not generate prediction.'));
    } finally {
      setIsPredicting(false);
    }
  };

  return (
    <div className={styles.container}>
      <section className={styles.panel}>
        <h2 className={styles.panelTitle}>Run Prediction</h2>

        <div className={styles.formRow}>
          <label className={styles.fieldLabel} htmlFor="predict-home-team">
            Home team
          </label>
          <select
            id="predict-home-team"
            className={styles.selectInput}
            value={homeTeam}
            onChange={(event) => setHomeTeam(event.target.value)}
            disabled={!hasEnoughTeams}
          >
            {(status?.team_names || []).map((teamName) => (
              <option key={`home-${teamName}`} value={teamName}>
                {teamName}
              </option>
            ))}
          </select>
        </div>

        <div className={styles.formRow}>
          <label className={styles.fieldLabel} htmlFor="predict-away-team">
            Away team
          </label>
          <select
            id="predict-away-team"
            className={styles.selectInput}
            value={awayTeam}
            onChange={(event) => setAwayTeam(event.target.value)}
            disabled={!hasEnoughTeams}
          >
            {(status?.team_names || []).map((teamName) => (
              <option key={`away-${teamName}`} value={teamName}>
                {teamName}
              </option>
            ))}
          </select>
        </div>

        <div className={styles.formRow}>
          <label className={styles.fieldLabel} htmlFor="predict-n-sims">
            Simulations
          </label>
          <input
            id="predict-n-sims"
            className={styles.textInput}
            type="number"
            min={1}
            step={1}
            value={nSimsInput}
            onChange={(event) => setNSimsInput(event.target.value)}
          />
        </div>

        <label className={styles.checkboxRow} htmlFor="predict-best-ev">
          <input
            id="predict-best-ev"
            type="checkbox"
            checked={useBestEv}
            onChange={(event) => setUseBestEv(event.target.checked)}
          />
          Use best EV mode
        </label>

        <button
          className={styles.primaryButton}
          onClick={handlePredict}
          disabled={isPredicting || !status?.ready || !hasEnoughTeams}
        >
          {isPredicting ? 'Predicting...' : 'Predict score'}
        </button>

        {predictionError && <p className={styles.error}>{predictionError}</p>}
        {prediction && (
          <p className={styles.result}>
            Predicted score: {prediction.home_team} {prediction.home_score} - {prediction.away_score}{' '}
            {prediction.away_team}
          </p>
        )}
      </section>

      <section className={styles.panel}>
        <h2 className={styles.panelTitle}>Predictor Status</h2>
        {isStatusLoading && <p className={styles.muted}>Loading status...</p>}
        {!isStatusLoading && status && (
          <div className={styles.statusGrid}>
            <div>
              <p className={styles.metaLabel}>Ready</p>
              <p className={styles.metaValue}>{status.ready ? 'Yes' : 'No'}</p>
            </div>
            <div>
              <p className={styles.metaLabel}>Team count</p>
              <p className={styles.metaValue}>{status.team_count}</p>
            </div>
            <div>
              <p className={styles.metaLabel}>Last checked</p>
              <p className={styles.metaValue}>{formatTimestamp(status.last_checked_at)}</p>
            </div>
            <div>
              <p className={styles.metaLabel}>Last refreshed</p>
              <p className={styles.metaValue}>{formatTimestamp(status.last_refreshed_at)}</p>
            </div>
            <div>
              <p className={styles.metaLabel}>Refresh source</p>
              <p className={styles.metaValue}>{statusReasonLabel}</p>
            </div>
            <div>
              <p className={styles.metaLabel}>Last error</p>
              <p className={styles.metaValue}>{status.last_error || 'None'}</p>
            </div>
          </div>
        )}

        <button
          className={styles.primaryButton}
          onClick={handleRefresh}
          disabled={isRefreshing || isStatusLoading}
        >
          {isRefreshing ? 'Refreshing...' : 'Refresh now'}
        </button>

        {refreshMessage && <p className={styles.success}>{refreshMessage}</p>}
        {statusError && <p className={styles.error}>{statusError}</p>}
      </section>
    </div>
  );
};

export default PredictAdmin;
