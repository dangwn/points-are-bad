import React, { useCallback, useEffect, useState } from 'react';

import { createWhatsAppPairCode, getWhatsAppAuthStatus, resetWhatsAppAuth } from '@/lib/adminRequests';
import styles from '@/styles/admin/WhatsAppAuthAdmin.module.css';

const WhatsAppAuthAdmin: React.FC = () => {
  const [whatsAppAuthenticated, setWhatsAppAuthenticated] = useState<boolean>(false);
  const [linkPhoneNumber, setLinkPhoneNumber] = useState<string>('');
  const [pairCode, setPairCode] = useState<string>('');
  const [diagnosticMessage, setDiagnosticMessage] = useState<string>('');
  const [pairCodeExpiresAtMs, setPairCodeExpiresAtMs] = useState<number>(0);
  const [secondsRemaining, setSecondsRemaining] = useState<number>(0);
  const [isGeneratingPairCode, setIsGeneratingPairCode] = useState<boolean>(false);
  const [isResetting, setIsResetting] = useState<boolean>(false);

  const fetchWhatsAppStatus = useCallback(async () => {
    try {
      setDiagnosticMessage('Checking WhatsApp authentication status...');
      const status = await getWhatsAppAuthStatus();
      setWhatsAppAuthenticated(status.authenticated);
      if (status.authenticated) {
        setPairCode('');
        setPairCodeExpiresAtMs(0);
        setSecondsRemaining(0);
        setDiagnosticMessage('Status check complete: authenticated. Pairing is complete.');
      } else {
        setDiagnosticMessage('Status check complete: not authenticated. Generate a link code to continue.');
      }
    } catch (err: any) {
      setWhatsAppAuthenticated(false);
      setDiagnosticMessage(`Status check failed: ${err?.message || 'unknown error'}`);
    }
  }, []);

  useEffect(() => {
    fetchWhatsAppStatus();
  }, [fetchWhatsAppStatus]);

  useEffect(() => {
    if (whatsAppAuthenticated) {
      return;
    }

    const interval = setInterval(async () => {
      await fetchWhatsAppStatus();
    }, 15000);

    return () => clearInterval(interval);
  }, [whatsAppAuthenticated, fetchWhatsAppStatus]);

  const handleGeneratePairCode = useCallback(async () => {
    if (isGeneratingPairCode) {
      return;
    }
    const normalized = linkPhoneNumber.replace(/\D/g, '');
    if (!normalized) {
      setDiagnosticMessage('Please enter an international phone number (digits only is fine).');
      return;
    }

    setIsGeneratingPairCode(true);
    setDiagnosticMessage('Requesting pair code from /admin/whatsapp/pair-code...');
    try {
      const pairPayload = await createWhatsAppPairCode(normalized);
      setPairCode(pairPayload.pair_code);
      const now = Date.now();
      setPairCodeExpiresAtMs(now + (pairPayload.expires_in_seconds * 1000));
      setSecondsRemaining(pairPayload.expires_in_seconds);
      setDiagnosticMessage('Pair code created. On your phone: WhatsApp > Linked Devices > Link with phone number, then enter this code.');
    } catch (err: any) {
      setPairCode('');
      setPairCodeExpiresAtMs(0);
      setSecondsRemaining(0);
      setDiagnosticMessage(`Pair code request failed: ${err?.message || 'unknown error'}`);
    } finally {
      setIsGeneratingPairCode(false);
    }
  }, [isGeneratingPairCode, linkPhoneNumber]);

  const handleResetWhatsAppAuth = useCallback(async () => {
    if (isResetting) {
      return;
    }

    setIsResetting(true);
    setDiagnosticMessage('Resetting WhatsApp auth state on server...');

    try {
      await resetWhatsAppAuth();
      setPairCode('');
      setPairCodeExpiresAtMs(0);
      setSecondsRemaining(0);
      setWhatsAppAuthenticated(false);
      setDiagnosticMessage('WhatsApp auth reset. Generate a new link code to re-authenticate.');
      await fetchWhatsAppStatus();
    } catch (err: any) {
      setDiagnosticMessage(`Reset failed: ${err?.message || 'unknown error'}`);
    } finally {
      setIsResetting(false);
    }
  }, [fetchWhatsAppStatus, isResetting]);

  useEffect(() => {
    if (!pairCode || !pairCodeExpiresAtMs || whatsAppAuthenticated) {
      return;
    }

    const interval = setInterval(() => {
      const remaining = Math.max(0, Math.ceil((pairCodeExpiresAtMs - Date.now()) / 1000));
      setSecondsRemaining(remaining);

      if (remaining === 0) {
        setDiagnosticMessage('Pair code has expired. Generate a new code.');
      }
    }, 1000);

    return () => clearInterval(interval);
  }, [pairCode, pairCodeExpiresAtMs, whatsAppAuthenticated]);

  return (
    <div className={styles.container}>
      <h2 className={styles.title}>WhatsApp Authentication</h2>
      <p className={styles.text}>
        Status: {whatsAppAuthenticated ? 'Authenticated' : 'Not authenticated'}
      </p>
      <button className={styles.button} onClick={handleResetWhatsAppAuth} disabled={isResetting}>
        {isResetting ? 'Resetting...' : 'Reset WhatsApp Auth'}
      </button>
      {!whatsAppAuthenticated && (
        <div className={styles.controls}>
          <input
            className={styles.input}
            type='text'
            value={linkPhoneNumber}
            onChange={(event) => setLinkPhoneNumber(event.target.value)}
            placeholder='Phone number (e.g. 61412345678)'
            autoComplete='tel'
          />
          <button className={styles.button} onClick={handleGeneratePairCode} disabled={isGeneratingPairCode}>
            {isGeneratingPairCode ? 'Generating...' : 'Generate Link Code'}
          </button>
        </div>
      )}
      {!whatsAppAuthenticated && !!pairCode && (
        <div className={styles.codePanel}>
          <p className={styles.codeLabel}>Link Code</p>
          <p className={styles.codeValue}>{pairCode}</p>
          <p className={styles.countdown}>
            {secondsRemaining > 0 ? `Code expires in ${secondsRemaining}s` : 'Code expired'}
          </p>
          <p className={styles.text}>On your phone: WhatsApp {'>'} Linked Devices {'>'} Link with phone number, then enter the code above.</p>
        </div>
      )}
      {!!diagnosticMessage && <p className={styles.diagnostic}>{diagnosticMessage}</p>}
    </div>
  );
};

export default WhatsAppAuthAdmin;
