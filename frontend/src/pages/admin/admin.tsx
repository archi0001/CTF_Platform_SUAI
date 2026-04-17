import { useState, useContext, useEffect } from "react";
import { useNavigate } from "react-router-dom";
import { observer } from "mobx-react-lite";
import { Context } from "@/App";
import { createNews, createEvent, createCredential, getCompetitions, getNews, deleteNews, updateEvent, deleteEvent } from "@/api";
import type { Competition, NewsItem } from "@/api";
import styles from "./admin.module.css";

function Admin() {
  const { store } = useContext(Context);
  const navigate = useNavigate();

  const [modal, setModal] = useState<"news" | "event" | "credential" | "manageNews" | "manageEvents" | "editEvent" | null>(null);
  const [events, setEvents] = useState<Competition[]>([]);
  const [selectedEvent, setSelectedEvent] = useState<Competition | null>(null);
  const [news, setNews] = useState<NewsItem[]>([]);
  const [success, setSuccess] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  // Форма новости
  const [newsTitle, setNewsTitle] = useState("");
  const [newsContent, setNewsContent] = useState("");
  const [newsImage, setNewsImage] = useState("");

  // Форма учётных данных
  const [credEventId, setCredEventId] = useState("");
  const [credNickname, setCredNickname] = useState("");
  const [credLogin, setCredLogin] = useState("");
  const [credPassword, setCredPassword] = useState("");

  // Форма соревнования
  const [eventTitle, setEventTitle] = useState("");
  const [eventDesc, setEventDesc] = useState("");
  const [eventDate, setEventDate] = useState("");
  const [eventLocation, setEventLocation] = useState("");
  const [eventStatus, setEventStatus] = useState("open");

  useEffect(() => {
    loadEvents();
    loadNews();
  }, []);

  const loadEvents = async () => {
    try {
      const data = await getCompetitions();
      setEvents(data);
    } catch (err) {
      console.error("Failed to load events", err);
    }
  };

  const loadNews = async () => {
    try {
      const data = await getNews();
      setNews(data);
    } catch (err) {
      console.error("Failed to load news", err);
    }
  };

  if (!store.isAuth || store.user.role !== "admin") {
    return (
      <div className={styles.adminPage}>
        <p style={{ color: "#f87171" }}>Доступ запрещён. Требуются права администратора.</p>
      </div>
    );
  }

  const closeModal = () => {
    setModal(null);
    setError(null);
    setSuccess(null);
    setCredEventId("");
    setCredNickname("");
    setCredLogin("");
    setCredPassword("");
    setSelectedEvent(null);
    setEventTitle("");
    setEventDesc("");
    setEventDate("");
    setEventLocation("");
    setEventStatus("open");
  };

  const handleCreateCredential = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    try {
      await createCredential({
        event_id: Number(credEventId),
        nickname: credNickname,
        ctf_login: credLogin,
        ctf_password: credPassword,
      });
      setSuccess("Учётные данные успешно добавлены!");
      setCredNickname("");
      setCredLogin("");
      setCredPassword("");
    } catch (err: any) {
      setError(err.response?.data?.message || "Ошибка при добавлении учётных данных");
    }
  };

  const handleCreateNews = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    try {
      await createNews({ title: newsTitle, content: newsContent, key: newsImage || undefined });
      setSuccess("Новость успешно создана!");
      setNewsTitle("");
      setNewsContent("");
      setNewsImage("");
      loadNews();
      setTimeout(closeModal, 1500);
    } catch (err: any) {
      setError(err.response?.data?.message || "Ошибка при создании новости");
    }
  };

  const handleDeleteNews = async (id: number) => {
    if (!window.confirm("Вы уверены, что хотите удалить эту новость?")) return;
    try {
      await deleteNews(id);
      setSuccess("Новость удалена");
      loadNews();
      setTimeout(() => setSuccess(null), 3000);
    } catch (err: any) {
      setError(err.response?.data?.message || "Ошибка при удалении новости");
    }
  };

  const handleCreateEvent = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    try {
      await createEvent({
        title: eventTitle,
        description: eventDesc,
        date: new Date(eventDate).toISOString(),
        location: eventLocation,
        status: eventStatus,
      });
      setSuccess("Соревнование успешно создано!");
      loadEvents();
      setEventTitle("");
      setEventDesc("");
      setEventDate("");
      setEventLocation("");
      setEventStatus("open");
      setTimeout(closeModal, 1500);
    } catch (err: any) {
      setError(err.response?.data?.message || "Ошибка при создании соревнования");
    }
  };

  const handleEditEvent = (ev: Competition) => {
    setSelectedEvent(ev);
    setEventTitle(ev.data.name);
    setEventDesc(ev.data.description || "");
    
    // Безопасное преобразование даты
    if (ev.data.date) {
      const d = new Date(ev.data.date);
      if (!isNaN(d.getTime())) {
        const dateStr = d.toISOString().slice(0, 16);
        setEventDate(dateStr);
      } else {
        setEventDate("");
      }
    } else {
      setEventDate("");
    }

    setEventLocation(ev.data.location || "");
    setEventStatus(ev.data.status || "open");
    setModal("editEvent");
  };

  const handleUpdateEvent = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedEvent) return;
    setError(null);
    try {
      await updateEvent(selectedEvent.id, {
        title: eventTitle,
        description: eventDesc,
        date: new Date(eventDate).toISOString(),
        location: eventLocation,
        status: eventStatus,
      });
      setSuccess("Соревнование обновлено!");
      loadEvents();
      setTimeout(closeModal, 1500);
    } catch (err: any) {
      setError(err.response?.data?.message || "Ошибка при обновлении соревнования");
    }
  };

  const handleDeleteEvent = async (id: number) => {
    if (!window.confirm("Вы уверены, что хотите удалить это соревнование?")) return;
    try {
      await deleteEvent(id);
      setSuccess("Соревнование удалено");
      loadEvents();
      setTimeout(() => setSuccess(null), 3000);
    } catch (err: any) {
      setError(err.response?.data?.message || "Ошибка при удалении соревнования");
    }
  };

  return (
    <div className={styles.adminPage}>
      <header className={styles.header}>
        <h1>Админ панель</h1>
        <p>Управление соревнованиями и контентом</p>
      </header>

      <div className={styles.grid}>
        <div className={styles.card}>
          <h3>Создать соревнование</h3>
          <p>Добавь новый CTF и открой регистрацию</p>
          <div className={styles.buttonGroup}>
            <button className={styles.primaryButton} onClick={() => { setModal("event"); setError(null); setSuccess(null); }}>
              + Создать
            </button>
            <button className={styles.secondaryButton} onClick={() => { setModal("manageEvents"); setError(null); setSuccess(null); loadEvents(); }}>
              Управление
            </button>
          </div>
        </div>

        <div className={styles.card}>
          <h3>Новости</h3>
          <p>Добавление и удаление новостей</p>
          <div className={styles.buttonGroup}>
            <button className={styles.secondaryButton} onClick={() => { setModal("news"); setError(null); setSuccess(null); }}>
              + Добавить
            </button>
            <button className={styles.secondaryButton} onClick={() => { setModal("manageNews"); setError(null); setSuccess(null); loadNews(); }}>
              Управление
            </button>
          </div>
        </div>

        <div className={styles.card}>
          <h3>Учётные данные CTFd</h3>
          <p>Назначить логин и пароль участнику для соревнования</p>
          <button className={styles.primaryButton} onClick={() => { setModal("credential"); setError(null); setSuccess(null); }}>
            + Добавить
          </button>
        </div>
      </div>

      {/* Модальное окно учётных данных */}
      {modal === "credential" && (
        <div className={styles.overlay} onClick={closeModal}>
          <div className={styles.modalBox} onClick={e => e.stopPropagation()}>
            <h2 className={styles.modalTitle}>Учётные данные CTFd</h2>
            <form onSubmit={handleCreateCredential} className={styles.form}>
              <div className={styles.formGroup}>
                <label className={styles.label}>Соревнование</label>
                <select
                  className={styles.input}
                  value={credEventId}
                  onChange={e => setCredEventId(e.target.value)}
                  required
                >
                  <option value="">— выберите соревнование —</option>
                  {events.map(ev => (
                    <option key={ev.id} value={ev.id}>{ev.data.name}</option>
                  ))}
                </select>
              </div>
              <div className={styles.formGroup}>
                <label className={styles.label}>Никнейм участника</label>
                <input
                  className={styles.input}
                  type="text"
                  value={credNickname}
                  onChange={e => setCredNickname(e.target.value)}
                  placeholder="Никнейм из профиля"
                  required
                />
              </div>
              <div className={styles.formGroup}>
                <label className={styles.label}>Логин на CTFd</label>
                <input
                  className={styles.input}
                  type="text"
                  value={credLogin}
                  onChange={e => setCredLogin(e.target.value)}
                  placeholder="Логин на платформе"
                  required
                />
              </div>
              <div className={styles.formGroup}>
                <label className={styles.label}>Пароль на CTFd</label>
                <input
                  className={styles.input}
                  type="text"
                  value={credPassword}
                  onChange={e => setCredPassword(e.target.value)}
                  placeholder="Пароль на платформе"
                  required
                />
              </div>
              {error && <p className={styles.error}>{error}</p>}
              {success && <p className={styles.successMsg}>{success}</p>}
              <div className={styles.modalButtons}>
                <button type="submit" className={styles.primaryButton}>Сохранить</button>
                <button type="button" className={styles.secondaryButton} onClick={closeModal}>Закрыть</button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Модальное окно новости */}
      {modal === "news" && (
        <div className={styles.overlay} onClick={closeModal}>
          <div className={styles.modalBox} onClick={e => e.stopPropagation()}>
            <h2 className={styles.modalTitle}>Новая новость</h2>
            <form onSubmit={handleCreateNews} className={styles.form}>
              <div className={styles.formGroup}>
                <label className={styles.label}>Заголовок</label>
                <input
                  className={styles.input}
                  type="text"
                  value={newsTitle}
                  onChange={e => setNewsTitle(e.target.value)}
                  placeholder="Заголовок новости"
                  required
                  minLength={3}
                />
              </div>
              <div className={styles.formGroup}>
                <label className={styles.label}>Текст</label>
                <textarea
                  className={styles.textarea}
                  value={newsContent}
                  onChange={e => setNewsContent(e.target.value)}
                  placeholder="Содержание новости"
                  required
                  minLength={10}
                  rows={5}
                />
              </div>
              <div className={styles.formGroup}>
                <label className={styles.label}>Ссылка на картинку (необязательно)</label>
                <input
                  className={styles.input}
                  type="url"
                  value={newsImage}
                  onChange={e => setNewsImage(e.target.value)}
                  placeholder="https://example.com/image.png"
                />
                {newsImage && (
                  <img
                    src={newsImage}
                    alt="preview"
                    style={{ marginTop: "0.5rem", maxHeight: "120px", borderRadius: "8px", objectFit: "cover" }}
                    onError={e => (e.currentTarget.style.display = "none")}
                  />
                )}
              </div>
              {error && <p className={styles.error}>{error}</p>}
              {success && <p className={styles.successMsg}>{success}</p>}
              <div className={styles.modalButtons}>
                <button type="submit" className={styles.primaryButton}>Сохранить</button>
                <button type="button" className={styles.secondaryButton} onClick={closeModal}>Отмена</button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Модальное окно соревнования */}
      {modal === "event" && (
        <div className={styles.overlay} onClick={closeModal}>
          <div className={styles.modalBox} onClick={e => e.stopPropagation()}>
            <h2 className={styles.modalTitle}>Новое соревнование</h2>
            <form onSubmit={handleCreateEvent} className={styles.form}>
              <div className={styles.formGroup}>
                <label className={styles.label}>Название</label>
                <input
                  className={styles.input}
                  type="text"
                  value={eventTitle}
                  onChange={e => setEventTitle(e.target.value)}
                  placeholder="Название CTF"
                  required
                />
              </div>
              <div className={styles.formGroup}>
                <label className={styles.label}>Описание</label>
                <textarea
                  className={styles.textarea}
                  value={eventDesc}
                  onChange={e => setEventDesc(e.target.value)}
                  placeholder="Описание соревнования"
                  rows={3}
                />
              </div>
              <div className={styles.formGroup}>
                <label className={styles.label}>Дата проведения</label>
                <input
                  className={styles.input}
                  type="datetime-local"
                  value={eventDate}
                  onChange={e => setEventDate(e.target.value)}
                  required
                />
              </div>
              <div className={styles.formGroup}>
                <label className={styles.label}>Место / Площадка</label>
                <input
                  className={styles.input}
                  type="text"
                  value={eventLocation}
                  onChange={e => setEventLocation(e.target.value)}
                  placeholder="Например: Онлайн / ГУАП"
                />
              </div>
              <div className={styles.formGroup}>
                <label className={styles.label}>Статус</label>
                <select
                  className={styles.input}
                  value={eventStatus}
                  onChange={e => setEventStatus(e.target.value)}
                >
                  <option value="draft">Черновик</option>
                  <option value="open">Открыта регистрация</option>
                  <option value="ongoing">Идёт</option>
                  <option value="closed">Завершено</option>
                </select>
              </div>
              {error && <p className={styles.error}>{error}</p>}
              {success && <p className={styles.successMsg}>{success}</p>}
              <div className={styles.modalButtons}>
                <button type="submit" className={styles.primaryButton}>Сохранить</button>
                <button type="button" className={styles.secondaryButton} onClick={closeModal}>Отмена</button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Модальное окно управления новостями */}
      {modal === "manageNews" && (
        <div className={styles.overlay} onClick={closeModal}>
          <div className={styles.modalBox} onClick={e => e.stopPropagation()} style={{ maxWidth: "800px" }}>
            <h2 className={styles.modalTitle}>Управление новостями</h2>
            <div className={styles.newsList}>
              {news.length === 0 ? (
                <p>Новостей пока нет</p>
              ) : (
                news.map(item => (
                  <div key={item.id} className={styles.newsListItem}>
                    <div className={styles.newsListInfo}>
                      <h4>{item.data.title}</h4>
                      <span>{new Date(item.data.created_at).toLocaleDateString()}</span>
                    </div>
                    <button 
                      className={styles.deleteButton} 
                      onClick={() => handleDeleteNews(item.id)}
                    >
                      Удалить
                    </button>
                  </div>
                ))
              )}
            </div>
            <div className={styles.modalButtons} style={{ marginTop: "1.5rem" }}>
              <button type="button" className={styles.secondaryButton} onClick={closeModal}>Закрыть</button>
            </div>
          </div>
        </div>
      )}

      {/* Модальное окно управления соревнованиями */}
      {modal === "manageEvents" && (
        <div className={styles.overlay} onClick={closeModal}>
          <div className={styles.modalBox} onClick={e => e.stopPropagation()} style={{ maxWidth: "800px" }}>
            <h2 className={styles.modalTitle}>Управление соревнованиями</h2>
            <div className={styles.newsList}>
              {events.length === 0 ? (
                <p>Соревнований пока нет</p>
              ) : (
                events.map(ev => (
                  <div key={ev.id} className={styles.newsListItem}>
                    <div className={styles.newsListInfo}>
                      <h4>{ev.data.name}</h4>
                      <span>{new Date(ev.data.date).toLocaleDateString()} — {ev.data.status}</span>
                    </div>
                    <div className={styles.buttonGroup} style={{ marginTop: 0 }}>
                      <button 
                        className={styles.secondaryButton} 
                        style={{ padding: "0.4rem 0.8rem", fontSize: "0.85rem" }}
                        onClick={() => handleEditEvent(ev)}
                      >
                        Изменить
                      </button>
                      <button 
                        className={styles.deleteButton} 
                        onClick={() => handleDeleteEvent(ev.id)}
                      >
                        Удалить
                      </button>
                    </div>
                  </div>
                ))
              )}
            </div>
            <div className={styles.modalButtons} style={{ marginTop: "1.5rem" }}>
              <button type="button" className={styles.secondaryButton} onClick={closeModal}>Закрыть</button>
            </div>
          </div>
        </div>
      )}

      {/* Модальное окно редактирования соревнования */}
      {modal === "editEvent" && (
        <div className={styles.overlay} onClick={closeModal}>
          <div className={styles.modalBox} onClick={e => e.stopPropagation()}>
            <h2 className={styles.modalTitle}>Редактировать соревнование</h2>
            <form onSubmit={handleUpdateEvent} className={styles.form}>
              <div className={styles.formGroup}>
                <label className={styles.label}>Название</label>
                <input
                  className={styles.input}
                  type="text"
                  value={eventTitle}
                  onChange={e => setEventTitle(e.target.value)}
                  placeholder="Название CTF"
                  required
                />
              </div>
              <div className={styles.formGroup}>
                <label className={styles.label}>Описание</label>
                <textarea
                  className={styles.textarea}
                  value={eventDesc}
                  onChange={e => setEventDesc(e.target.value)}
                  placeholder="Описание соревнования"
                  rows={3}
                />
              </div>
              <div className={styles.formGroup}>
                <label className={styles.label}>Дата проведения</label>
                <input
                  className={styles.input}
                  type="datetime-local"
                  value={eventDate}
                  onChange={e => setEventDate(e.target.value)}
                  required
                />
              </div>
              <div className={styles.formGroup}>
                <label className={styles.label}>Место / Площадка</label>
                <input
                  className={styles.input}
                  type="text"
                  value={eventLocation}
                  onChange={e => setEventLocation(e.target.value)}
                  placeholder="Например: Онлайн / ГУАП"
                />
              </div>
              <div className={styles.formGroup}>
                <label className={styles.label}>Статус</label>
                <select
                  className={styles.input}
                  value={eventStatus}
                  onChange={e => setEventStatus(e.target.value)}
                >
                  <option value="draft">Черновик</option>
                  <option value="open">Открыта регистрация</option>
                  <option value="ongoing">Идёт</option>
                  <option value="closed">Завершено</option>
                </select>
              </div>
              {error && <p className={styles.error}>{error}</p>}
              {success && <p className={styles.successMsg}>{success}</p>}
              <div className={styles.modalButtons}>
                <button type="submit" className={styles.primaryButton}>Сохранить</button>
                <button type="button" className={styles.secondaryButton} onClick={() => setModal("manageEvents")}>Назад</button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}

export default observer(Admin);
