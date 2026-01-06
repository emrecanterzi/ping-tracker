import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { useAuthStore } from "../store/useAuthStore";
import { AuthForm } from "../components/AuthForm";

export const AuthPage = () => {
  const navigate = useNavigate();
  const { setToken } = useAuthStore();
  const [showRegister, setShowRegister] = useState(false);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [username, setUsername] = useState("");
  const [error, setError] = useState("");

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      const res = await fetch("/api/v1/auth/login", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email, password }),
      });
      const data = await res.json();
      if (res.ok) {
        setToken(data.access_token);
        navigate("/");
      } else {
        setError(data.message || "Login failed");
      }
    } catch {
      setError("Connection error");
    }
  };

  const handleRegister = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      const res = await fetch("/api/v1/auth/register", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email, password, username }),
      });
      const data = await res.json();
      if (res.ok) {
        setToken(data.access_token);
        navigate("/");
      } else {
        setError(data.message || "Registration failed");
      }
    } catch {
      setError("Connection error");
    }
  };

  return (
    <AuthForm
      showRegister={showRegister}
      setShowRegister={setShowRegister}
      email={email}
      setEmail={setEmail}
      password={password}
      setPassword={setPassword}
      username={username}
      setUsername={setUsername}
      error={error}
      handleLogin={handleLogin}
      handleRegister={handleRegister}
    />
  );
};
