import { useState, useEffect } from "react";
import styles from "./profile.module.css";
import { store } from "@/App";
import type { IUser } from "@/models/response/IUser";
import { useNavigate } from "react-router-dom";
import UserService from "@/services/UserService"
import $api from "@/http";

export default function Profile() {
  const [user, setUser] = useState<IUser | null>(null);
  const [isEditingUniversity, setIsEditingUniversity] = useState(false);
  const [newUniversity, setNewUniversity] = useState("");
  const navigate = useNavigate();

  const loadProfile = async () => {
    try {
      const res = await UserService.fetchUser();
      setUser(res.data);
    } catch {
      setUser(null);
    }
  };
  useEffect(() => { loadProfile(); }, []);
  const handleLogout = async () => { await store.logout(); navigate("/") };

  const handleUpdateUniversity = async () => {
    try {
      const res = await $api.put<IUser>("/profile", { university: newUniversity });
      setUser(res.data);
      setIsEditingUniversity(false);
    } catch (error) {
      console.error("Ошибка при обновлении университета:", error);
      alert("Не удалось обновить университет");
    }
  };

  if (!user) return <div className={styles.loadingContainer}><div className={styles.spinner}></div></div>;
  return (
    <div className={styles.profile}>
      <div className={styles.profileContainer}>
        <div className={styles.rightColumn}>
          <div className={styles.infoCard}>
            <div className={styles.cardHeader}><h3>Личная информация</h3></div>
            <div className={styles.infoGrid}>
              <div className={styles.infoItem}><div><label>Никнейм</label><p className={styles.infoValue}>{user.nickname}</p></div></div>
              <div className={styles.infoItem}><div><label>Почта</label><p className={styles.infoValue}>{user.email}</p></div></div>
              <div className={styles.infoItem}><div><label>ВУЗ</label>
                {isEditingUniversity ? (
                  <div style={{ display: 'flex', gap: '10px', marginTop: '10px', alignItems: 'center' }}>
                    <input 
                      type="text" 
                      value={newUniversity} 
                      onChange={(e) => setNewUniversity(e.target.value)} 
                    />
                    <button onClick={handleUpdateUniversity} className={styles.EditButton}>Сохранить</button>
                    <button onClick={() => setIsEditingUniversity(false)} className={styles.EditButton}>Отмена</button>
                  </div>
                ) : (
                  <><p className={styles.infoValue}>{user.university || "Не указано"}</p>
                  <div className={styles.xyu}><button onClick={() => { setIsEditingUniversity(true); setNewUniversity(user.university || ""); }} className={styles.EditButton}>Изменить университет</button></div></>
                )}
              </div></div>
              <div className={styles.infoItem}><div><label>Роль</label><p className={styles.infoValue}>{user.role === "admin" ? "Администратор" : "Студент"}</p></div></div>
            </div>
          </div>
          <div className={styles.actions}><button onClick={handleLogout} className={styles.logoutButton}>Выйти из профиля</button></div>
        </div>
      </div>
    </div>
  );
}
