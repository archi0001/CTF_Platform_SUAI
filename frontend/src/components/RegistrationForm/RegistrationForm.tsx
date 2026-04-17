import { useState, useContext } from "react";
import { observer } from "mobx-react-lite";
import { Context } from "@/App";
import { useNavigate } from "react-router-dom";
import AuthService from "@/services/AuthService";
import { RegisterRequest } from "@/models/request/IRegister";
import styles from "@/components/LoginForm/LoginForm.module.css";

function RegisterForm() {
  const navigate = useNavigate();
  const { store } = useContext(Context);

  const [nickname, setNickname] = useState("");
  const [email, setEmail] = useState("");
  const [university, setUniversity] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);

  const handleRegister = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);

    const requestData: RegisterRequest = {
      nickname,
      email,
      university,
      password,
    };

    try {
      const success = await store.register(requestData);
      if (success) {
        navigate("/");
      }
    } catch (err: any) {
      setError(err.response?.data?.message || "Ошибка при регистрации");
    }
  };

  return (
    <div className={styles.loginForm}>
      <header className={styles.header}>
        <p className={styles.title}>Регистрация</p>
        <p className={styles.description}>Создайте аккаунт для участия</p>
      </header>
      <form onSubmit={handleRegister}>
        <div className={styles.formGroup}>
          <input
            type="text"
            value={nickname}
            onChange={(e) => setNickname(e.target.value)}
            placeholder="Никнейм"
            className={styles.formInput}
            required
            minLength={3}
            maxLength={50}
          />
        </div>
        <div className={styles.formGroup}>
          <input
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            placeholder="Email"
            className={styles.formInput}
            required
          />
        </div>
        <div className={styles.formGroup}>
          <input
            type="text"
            value={university}
            onChange={(e) => setUniversity(e.target.value)}
            placeholder="Университет (необязательно)"
            className={styles.formInput}
          />
        </div>
        <div className={styles.formGroup}>
          <input
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            placeholder="Пароль"
            className={styles.formInput}
            required
            minLength={6}
          />
        </div>
        <button type="submit" className={styles.submitButton}>
          Зарегистрироваться
        </button>
      </form>
      {error && <p className={styles.error}>{error}</p>}
      <p className={styles.registerPrompt}>
        Уже есть аккаунт?
        <span className={styles.clickableText} onClick={() => navigate("/login")}>
          Войти
        </span>
      </p>
    </div>
  );
}

export default observer(RegisterForm);
