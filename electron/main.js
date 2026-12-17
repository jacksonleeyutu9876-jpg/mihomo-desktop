const { app, BrowserWindow } = require("electron");
const { spawn } = require("node:child_process");
const path = require("node:path");

let backend;

function startBackend() {
  if (app.isPackaged) {
    const executable = process.platform === "win32"
      ? "mihomo-desktop-backend.exe"
      : "mihomo-desktop-backend";
    backend = spawn(path.join(process.resourcesPath, executable), [], {
      stdio: "inherit",
    });
  } else {
    backend = spawn("go", ["run", "./backend"], {
      cwd: path.join(__dirname, ".."),
      stdio: "inherit",
    });
  }
}

function createWindow() {
  const window = new BrowserWindow({
    width: 1120,
    height: 760,
    minWidth: 820,
    minHeight: 600,
    title: "Mihomo Desktop",
    webPreferences: {
      contextIsolation: true,
    },
  });

  const devUrl = process.env.VITE_DEV_SERVER_URL;
  if (devUrl) {
    window.loadURL(devUrl);
  } else {
    window.loadFile(path.join(__dirname, "..", "dist", "index.html"));
  }
}

app.whenReady().then(() => {
  startBackend();
  setTimeout(createWindow, 400);
});

app.on("before-quit", () => {
  if (backend && !backend.killed) {
    backend.kill();
  }
});

app.on("window-all-closed", () => {
  if (process.platform !== "darwin") app.quit();
});
