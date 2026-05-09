import Image from 'next/image';
import React, { useCallback, useEffect, useState } from 'react';

import { getWhatsAppAuthStatus, getWhatsAppPairingQR } from '@/lib/adminRequests';
import styles from '@/styles/admin/WhatsAppAuthAdmin.module.css';

const WhatsAppAuthAdmin: React.FC = () => {
  const [whatsAppAuthenticated, setWhatsAppAuthenticated] = useState<boolean>(false);
  const [whatsAppQR, setWhatsAppQR] = useState<string>('');
  const [diagnosticMessage, setDiagnosticMessage] = useState<string>('');
  const [qrExpiresAtMs, setQrExpiresAtMs] = useState<number>(0);
  const [secondsRemaining, setSecondsRemaining] = useState<number>(0);
  const [isFetchingQR, setIsFetchingQR] = useState<boolean>(false);

  const fetchWhatsAppStatus = useCallback(async () => {
    try {
      setDiagnosticMessage('Checking WhatsApp authentication status...');
      const status = await getWhatsAppAuthStatus();
      setWhatsAppAuthenticated(status.authenticated);
      if (status.authenticated) {
        setWhatsAppQR('');
        setQrExpiresAtMs(0);
        setSecondsRemaining(0);
        setDiagnosticMessage('Status check complete: authenticated. QR is not required.');
      } else {
        setDiagnosticMessage('Status check complete: not authenticated.');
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

  const handleFetchWhatsAppQR = useCallback(async () => {
    if (isFetchingQR) {
      return;
    }
    setIsFetchingQR(true);
    setDiagnosticMessage('Requesting QR from /admin/whatsapp/qr...');
    try {
      const qrPayload = await getWhatsAppPairingQR();
      if (!qrPayload?.qr) {
        setWhatsAppQR('');
        setQrExpiresAtMs(0);
        setSecondsRemaining(0);
        setDiagnosticMessage('QR request returned no QR payload (likely 204 no-content or 409 already-authenticated).');
        await fetchWhatsAppStatus();
        return;
      }
      setWhatsAppQR(qrPayload.qr);
      const now = Date.now();
      setQrExpiresAtMs(now + (qrPayload.expires_in_seconds * 1000));
      setSecondsRemaining(qrPayload.expires_in_seconds);
      setDiagnosticMessage(`QR received successfully. Expires in ${qrPayload.expires_in_seconds}s.`);
    } catch (err: any) {
      setWhatsAppQR('');
      setQrExpiresAtMs(0);
      setSecondsRemaining(0);
      setDiagnosticMessage(`QR request failed: ${err?.message || 'unknown error'}`);
    } finally {
      setIsFetchingQR(false);
    }
  }, [fetchWhatsAppStatus, isFetchingQR]);

  useEffect(() => {
    if (!whatsAppQR || !qrExpiresAtMs || whatsAppAuthenticated) {
      return;
    }

    const interval = setInterval(() => {
      const remaining = Math.max(0, Math.ceil((qrExpiresAtMs - Date.now()) / 1000));
      setSecondsRemaining(remaining);

      if (remaining === 0) {
        setDiagnosticMessage('QR has expired. Click "Fetch QR" to get a new one.');
      }
    }, 1000);

    return () => clearInterval(interval);
  }, [whatsAppQR, qrExpiresAtMs, whatsAppAuthenticated]);

  return (
    <div className={styles.container}>
      <h2 className={styles.title}>WhatsApp Authentication</h2>
      <p className={styles.text}>
        Status: {whatsAppAuthenticated ? 'Authenticated' : 'Not authenticated'}
      </p>
      {!whatsAppAuthenticated && (
        <button className={styles.button} onClick={handleFetchWhatsAppQR} disabled={isFetchingQR}>
          {isFetchingQR ? 'Fetching...' : 'Fetch QR'}
        </button>
      )}
      {!whatsAppAuthenticated && !!whatsAppQR && (
        <div className={styles.qrPanel}>
          <Image
            className={styles.qrImage}
            src={whatsAppQR}
            alt='WhatsApp pairing QR code'
            width={300}
            height={300}
            unoptimized
          />
          <p className={styles.countdown}>
            {secondsRemaining > 0 ? `QR expires in ${secondsRemaining}s` : 'QR expired'}
          </p>
          <p className={styles.text}>Open WhatsApp on the paired phone, then scan this QR in Linked Devices.</p>
        </div>
      )}
      {!!diagnosticMessage && <p className={styles.diagnostic}>{diagnosticMessage}</p>}
    </div>
  );
};

export default WhatsAppAuthAdmin;
