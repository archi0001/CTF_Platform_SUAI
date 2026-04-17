import { useState, useContext } from "react";
import { observer } from "mobx-react-lite";
import { Context } from "@/App";
import styles from "./LoginForm.module.css";
import { useNavigate } from "react-router-dom";
import LineIcon from "@/assets/icons/LineIcon";

function LoginForm() {
  const navigate = useNavigate();
  const { store } = useContext(Context);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    const result = await store.login(email, password);
    if (result) {
      navigate("/");
    } else {
      setError("Неверный логин или пароль");
    }
  };

  return (
    <div className={styles.loginForm}>
      <header className={styles.header}>
        <p className={styles.title}>Вход</p>
        <p className={styles.description}>Введите ваши данные для входа</p>
      </header>
      <form onSubmit={handleLogin}>
        <div className={styles.formGroup}>
          <input
            type="text"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            placeholder="Логин или Email"
            className={styles.formInput}
            required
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
          />
        </div>
        <button type="submit" className={styles.submitButton}>Войти</button>
      </form>
      {error && <p className={styles.error}>{error}</p>}
      <p className={styles.registerPrompt}>Нет аккаунта?<span className={styles.clickableText} onClick={() => navigate("/register")}> Зарегистрируйтесь</span></p>
      
    </div>
  );
}
export default observer(LoginForm);
