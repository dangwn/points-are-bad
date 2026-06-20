import React from 'react';

import { toLocalDateFromUTC, toLocalTimeFromUTC } from '@/lib/change';
import styles from '@/styles/PredictionsPage.module.css';
import type { MatchPredictionMatrix } from '@/types/predictions';

interface PredictionScoreMatrixModalProps {
  isOpen: boolean;
  onClose: () => void;
  matrix: MatchPredictionMatrix | null;
  isLoading: boolean;
  isError: boolean;
  userHomeGoals: number | null;
  userAwayGoals: number | null;
}

const MATRIX_MAX_GOALS = 10;
const MATRIX_NORMAL_MAX_GOALS = 5;

type MatrixViewMode = 'normal' | 'expanded';

const getCellKey = (homeGoals: number, awayGoals: number): string => `${homeGoals}:${awayGoals}`;

const PredictionScoreMatrixModal: React.FC<PredictionScoreMatrixModalProps> = ({
  isOpen,
  onClose,
  matrix,
  isLoading,
  isError,
  userHomeGoals,
  userAwayGoals,
}) => {
  const [selectedCellKey, setSelectedCellKey] = React.useState<string | null>(null);
  const [viewMode, setViewMode] = React.useState<MatrixViewMode>('normal');

  React.useEffect(() => {
    if (!isOpen) {
      setSelectedCellKey(null);
      setViewMode('normal');
    }
  }, [isOpen]);

  React.useEffect(() => {
    if (!isOpen) {
      return;
    }

    const onKeyDown = (event: KeyboardEvent): void => {
      if (event.key === 'Escape') {
        onClose();
      }
    };

    window.addEventListener('keydown', onKeyDown);
    return () => {
      window.removeEventListener('keydown', onKeyDown);
    };
  }, [isOpen, onClose]);

  const visibleMaxGoals = viewMode === 'normal' ? MATRIX_NORMAL_MAX_GOALS : MATRIX_MAX_GOALS;

  const selectedHomeGoals = selectedCellKey ? Number(selectedCellKey.split(':')[0]) : null;
  const selectedAwayGoals = selectedCellKey ? Number(selectedCellKey.split(':')[1]) : null;

  React.useEffect(() => {
    if (selectedCellKey === null) {
      return;
    }

    if (
      selectedHomeGoals !== null &&
      selectedAwayGoals !== null &&
      (selectedHomeGoals > visibleMaxGoals || selectedAwayGoals > visibleMaxGoals)
    ) {
      setSelectedCellKey(null);
    }
  }, [selectedAwayGoals, selectedCellKey, selectedHomeGoals, visibleMaxGoals]);

  if (!isOpen) {
    return null;
  }

  const matrixLookup = new Map<string, { prediction_count: number; prediction_percentage: number }>();
  let maxCellCount = 0;
  if (matrix) {
    matrix.matrix.forEach((cell) => {
      matrixLookup.set(getCellKey(cell.home_goals, cell.away_goals), {
        prediction_count: cell.prediction_count,
        prediction_percentage: cell.prediction_percentage,
      });
      if (cell.prediction_count > maxCellCount) {
        maxCellCount = cell.prediction_count;
      }
    });
  }

  const selectedCellData = selectedCellKey
    ? matrixLookup.get(selectedCellKey) ?? { prediction_count: 0, prediction_percentage: 0 }
    : null;

  let body: React.ReactNode = null;
  if (isLoading) {
    body = <p className={styles.matrixStateText}>Loading score consensus...</p>;
  } else if (isError) {
    body = <p className={styles.matrixStateText}>Could not load score consensus.</p>;
  } else if (!matrix || matrix.total_predictions === 0) {
    body = <p className={styles.matrixStateText}>No submitted score predictions yet.</p>;
  } else {
    body = (
      <>
        <p className={styles.matrixMetaText}>
          Based on {matrix.total_predictions} submitted predictions. Scores outside 0-10 are ignored in the grid.
        </p>
        <div className={styles.matrixModeSwitch} role="tablist" aria-label="Score matrix view mode">
          <button
            type="button"
            role="tab"
            aria-selected={viewMode === 'normal'}
            className={`${styles.matrixModeButton} ${viewMode === 'normal' ? styles.matrixModeButtonActive : ''}`}
            onClick={() => setViewMode('normal')}
          >
            Normal (0-5)
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={viewMode === 'expanded'}
            className={`${styles.matrixModeButton} ${viewMode === 'expanded' ? styles.matrixModeButtonActive : ''}`}
            onClick={() => setViewMode('expanded')}
          >
            Expanded (0-10)
          </button>
        </div>
        <div className={styles.matrixLegend}>
          <span className={styles.matrixLegendItem}><i className={`${styles.matrixLegendSwatch} ${styles.matrixGridHeat1}`} />Low</span>
          <span className={styles.matrixLegendItem}><i className={`${styles.matrixLegendSwatch} ${styles.matrixGridHeat2}`} />Medium</span>
          <span className={styles.matrixLegendItem}><i className={`${styles.matrixLegendSwatch} ${styles.matrixGridHeat3}`} />High</span>
        </div>
        <div className={styles.matrixAxesShell}>
          <div className={styles.matrixTopTeamAxis}>Away: {matrix.away}</div>
          <div className={styles.matrixBodyWithLeftAxis}>
            <div className={styles.matrixLeftTeamAxis}>Home: {matrix.home}</div>
            <div className={styles.matrixGridScroll}>
              <div
                className={`${styles.matrixGrid} ${
                  viewMode === 'normal' ? styles.matrixGridNormal : styles.matrixGridExpanded
                }`}
              >
                <div className={`${styles.matrixGridCell} ${styles.matrixGridCorner}`}>H\A</div>
                {Array.from({ length: visibleMaxGoals + 1 }, (_, awayGoals) => (
                  <div key={`away-${awayGoals}`} className={`${styles.matrixGridCell} ${styles.matrixGridAxis} ${styles.matrixGridTopAxis}`}>
                    {awayGoals}
                  </div>
                ))}

                {Array.from({ length: visibleMaxGoals + 1 }, (_, homeGoals) => (
                  <React.Fragment key={`row-${homeGoals}`}>
                    <div className={`${styles.matrixGridCell} ${styles.matrixGridAxis} ${styles.matrixGridLeftAxis}`}>{homeGoals}</div>
                    {Array.from({ length: visibleMaxGoals + 1 }, (_, awayGoals) => {
                      const cell = matrixLookup.get(getCellKey(homeGoals, awayGoals));
                      const predictionCount = cell?.prediction_count ?? 0;
                      const predictionPercentage = cell?.prediction_percentage ?? 0;
                      const cellKey = getCellKey(homeGoals, awayGoals);
                      const isUserPrediction =
                        userHomeGoals !== null &&
                        userAwayGoals !== null &&
                        homeGoals === userHomeGoals &&
                        awayGoals === userAwayGoals;
                      const heatLevel =
                        predictionCount === 0 || maxCellCount === 0
                          ? styles.matrixGridHeat0
                          : predictionCount / maxCellCount >= 0.75
                          ? styles.matrixGridHeat3
                          : predictionCount / maxCellCount >= 0.5
                          ? styles.matrixGridHeat2
                          : styles.matrixGridHeat1;

                      return (
                        <button
                          type="button"
                          key={`${homeGoals}-${awayGoals}`}
                          className={`${styles.matrixGridCell} ${styles.matrixGridDataCell} ${styles.matrixGridDataButton} ${heatLevel} ${selectedCellKey === cellKey ? styles.matrixGridCellSelected : ''} ${isUserPrediction ? styles.matrixGridUserPrediction : ''}`}
                          onClick={() => setSelectedCellKey(cellKey)}
                          aria-label={`Score ${homeGoals}-${awayGoals}: ${predictionCount} predictions, ${predictionPercentage.toFixed(1)} percent`}
                        >
                          <span className={styles.matrixGridPercentage}>{predictionPercentage.toFixed(1)}%</span>
                        </button>
                      );
                    })}
                  </React.Fragment>
                ))}
              </div>
            </div>
          </div>
        </div>
        {selectedCellData && selectedHomeGoals !== null && selectedAwayGoals !== null && (
          <div className={styles.matrixCellDetail}>
            <span className={styles.matrixCellDetailScore}>Score {selectedHomeGoals}-{selectedAwayGoals}</span>
            <span>{selectedCellData.prediction_count} predictions</span>
            <span>{selectedCellData.prediction_percentage.toFixed(1)}%</span>
          </div>
        )}
      </>
    );
  }

  return (
    <div className={styles.modalBackdrop} onClick={onClose}>
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="predictionMatrixTitle"
        className={styles.predictionMatrixModal}
        onClick={(event) => event.stopPropagation()}
      >
        <div className={styles.matrixModalHeader}>
          <h3 id="predictionMatrixTitle" className={styles.matrixModalTitle}>
            {matrix ? `${matrix.home} vs ${matrix.away}` : 'Prediction score consensus'}
          </h3>
          <button
            type="button"
            className={styles.matrixCloseButton}
            onClick={onClose}
            aria-label="Close score consensus modal"
          >
            x
          </button>
        </div>
        {matrix && (
          <p className={styles.matrixKickoffText}>
            Kickoff {toLocalDateFromUTC(matrix.match_datetime_utc)} {toLocalTimeFromUTC(matrix.match_datetime_utc)}
          </p>
        )}
        {body}
      </div>
    </div>
  );
};

export default PredictionScoreMatrixModal;
