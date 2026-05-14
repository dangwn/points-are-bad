import React, { useEffect, useMemo, useRef, useState } from 'react';
import { useQuery, useQueryClient } from 'react-query';

import Loading from '../shared/Loading';
import ErrorComponent from '../shared/Error';
import {
  createTeam,
  deleteTeam,
  getAllTeams,
  updateTeam,
  uploadTeamsCSV,
} from '@/lib/adminRequests';
import { QUERY_OPTIONS } from '@/lib/constants';
import styles from '@/styles/admin/TeamAdmin.module.css';
import type { Team, NewTeam } from '@/types/team';

interface TeamAdminProps {}

type TeamEditForm = {
  team_id: string;
  team_name: string;
  atk_strength: string;
  def_strength: string;
};

type NewTeamForm = {
  team_name: string;
  atk_strength: string;
  def_strength: string;
};

const buildEditForm = (team: Team): TeamEditForm => {
  return {
    team_id: team.team_id,
    team_name: team.team_name,
    atk_strength: String(team.atk_strength),
    def_strength: String(team.def_strength),
  };
};

const TeamAdmin: React.FC<TeamAdminProps> = ({}) => {
  const queryClient = useQueryClient();
  const [searchInput, setSearchInput] = useState<string>('');
  const [searchRegex, setSearchRegex] = useState<string>('');
  const [isEditModalOpen, setIsEditModalOpen] = useState<boolean>(false);
  const [isCreateModalOpen, setIsCreateModalOpen] = useState<boolean>(false);
  const [selectedTeamForm, setSelectedTeamForm] = useState<TeamEditForm | null>(null);
  const [newTeamForm, setNewTeamForm] = useState<NewTeamForm>({
    team_name: '',
    atk_strength: '',
    def_strength: '',
  });
  const [message, setMessage] = useState<string>('');
  const [errorMessage, setErrorMessage] = useState<string>('');
  const [isUploading, setIsUploading] = useState<boolean>(false);
  const fileInputRef = useRef<HTMLInputElement>(null);

  const {
    data: teams,
    isLoading,
    isError,
  } = useQuery<Team[]>('adminTeams', getAllTeams, QUERY_OPTIONS);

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
        setSelectedTeamForm(null);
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

  const filteredTeams = useMemo(() => {
    if (!teams) {
      return [];
    }

    if (!regexValidation.isValid || searchRegex === '') {
      return teams;
    }

    const regex = new RegExp(searchRegex, 'i');
    return teams.filter((team) => regex.test(team.team_name));
  }, [teams, regexValidation.isValid, searchRegex]);

  const closeEditModal = () => {
    setIsEditModalOpen(false);
    setSelectedTeamForm(null);
    setErrorMessage('');
  };

  const closeCreateModal = () => {
    setIsCreateModalOpen(false);
    setNewTeamForm({
      team_name: '',
      atk_strength: '',
      def_strength: '',
    });
    setErrorMessage('');
  };

  const showToast = (newMessage: string) => {
    setMessage(newMessage);
    setTimeout(() => setMessage(''), 3500);
  };

  const handleOpenEditModal = (team: Team) => {
    setSelectedTeamForm(buildEditForm(team));
    setErrorMessage('');
    setIsEditModalOpen(true);
  };

  const handleUpdateTeam = async () => {
    if (!selectedTeamForm) {
      return;
    }

    if (!selectedTeamForm.team_name.trim()) {
      setErrorMessage('Please fill all required fields.');
      return;
    }

    const atkStrength = Number(selectedTeamForm.atk_strength);
    const defStrength = Number(selectedTeamForm.def_strength);

    if (isNaN(atkStrength) || atkStrength < 0) {
      setErrorMessage('ATK strength must be a number >= 0.');
      return;
    }

    if (isNaN(defStrength) || defStrength < 0) {
      setErrorMessage('DEF strength must be a number >= 0.');
      return;
    }

    try {
      const payload: Team = {
        team_id: selectedTeamForm.team_id,
        team_name: selectedTeamForm.team_name.trim(),
        atk_strength: atkStrength,
        def_strength: defStrength,
      };

      await updateTeam(payload);
      await queryClient.invalidateQueries('adminTeams');
      closeEditModal();
      showToast('Team updated successfully.');
    } catch (e: any) {
      setErrorMessage(e?.message || 'Could not update team.');
    }
  };

  const handleDeleteTeam = async () => {
    if (!selectedTeamForm) {
      return;
    }

    try {
      await deleteTeam(selectedTeamForm.team_id);
      await queryClient.invalidateQueries('adminTeams');
      closeEditModal();
      showToast('Team deleted successfully.');
    } catch {
      setErrorMessage('Could not delete team.');
    }
  };

  const handleFileUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) {
      return;
    }

    setIsUploading(true);
    try {
      const result = await uploadTeamsCSV(file);
      await queryClient.invalidateQueries('adminTeams');
      showToast(`Uploaded: ${result.upserted} teams processed, ${result.skipped} skipped`);
    } catch {
      showToast('Failed to upload CSV');
    } finally {
      setIsUploading(false);
      if (fileInputRef.current) {
        fileInputRef.current.value = '';
      }
    }
  };

  const handleCreateTeam = async () => {
    if (!newTeamForm.team_name.trim()) {
      setErrorMessage('Please fill all required fields.');
      return;
    }

    const atkStrength = Number(newTeamForm.atk_strength);
    const defStrength = Number(newTeamForm.def_strength);

    if (isNaN(atkStrength) || atkStrength < 0) {
      setErrorMessage('ATK strength must be a number >= 0.');
      return;
    }

    if (isNaN(defStrength) || defStrength < 0) {
      setErrorMessage('DEF strength must be a number >= 0.');
      return;
    }

    try {
      const payload: NewTeam = {
        team_name: newTeamForm.team_name.trim(),
        atk_strength: atkStrength,
        def_strength: defStrength,
      };

      await createTeam(payload);
      await queryClient.invalidateQueries('adminTeams');
      closeCreateModal();
      showToast('Team created successfully.');
    } catch {
      setErrorMessage('Could not create team.');
    }
  };

  if (isLoading) {
    return <Loading />;
  }

  if (isError) {
    return <ErrorComponent />;
  }

  return (
    <div className={styles.container}>
      {/* Actions row */}
      <div className={styles.actionsRow}>
        <input
          className={styles.searchInput}
          type="text"
          placeholder="Search teams..."
          value={searchInput}
          onChange={(e) => setSearchInput(e.target.value)}
        />
        <button
          className={styles.createButton}
          onClick={() => {
            setErrorMessage('');
            setIsCreateModalOpen(true);
          }}
        >
          + Create
        </button>
        <button
          className={styles.uploadButton}
          disabled={isUploading}
          onClick={() => fileInputRef.current?.click()}
        >
          {isUploading ? 'Uploading...' : 'Upload CSV'}
        </button>
        <input
          ref={fileInputRef}
          type="file"
          accept=".csv"
          style={{ display: 'none' }}
          onChange={handleFileUpload}
        />
      </div>

      {regexValidation.error && <p className={styles.errorText}>{regexValidation.error}</p>}

      {/* Team cards */}
      <div className={styles.teamList}>
        {filteredTeams.map((team) => (
          <div key={team.team_id} className={styles.teamCard}>
            <div className={styles.teamInfo}>
              <span className={styles.teamName}>{team.team_name}</span>
              <span className={styles.teamStats}>
                ATK {team.atk_strength.toFixed(2)} / DEF {team.def_strength.toFixed(2)}
              </span>
            </div>
            <button className={styles.editLink} onClick={() => handleOpenEditModal(team)}>
              Edit
            </button>
          </div>
        ))}
      </div>

      {filteredTeams.length === 0 && regexValidation.isValid && (
        <p className={styles.empty}>No teams found.</p>
      )}

      {message && <div className={styles.toast}>{message}</div>}

      {/* Edit modal */}
      {isEditModalOpen && selectedTeamForm && (
        <div className={styles.modalBackdrop}>
          <div className={styles.modal}>
            <h3 className={styles.modalTitle}>Edit Team</h3>
            <div className={styles.formGroup}>
              <div>
                <label className={styles.fieldLabel}>Team Name</label>
                <input
                  className={styles.input}
                  type="text"
                  placeholder="Team name"
                  value={selectedTeamForm.team_name}
                  onChange={(e) =>
                    setSelectedTeamForm((prev) =>
                      prev ? { ...prev, team_name: e.target.value } : null
                    )
                  }
                />
              </div>
              <div>
                <label className={styles.fieldLabel}>ATK Strength</label>
                <input
                  className={styles.input}
                  type="number"
                  min={0}
                  step={0.01}
                  placeholder="ATK strength"
                  value={selectedTeamForm.atk_strength}
                  onChange={(e) =>
                    setSelectedTeamForm((prev) =>
                      prev ? { ...prev, atk_strength: e.target.value } : null
                    )
                  }
                />
              </div>
              <div>
                <label className={styles.fieldLabel}>DEF Strength</label>
                <input
                  className={styles.input}
                  type="number"
                  min={0}
                  step={0.01}
                  placeholder="DEF strength"
                  value={selectedTeamForm.def_strength}
                  onChange={(e) =>
                    setSelectedTeamForm((prev) =>
                      prev ? { ...prev, def_strength: e.target.value } : null
                    )
                  }
                />
              </div>
            </div>

            {errorMessage && <p className={styles.errorText}>{errorMessage}</p>}

            <div className={styles.modalActions}>
              <button className={styles.primaryButton} onClick={handleUpdateTeam}>
                Save
              </button>
              <button className={styles.deleteButton} onClick={handleDeleteTeam}>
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
            <h3 className={styles.modalTitle}>Create Team</h3>
            <div className={styles.formGroup}>
              <div>
                <label className={styles.fieldLabel}>Team Name</label>
                <input
                  className={styles.input}
                  type="text"
                  placeholder="Team name"
                  value={newTeamForm.team_name}
                  onChange={(e) =>
                    setNewTeamForm((prev) => ({ ...prev, team_name: e.target.value }))
                  }
                />
              </div>
              <div>
                <label className={styles.fieldLabel}>ATK Strength</label>
                <input
                  className={styles.input}
                  type="number"
                  min={0}
                  step={0.01}
                  placeholder="ATK strength"
                  value={newTeamForm.atk_strength}
                  onChange={(e) =>
                    setNewTeamForm((prev) => ({ ...prev, atk_strength: e.target.value }))
                  }
                />
              </div>
              <div>
                <label className={styles.fieldLabel}>DEF Strength</label>
                <input
                  className={styles.input}
                  type="number"
                  min={0}
                  step={0.01}
                  placeholder="DEF strength"
                  value={newTeamForm.def_strength}
                  onChange={(e) =>
                    setNewTeamForm((prev) => ({ ...prev, def_strength: e.target.value }))
                  }
                />
              </div>
            </div>

            {errorMessage && <p className={styles.errorText}>{errorMessage}</p>}

            <div className={styles.modalActions}>
              <button className={styles.primaryButton} onClick={handleCreateTeam}>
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

export default TeamAdmin;
