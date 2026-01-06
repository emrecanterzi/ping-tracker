import { UserPlus, Activity } from "lucide-react";

interface Props {
  showRegister: boolean;
  setShowRegister: (show: boolean) => void;
  email: string;
  setEmail: (val: string) => void;
  password: string;
  setPassword: (val: string) => void;
  username: string;
  setUsername: (val: string) => void;
  error: string;
  handleLogin: (e: React.FormEvent) => void;
  handleRegister: (e: React.FormEvent) => void;
}

export const AuthForm = ({
  showRegister,
  setShowRegister,
  email,
  setEmail,
  password,
  setPassword,
  username,
  setUsername,
  error,
  handleLogin,
  handleRegister,
}: Props) => {
  return (
    <div className="min-h-screen flex items-center justify-center p-4 bg-[#0f172a]">
      <div className="bg-[#1e293b] w-full max-w-md p-8 rounded-3xl border border-white/10 shadow-xl">
        <div className="flex flex-col items-center mb-8">
          <div className="w-12 h-12 bg-blue-600 rounded-xl flex items-center justify-center mb-4">
            <Activity size={24} className="text-white" />
          </div>
          <h1 className="text-2xl font-bold text-white">
            {showRegister ? "Create Account" : "Ping Tracker"}
          </h1>
          <p className="text-slate-400 text-sm mt-1">
            {showRegister
              ? "Join us to start monitoring"
              : "Sign in to your dashboard"}
          </p>
        </div>

        {error && (
          <div className="bg-red-500/10 border border-red-500/20 text-red-500 p-3 rounded-xl mb-6 text-sm flex items-center gap-2 font-medium">
            <div className="w-1.5 h-1.5 bg-red-500 rounded-full" />
            {error}
          </div>
        )}

        <form
          onSubmit={showRegister ? handleRegister : handleLogin}
          className="space-y-4"
        >
          {showRegister && (
            <div>
              <label className="block text-slate-400 text-xs font-bold uppercase tracking-wider mb-2">
                Username
              </label>
              <input
                type="text"
                className="w-full bg-[#0f172a] border border-white/5 rounded-xl px-4 py-3 text-white focus:outline-none focus:ring-1 focus:ring-blue-500 transition-all text-sm"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                required
              />
            </div>
          )}
          <div>
            <label className="block text-slate-400 text-xs font-bold uppercase tracking-wider mb-2">
              Email
            </label>
            <input
              type="email"
              className="w-full bg-[#0f172a] border border-white/5 rounded-xl px-4 py-3 text-white focus:outline-none focus:ring-1 focus:ring-blue-500 transition-all text-sm"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
            />
          </div>
          <div>
            <label className="block text-slate-400 text-xs font-bold uppercase tracking-wider mb-2">
              Password
            </label>
            <input
              type="password"
              className="w-full bg-[#0f172a] border border-white/5 rounded-xl px-4 py-3 text-white focus:outline-none focus:ring-1 focus:ring-blue-500 transition-all text-sm"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
            />
          </div>
          <button
            type="submit"
            className="w-full bg-blue-600 hover:bg-blue-500 text-white font-bold py-3 rounded-xl transition-all shadow-md active:scale-[0.98] mt-2"
          >
            {showRegister ? "Sign Up" : "Sign In"}
          </button>
        </form>

        <div className="mt-6 text-center pt-6 border-t border-white/5">
          <button
            onClick={() => setShowRegister(!showRegister)}
            className="text-slate-400 hover:text-white transition-colors text-xs font-medium inline-flex items-center gap-1"
          >
            {showRegister ? (
              <>
                Already have an account?{" "}
                <span className="text-blue-500">Sign In</span>
              </>
            ) : (
              <>
                Don't have an account?{" "}
                <span className="text-blue-500 flex items-center gap-1">
                  <UserPlus size={14} /> Register
                </span>
              </>
            )}
          </button>
        </div>
      </div>
    </div>
  );
};
