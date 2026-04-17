import { useEffect } from "react";
import { useNavigate, useSearchParams } from "react-router-dom";

export default function SsoCallback() {
  const navigate = useNavigate();
  const [params] = useSearchParams();
  useEffect(() => {
    const token = params.get("token");
    if (token) {
      localStorage.setItem("token", token);
      navigate("/profile", { replace: true });
      window.location.reload();
      return;
    }
    navigate("/login", { replace: true });
  }, [navigate, params]);
  return <div>Авторизация...</div>;
}
