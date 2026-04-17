import styles from "./team.module.css";
import { useEffect, useState, useContext } from "react";
import { getTeam } from "@/api";
import { Context } from "@/App";
import { observer } from "mobx-react-lite";

interface Member {
  id: number;
  name: string;
  role: string;
  email?: string;
  telegram?: string;
  avatar?: string;
}

const Team = observer(() => {
  const { store } = useContext(Context);
  const [members, setMembers] = useState<Member[]>([]);
  const [teamName, setTeamName] = useState<string>("");

  useEffect(() => {
    if (store.user?.team_id) {
      loadTeam(store.user.team_id);
    }
  }, [store.user?.team_id]);

  const loadTeam = async (teamId: number) => {
    try {
      const team = await getTeam(teamId); // Используем реальный team_id
      setTeamName(team.name);

      // преобразуем данные с бэка → под фронт
      const mapped = team.members.map((m: any) => ({
        id: m.id,
        name: m.nickname, // 👈 важно
        role: m.role,
        email: m.email,
        telegram: "", // пока нет в БД
        avatar: `https://www.shutterstock.com/image-illustration/src-original-monogram-logo-design-260nw-1419240119.jpg`, // заглушка
      }));

      setMembers(mapped);
    } catch (e) {
      console.error(e);
    }
  };

  if (!store.user?.team_id) {
    return (
      <div className={styles.teamPage}>
        <header className={styles.header}>
          <h1>Вы не состоите в команде</h1>
        </header>
      </div>
    );
  }

  return (
    <div className={styles.teamPage}>
      <header className={styles.header}>
        <div className={styles.teamBadge}>Команда</div>
        <h1 className={styles.teamTitle}>{teamName || "Загрузка..."}</h1>
        <p>Участники команды и их контакты</p>
      </header>

      <div className={styles.grid}>
        {members.map((member) => (
          <div key={member.id} className={styles.card}>
          

            <div className={styles.info}>
              <h3>{member.name}</h3>
            </div>

            <div className={styles.contacts}>
              {member.email && (
                <span>📧 {member.email}</span>
              )}
            </div>

          </div>
        ))}
      </div>
    </div>
  );
});

export default Team;