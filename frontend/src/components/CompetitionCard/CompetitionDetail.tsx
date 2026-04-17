import React, { useEffect, useState } from 'react';
import type { Competition, EventCredentials } from '@/api';
import { getEventCredentials } from '@/api';
import styles from './CompetitionDetail.module.css';
import { getStatusInfo } from '../CompetitionCard/CompetitionCard';

interface CompetitionDetailProps {
  competition: Competition;
}

const CompetitionDetail: React.FC<CompetitionDetailProps> = ({ competition }) => {
  const [credentials, setCredentials] = useState<EventCredentials | null>(null);

  useEffect(() => {
    const token = localStorage.getItem('token');
    if (token) {
      getEventCredentials(competition.id).then(setCredentials);
    }
  }, [competition.id]);

  const formatDate = (date: string) => new Date(date).toLocaleString("ru-RU", {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  });

  const statusInfo = getStatusInfo(competition.data.end_at, competition.data.start_at);
  const canRegister = statusInfo.status !== "completed";
  const canParticipate = statusInfo.status === "active";

  return (
    <div className={styles.detailContainer}>
      <header className={styles.header}>
        <h2 className={styles.title}>{competition.data.name}</h2>
        <span className={`${styles.status} ${statusInfo.className}`}>
          {statusInfo.label}
        </span>
      </header>
      <p className={styles.description}>{competition.data.description}</p>

      <div className={styles.infoGrid}>
        <div className={styles.infoItem}>
          <span className={styles.label}>Начало:</span>
          <span className={styles.value}>{formatDate(competition.data.start_at)}</span>
        </div>
        <div className={styles.infoItem}>
          <span className={styles.label}>Конец:</span>
          <span className={styles.value}>{formatDate(competition.data.end_at)}</span>
        </div>
      </div>

      <div className={styles.rules}>
        <h3>Данные для входа на платформу</h3>
        {credentials ? (
          <>
            <p><strong>Логин:</strong> {credentials.ctf_login}</p>
            <p><strong>Пароль:</strong> {credentials.ctf_password}</p>
          </>
        ) : (
          <p>Учётные данные не назначены</p>
        )}
      </div>

      <div className={styles.actions}>
        <a 
          href="https://ctf.cyberpoligon.guap.ru/" 
          target="_blank" 
          rel="noopener noreferrer"
          className={`${styles.actionButton} ${styles.primary}`}
          style={{ textDecoration: 'none', textAlign: 'center' }}
        >
          Перейти к соревнованию
        </a>
      </div>
    </div>
  );
};

export default CompetitionDetail;