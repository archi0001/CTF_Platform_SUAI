import { useState, useEffect } from "react";
import { getNews } from "@/api";
import type { NewsItem } from "@/api";
import NewsCard from "@/components/NewsCard/NewsCard";
import blankImg from "@/jpg/blank.jpg";
import styles from "./news.module.css";

export default function News() {
  const [news, setNews] = useState<NewsItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [selectedNews, setSelectedNews] = useState<NewsItem | null>(null);
  const [isClosing, setIsClosing] = useState(false);
  const [filter, setFilter] = useState<"all" | "upcoming" | "past">("all");

  useEffect(() => {
  const handleEsc = (e: KeyboardEvent) => {
    if (e.key === "Escape") {
      handleClose();
    }
  };

  window.addEventListener("keydown", handleEsc);

  return () => {
      window.removeEventListener("keydown", handleEsc);
    };
  }, []);

  const handleClose = () => {
  setIsClosing(true);
  setTimeout(() => {
    setSelectedNews(null);
    setIsClosing(false);
    }, 300); // = длительность анимации
  };


 useEffect(() => {
  console.log("USE EFFECT TRIGGERED");
  loadNews();
}, [filter]);

  const loadNews = async () => {
    console.log("LOAD NEWS START");

    try {
      setLoading(true);

      const data = await getNews();

      console.log("API RESPONSE:", data);

      setNews(data); // 👈 БЕЗ .data
      
      // Auto-select the newest item
      if (data.length > 0 && !selectedNews) {
        setSelectedNews(data[0]);
      }
    } catch (error) {
      console.error("Error loading news:", error);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className={styles.newsPage}>
      <header className={styles.newsHeader}>
        <h1 className="text3xl fontBold textWhite">
          Актуальные новости о предстоящих и прошедших CTF соревнованиях
        </h1>
      </header>
      {loading ? (
        <div className={styles.loading}>Загрузка новостей...</div>
      ) : (
        <div className={styles.newsLayout}>
  
          {/* LEFT */}
          <div className={styles.newsSidebar}>
            {news.map((item) => (
              <NewsCard
                key={item.id}
                id={item.id}
                title={item.data.title}
                content={item.data.text}
                date={item.data.created_at}
                type={item.data.status}
                compact

                isActive={selectedNews?.id === item.id}
                onClick={() => setSelectedNews(item)}
              />
            ))}
          </div>

          {/* RIGHT */}
          <div className={styles.newsViewer}>
            {selectedNews ? (
              <>
                <h2>{selectedNews.data.title}</h2>
                <p className={styles.modalDate}>
                  {new Date(selectedNews.data.created_at).toLocaleDateString("ru-RU")}
                </p>

                {selectedNews.data.image && (
                  <div className={styles.modalImage}>
                    <img src={selectedNews.data.image} alt="" />
                  </div>
                )}

                <p className={styles.modalText}>{selectedNews.data.text}</p>
              </>
            ) : (
             <div className={styles.modalImage}>
                <img src={blankImg} alt="" />
              </div>
            )}
          </div>

        </div>
      )}

      {!loading && news.length === 0 && (
        <div className={styles.emptyState}>
          <p>Новости не найдены</p>
        </div>
      )} 
    </div>
  );
}
