import { useState } from "react";
import { Link } from "react-router-dom";
import styles from "./CompetitionCard.module.css";
import type { Competition } from "@/api";

import ParticipantsIcon from "@/assets/icons/ParticipantsIcon";
import Modal from "./Modal";
import CompetitionDetail from "./CompetitionDetail";

interface Props {
  competition: Competition;
}

export const getStatusInfo = (endTime: string, startTime: string) => {
  const dateNow = new Date();
  let endTimeDate = new Date(endTime);
  let startTimeDate = new Date(startTime);
  if (startTimeDate < dateNow && dateNow < endTimeDate) {
    return { label: "Активно", status: "active", className: styles.active };
  } else {
    if (startTimeDate > dateNow) {
      return {
        label: "Предстоящее",
        status: "upcoming",
        className: styles.upcoming,
      };
    } else {
      return {
        label: "Завершено",
        status: "completed",
        className: styles.completed,
      };
    }
  }
};

export default function CompetitionCard({ competition }: Props) {
  const [isModalOpen, setIsModalOpen] = useState(false);
  const formatDate = (date: string) =>
    new Date(date).toLocaleDateString("ru-RU");
  const statusInfo = getStatusInfo(
    competition.data.end_at,
    competition.data.start_at
  );
  const isCompleted = statusInfo.status === "completed";
  const canRegister = statusInfo.status !== "completed";
  const canParticipate = statusInfo.status === "active";

  return (
    <>
    <div
      className={styles.competitionCard}
      onClick={() => setIsModalOpen(true)}
    >
      <header className={styles.cardHeader}>
        <div className={styles.title}>
          <span className={styles.titleLabel}>{competition.data.name}</span>
          <div className={styles.titleDescription}>
            {competition.data.description}
          </div>
        </div>
        <span className={`${styles.status} ${statusInfo.className}`}>
          {statusInfo.label}
        </span>
      </header>

      <div className={styles.dates}>
        <div className={styles.dateItem}>
          <span className={styles.dateLabel}>Начало:</span>
          <span className={styles.dateValue}>
            {formatDate(competition.data.start_at)}
          </span>
        </div>
        <div className={styles.dateItem}>
          <span className={styles.dateLabel}>Конец:</span>
          <span className={styles.dateValue}>
            {formatDate(competition.data.end_at)}
          </span>
        </div>
      </div>
      

      
      <div className={styles.footer}>
        <p className={styles.titleDescription}>Нажмите для получения пароля</p>
      </div>
    </div>
    <Modal isOpen={isModalOpen} onClose={() => setIsModalOpen(false)}>
      <CompetitionDetail competition={competition} />
    </Modal>
    </>
  );
}
