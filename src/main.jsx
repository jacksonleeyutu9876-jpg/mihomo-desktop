import React, { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import "./styles.css";

const API = "http://127.0.0.1:17890";

async function api(path, options) {
  const response = await fetch(API + path, options);
  const data = await response.json();
  if (!response.ok || data.ok === false) {
    throw new Error(data.message || "请求失败");
  }
  return data;
}

function App() {
  const [running, setRunning] = useState(false);
  const [config, setConfig] = useState("");
  const [configPath, setConfigPath] = useState("");
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");

  async function refresh() {
    try {
      const [status, savedConfig] = await Promise.all([
        api("/api/status"),
        api("/api/config"),
      ]);
      setRunning(status.running);
      setConfig(savedConfig.content);
      setConfigPath(savedConfig.path);
      setMessage("");
    } catch (error) {
      setMessage(error.message);
    }
  }

  useEffect(() => {
    refresh();
  }, []);

  async function toggleCore() {
    setBusy(true);
    setMessage("");
    try {
      await api(running ? "/api/stop" : "/api/start", { method: "POST" });
      await refresh();
    } catch (error) {
      setMessage(error.message);
    } finally {
      setBusy(false);
    }
  }

  async function saveConfig() {
    setBusy(true);
    setMessage("");
    try {
      await api("/api/config", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ content: config }),
      });
      setMessage("配置已保存");
    } catch (error) {
      setMessage(error.message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <main>
      <aside>
        <div className="brand">
          <span className="brand-mark">M</span>
          <div>
            <strong>Mihomo</strong>
            <small>Desktop</small>
          </div>
        </div>
        <nav>
          <button className="nav-item active">概览</button>
          <button className="nav-item" onClick={() => document.querySelector("textarea")?.focus()}>
            配置
          </button>
        </nav>
      </aside>

      <section className="content">
        <header>
          <div>
            <p className="eyebrow">系统代理</p>
            <h1>代理状态</h1>
          </div>
          <button className={running ? "power stop" : "power"} onClick={toggleCore} disabled={busy}>
            {busy ? "处理中" : running ? "停止" : "启动"}
          </button>
        </header>

        <div className="status-card">
          <span className={running ? "status-dot online" : "status-dot"} />
          <div>
            <strong>{running ? "代理已运行" : "代理未运行"}</strong>
            <small>{running ? "本地混合代理端口：7890" : "启动后开始转发流量"}</small>
          </div>
        </div>

        <div className="editor-header">
          <div>
            <strong>配置文件</strong>
            <small>{configPath}</small>
          </div>
          <button className="save" onClick={saveConfig} disabled={busy}>保存配置</button>
        </div>
        <textarea value={config} onChange={(event) => setConfig(event.target.value)} spellCheck="false" />
        {message && <p className={message.includes("失败") || message.includes("not found") ? "message error" : "message"}>{message}</p>}
      </section>
    </main>
  );
}

createRoot(document.getElementById("root")).render(<App />);
