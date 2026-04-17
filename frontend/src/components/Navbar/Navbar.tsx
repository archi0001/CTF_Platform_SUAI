import { Link, useLocation } from "react-router-dom";
import styles from "./Navbar.module.css";

import { useContext, useState, useEffect } from "react";
import { Context } from "@/App";
import { observer } from "mobx-react-lite";

import {
  NewsIcon,
  CompetitionsIcon,
  TeamIcon,
  AdminIcon,
  ProfileIcon
} from "@/assets/icons/Navbar";

function Navbar() {
  const location = useLocation();
  const { store } = useContext(Context);
  const [activeTab, setActiveTab] = useState<string>("");

  useEffect(() => {
    const path = location.pathname.split("/")[1];
    setActiveTab(path);
  }, [location.pathname]);

  const isAdmin = store.isAuth && store.user.role === "admin";

  return (
    <nav className={styles.navbar}>
      <div className={styles.navbarInner}>
        <Link
          to="/"
          className={styles.navbarLogo}
          onClick={() => setActiveTab("news")}
        >
          SuaiCTF
        </Link>

        <div className={styles.navbarContainer}>
          <Link
            to="/news"
            className={`${styles.userMenu} ${
              activeTab === "news" || activeTab === ""
                ? styles.activeTab
                : styles.nonActiveTab
            }`}
            onClick={() => setActiveTab("news")}
          >
            <NewsIcon />
            <span className={styles.navbarLink}>Новости</span>
          </Link>

          {store.isAuth && (
            <Link
              to="/competitions"
              className={`${styles.userMenu} ${
                activeTab === "competitions"
                  ? styles.activeTab
                  : styles.nonActiveTab
              }`}
              onClick={() => setActiveTab("competitions")}
            >
              <CompetitionsIcon />
              <span className={styles.navbarLink}>Соревнования</span>
            </Link>
          )}

          
          {store.isAuth && (
            <Link
              to="/team"
              className={`${styles.userMenu} ${
                activeTab === "team" ? styles.activeTab : styles.nonActiveTab
              }`}
              onClick={() => setActiveTab("team")}
            >
              <TeamIcon />
              <span className={styles.navbarLink}>Команда</span>
            </Link>
          )}
          


          {isAdmin && (
            <Link
              to="/admin"
              className={`${styles.userMenu} ${
                activeTab === "admin" ? styles.activeTab : styles.nonActiveTab
              }`}
              onClick={() => setActiveTab("admin")}
            >
              <AdminIcon />
              <span className={styles.navbarLink}>Админ</span>
            </Link>
          )}

          {store.isAuth ? (
            <Link
              to="/profile"
              className={`${styles.userMenu} ${
                activeTab === "profile" ? styles.activeTab : styles.nonActiveTab
              }`}
              onClick={() => setActiveTab("profile")}
            >
              <ProfileIcon />
              <span className={styles.navbarLink}>Профиль</span>
            </Link>
          ) : (
            <Link
              to="/login"
              className={`${styles.userMenu} ${
                activeTab === "login" ? styles.activeTab : styles.nonActiveTab
              }`}
              onClick={() => setActiveTab("login")}
            >
              <ProfileIcon />
              <span className={styles.navbarLink}>Войти</span>
            </Link>
          )}
        </div>
      </div>
    </nav>
  );
}

export default observer(Navbar);
