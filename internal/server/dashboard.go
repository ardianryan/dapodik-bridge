package server

import (
	"html"
	"net/http"
	"strconv"

	"github.com/ardianryan/dapodik-bridge/internal/config"
)

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(dashboardHTML(s.cfg, config.AppVersion)))
}

func dashboardHTML(cfg *config.Config, version string) string {
	return `<!DOCTYPE html>
<html lang="id" class="dark">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Dapodik Bridge - Dashboard</title>
  <script src="https://cdn.tailwindcss.com"></script>
  <script>
    tailwind.config = {
      darkMode: 'class',
      theme: {
        extend: {
          colors: {
            brand: {
              500: '#0284c7',
              600: '#0369a1',
            }
          }
        }
      }
    }
  </script>
</head>
<body class="min-h-screen flex flex-col bg-slate-950 text-slate-100 antialiased selection:bg-sky-500 selection:text-white">

  <!-- Top Navigation Header -->
  <header class="border-b border-slate-800 bg-slate-900 sticky top-0 z-40">
    <div class="max-w-5xl mx-auto px-4 sm:px-6 h-14 flex items-center justify-between">
      <div class="flex items-center gap-3">
        <div class="w-8 h-8 rounded-lg bg-sky-600 flex items-center justify-center text-white font-bold">
          <svg class="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <path d="M4 19L4 12C4 7.58172 7.58172 4 12 4C16.4183 4 20 7.58172 20 12L20 19"/>
            <path d="M4 12L20 12"/>
            <circle cx="12" cy="12" r="3"/>
          </svg>
        </div>
        <div class="flex items-center gap-2">
          <h1 class="font-semibold text-sm text-white">Dapodik Bridge</h1>
          <span class="px-2 py-0.5 rounded text-[11px] font-mono bg-slate-800 text-slate-300 border border-slate-700">v` + version + `</span>
        </div>
      </div>

      <!-- Quick Status Badge -->
      <div class="flex items-center gap-3">
        <div id="status-pill" class="flex items-center gap-2 px-2.5 py-1 rounded text-xs font-medium bg-emerald-950/60 text-emerald-400 border border-emerald-800">
          <span class="w-2 h-2 rounded-full bg-emerald-400"></span>
          <span id="status-pill-text">Memeriksa...</span>
        </div>
        <a href="https://github.com/ardianryan/dapodik-bridge" target="_blank" rel="noopener noreferrer" class="text-xs text-slate-400 hover:text-white px-2 py-1 rounded hover:bg-slate-800 transition-colors">
          GitHub
        </a>
      </div>
    </div>
  </header>

  <!-- Main Container -->
  <main class="flex-1 max-w-5xl mx-auto w-full px-4 sm:px-6 py-6 space-y-6">

    <!-- Status & Info Card -->
    <div class="bg-slate-900 border border-slate-800 rounded-xl p-6">
      <div class="flex flex-col md:flex-row items-center justify-between gap-6">
        
        <div class="space-y-2 text-center md:text-left">
          <div class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded text-xs font-medium bg-slate-800 text-slate-300 border border-slate-700">
            <svg class="w-3.5 h-3.5 text-sky-400" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z"/></svg>
            <span>Strict Read-Only Mode: <strong>Enforced</strong></span>
          </div>
          <h2 class="text-xl sm:text-2xl font-bold text-white tracking-tight">
            Dapodik Local PostgreSQL Bridge
          </h2>
          <p class="text-xs sm:text-sm text-slate-400 max-w-xl leading-relaxed">
            Menghubungkan aplikasi web sekolah ke database lokal Dapodik secara aman tanpa risiko penulisan yang merusak data validasi.
          </p>
          
          <div class="flex flex-wrap items-center justify-center md:justify-start gap-4 pt-2 text-xs text-slate-400 font-mono">
            <div>Port: <strong class="text-slate-200">` + strconv.Itoa(cfg.Port) + `</strong></div>
            <div>Target DB: <strong id="header-db-target" class="text-slate-200">` + html.EscapeString(cfg.DBHost) + `:` + strconv.Itoa(cfg.DBPort) + `</strong></div>
            <div>Database: <strong id="header-db-name" class="text-slate-200">` + html.EscapeString(cfg.DBName) + `</strong></div>
          </div>
        </div>

        <!-- Ping Test Button -->
        <div class="flex flex-col items-center gap-2 flex-shrink-0">
          <button 
            id="toggle-bridge-btn"
            onclick="triggerTestHealth()" 
            class="px-5 py-2.5 rounded-lg bg-sky-600 hover:bg-sky-500 text-white font-medium text-xs flex items-center gap-2 active:bg-sky-700 transition-colors"
            title="Klik untuk tes koneksi"
          >
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z"/>
            </svg>
            <span>Tes Koneksi</span>
          </button>
          <span id="ping-label" class="text-xs font-mono text-slate-400">Menghubungkan...</span>
        </div>

      </div>
    </div>

    <!-- Quick Action Bar -->
    <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
      <button onclick="triggerSyncNow()" class="bg-slate-900 border border-slate-800 hover:border-slate-700 p-4 rounded-xl flex flex-col items-start gap-2 transition-colors">
        <div class="w-7 h-7 rounded-md bg-sky-950 text-sky-400 flex items-center justify-center">
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"/></svg>
        </div>
        <div class="text-left">
          <h4 class="text-xs font-semibold text-white">Push Webhook</h4>
          <p class="text-[11px] text-slate-400">Kirim data ke cloud</p>
        </div>
      </button>

      <a href="/api/v1/health" target="_blank" class="bg-slate-900 border border-slate-800 hover:border-slate-700 p-4 rounded-xl flex flex-col items-start gap-2 transition-colors">
        <div class="w-7 h-7 rounded-md bg-emerald-950 text-emerald-400 flex items-center justify-center">
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>
        </div>
        <div class="text-left">
          <h4 class="text-xs font-semibold text-white">Healthcheck API</h4>
          <p class="text-[11px] text-slate-400">Status daemon & DB</p>
        </div>
      </a>

      <a href="/api/v1/schema/tables" target="_blank" class="bg-slate-900 border border-slate-800 hover:border-slate-700 p-4 rounded-xl flex flex-col items-start gap-2 transition-colors">
        <div class="w-7 h-7 rounded-md bg-purple-950 text-purple-400 flex items-center justify-center">
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 7v10c0 2 1 3 3 3h10c2 0 3-1 3-3V7c0-2-1-3-3-3H7C5 4 4 5 4 7z"/><path d="M9 12h6M9 16h6M9 8h6"/></svg>
        </div>
        <div class="text-left">
          <h4 class="text-xs font-semibold text-white">Schema Tables</h4>
          <p class="text-[11px] text-slate-400">Inspeksi tabel</p>
        </div>
      </a>

      <a href="/api/v1/pip" target="_blank" class="bg-slate-900 border border-slate-800 hover:border-slate-700 p-4 rounded-xl flex flex-col items-start gap-2 transition-colors">
        <div class="w-7 h-7 rounded-md bg-amber-950 text-amber-400 flex items-center justify-center">
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0zm6 3a2 2 0 11-4 0 2 2 0 014 0zM7 10a2 2 0 11-4 0 2 2 0 014 0z"/></svg>
        </div>
        <div class="text-left">
          <h4 class="text-xs font-semibold text-white">Data Bansos PIP</h4>
          <p class="text-[11px] text-slate-400">Penerima bantuan</p>
        </div>
      </a>
    </div>

    <!-- Official Dapodik WebService (5774) Proxy Settings -->
    <div class="bg-slate-900 border border-slate-800 rounded-xl p-5 space-y-4">
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2 pb-2 border-b border-slate-800">
        <div>
          <h3 class="font-semibold text-sm text-white">Pengaturan WebService Resmi Dapodik (Port 5774)</h3>
          <p class="text-[11px] text-slate-400">Disarankan untuk proxy batch e-Rapor (<code class="font-mono text-slate-300">POST /api/v1/rapor/push</code>) tanpa butuh password database PostgreSQL.</p>
        </div>
        <span id="ws-token-badge" class="px-2.5 py-1 rounded text-[11px] font-medium bg-slate-800 text-slate-300 border border-slate-700">
          Token: Memeriksa...
        </span>
      </div>

      <form id="ws-config-form" onsubmit="saveWSConfig(event)" class="grid grid-cols-1 sm:grid-cols-3 gap-3">
        <div>
          <label for="cfg-ws-url" class="block text-[11px] text-slate-400 mb-1">WebService URL</label>
          <input id="cfg-ws-url" type="url" value="` + html.EscapeString(cfg.DapodikWSURL) + `" placeholder="http://127.0.0.1:5774/WebService" required
            class="w-full px-3 py-1.5 rounded-lg bg-slate-950 border border-slate-700 text-xs text-white font-mono focus:outline-none focus:border-sky-500">
        </div>
        <div>
          <label for="cfg-ws-npsn" class="block text-[11px] text-slate-400 mb-1">NPSN Sekolah</label>
          <input id="cfg-ws-npsn" type="text" value="` + html.EscapeString(cfg.SchoolNPSN) + `" placeholder="20300001" required
            class="w-full px-3 py-1.5 rounded-lg bg-slate-950 border border-slate-700 text-xs text-white font-mono focus:outline-none focus:border-sky-500">
        </div>
        <div>
          <label for="cfg-ws-token" class="block text-[11px] text-slate-400 mb-1">Token WebService <span class="text-slate-500">(kosongkan jika tidak diganti)</span></label>
          <input id="cfg-ws-token" type="password" placeholder="Token dari Pengaturan WebService"
            class="w-full px-3 py-1.5 rounded-lg bg-slate-950 border border-slate-700 text-xs text-white font-mono focus:outline-none focus:border-sky-500">
        </div>

        <div class="sm:col-span-3 flex flex-wrap items-center justify-between gap-3 pt-1">
          <label class="inline-flex items-center gap-2 text-xs text-slate-300 cursor-pointer">
            <input id="cfg-ws-save-env" type="checkbox" checked class="rounded border-slate-600 bg-slate-950 text-sky-600 focus:ring-sky-500">
            <span>Simpan permanen ke file <code class="font-mono text-slate-400">.env</code> di folder aplikasi</span>
          </label>
          <div class="flex items-center gap-3">
            <span id="cfg-ws-status-msg" class="text-xs text-slate-400"></span>
            <button id="cfg-ws-save-btn" type="submit"
              class="px-4 py-1.5 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-medium transition-colors">
              Simpan &amp; Tes 5774
            </button>
          </div>
        </div>
      </form>
    </div>

    <!-- Database Connection Settings -->
    <div class="bg-slate-900 border border-slate-800 rounded-xl p-5 space-y-4">
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2 pb-2 border-b border-slate-800">
        <div>
          <h3 class="font-semibold text-sm text-white">Pengaturan Koneksi Database</h3>
          <p class="text-[11px] text-slate-400">Ganti port/database PostgreSQL Dapodik langsung dari sini tanpa perlu edit file <code class="font-mono text-slate-300">.env</code>.</p>
        </div>
        <div class="flex items-center gap-2">
          <button type="button" onclick="applyDBPreset(54532, 'dapodik_dasmen')" class="px-2.5 py-1 rounded text-[11px] font-medium bg-slate-800 hover:bg-slate-700 text-sky-400 border border-slate-700 transition-colors">
            Preset Dapodik (54532)
          </button>
          <button type="button" onclick="applyDBPreset(5432, 'dapodik_dasmen')" class="px-2.5 py-1 rounded text-[11px] font-medium bg-slate-800 hover:bg-slate-700 text-slate-300 border border-slate-700 transition-colors">
            Preset Default (5432)
          </button>
        </div>
      </div>

      <form id="db-config-form" onsubmit="saveDBConfig(event)" class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-3">
        <div>
          <label for="cfg-db-host" class="block text-[11px] text-slate-400 mb-1">Host</label>
          <input id="cfg-db-host" type="text" value="` + html.EscapeString(cfg.DBHost) + `" required
            class="w-full px-3 py-1.5 rounded-lg bg-slate-950 border border-slate-700 text-xs text-white font-mono focus:outline-none focus:border-sky-500">
        </div>
        <div>
          <label for="cfg-db-port" class="block text-[11px] text-slate-400 mb-1">Port</label>
          <input id="cfg-db-port" type="number" min="1" max="65535" value="` + strconv.Itoa(cfg.DBPort) + `" required
            class="w-full px-3 py-1.5 rounded-lg bg-slate-950 border border-slate-700 text-xs text-white font-mono focus:outline-none focus:border-sky-500">
        </div>
        <div>
          <label for="cfg-db-name" class="block text-[11px] text-slate-400 mb-1">Nama Database</label>
          <input id="cfg-db-name" type="text" list="db-name-options" value="` + html.EscapeString(cfg.DBName) + `" required
            class="w-full px-3 py-1.5 rounded-lg bg-slate-950 border border-slate-700 text-xs text-white font-mono focus:outline-none focus:border-sky-500">
          <datalist id="db-name-options">
            <option value="dapodik_dasmen"></option>
            <option value="pendataan"></option>
            <option value="dapodik"></option>
          </datalist>
        </div>
        <div>
          <label for="cfg-db-user" class="block text-[11px] text-slate-400 mb-1">User</label>
          <input id="cfg-db-user" type="text" value="` + html.EscapeString(cfg.DBUser) + `" required
            class="w-full px-3 py-1.5 rounded-lg bg-slate-950 border border-slate-700 text-xs text-white font-mono focus:outline-none focus:border-sky-500">
        </div>
        <div>
          <label for="cfg-db-pass" class="block text-[11px] text-slate-400 mb-1">Password <span class="text-slate-500">(opsional)</span></label>
          <input id="cfg-db-pass" type="password" placeholder="Auto fallback"
            class="w-full px-3 py-1.5 rounded-lg bg-slate-950 border border-slate-700 text-xs text-white font-mono focus:outline-none focus:border-sky-500">
        </div>

        <div class="sm:col-span-2 lg:col-span-5 flex flex-wrap items-center justify-between gap-3 pt-1">
          <label class="inline-flex items-center gap-2 text-xs text-slate-300 cursor-pointer">
            <input id="cfg-save-env" type="checkbox" checked class="rounded border-slate-600 bg-slate-950 text-sky-600 focus:ring-sky-500">
            <span>Simpan permanen ke file <code class="font-mono text-slate-400">.env</code> di folder aplikasi</span>
          </label>
          <div class="flex items-center gap-3">
            <span id="cfg-status-msg" class="text-xs text-slate-400"></span>
            <button id="cfg-save-btn" type="submit"
              class="px-4 py-1.5 rounded-lg bg-sky-600 hover:bg-sky-500 text-white text-xs font-medium transition-colors">
              Simpan &amp; Hubungkan
            </button>
          </div>
        </div>
      </form>
    </div>

    <!-- Telemetry & Logs -->
    <div class="grid grid-cols-1 md:grid-cols-2 gap-6">

      <!-- Left: Endpoint Explorer -->
      <div class="bg-slate-900 border border-slate-800 rounded-xl p-5 space-y-3">
        <div class="flex items-center justify-between pb-2 border-b border-slate-800">
          <h3 class="font-semibold text-xs text-slate-200">
            Daftar Endpoint REST API
          </h3>
          <span class="text-[11px] font-mono text-slate-500">v1</span>
        </div>

        <div class="space-y-1.5 text-xs font-mono">
          <div class="p-2 rounded bg-slate-950 border border-slate-800/80 flex items-center justify-between">
            <span class="text-emerald-400 font-semibold">GET <span class="text-slate-200">/api/v1/health</span></span>
            <span class="text-[11px] text-slate-500 font-sans">Status daemon</span>
          </div>
          <div class="p-2 rounded bg-slate-950 border border-slate-800/80 flex items-center justify-between">
            <span class="text-emerald-400 font-semibold">GET <span class="text-slate-200">/api/v1/kesejahteraan</span></span>
            <span class="text-[11px] text-slate-500 font-sans">PIP, KIP, PKH, KKS</span>
          </div>
          <div class="p-2 rounded bg-slate-950 border border-slate-800/80 flex items-center justify-between">
            <span class="text-emerald-400 font-semibold">GET <span class="text-slate-200">/api/v1/rapor</span></span>
            <span class="text-[11px] text-slate-500 font-sans">Nilai per semester</span>
          </div>
          <div class="p-2 rounded bg-slate-950 border border-slate-800/80 flex items-center justify-between">
            <span class="text-emerald-400 font-semibold">GET <span class="text-slate-200">/api/v1/siswa/komprehensif</span></span>
            <span class="text-[11px] text-slate-500 font-sans">Data periodik & ortu</span>
          </div>
          <div class="p-2 rounded bg-slate-950 border border-slate-800/80 flex items-center justify-between">
            <span class="text-emerald-400 font-semibold">GET <span class="text-slate-200">/api/v1/gtk/lengkap</span></span>
            <span class="text-[11px] text-slate-500 font-sans">Guru & Tenaga Kependidikan</span>
          </div>
          <div class="p-2 rounded bg-slate-950 border border-slate-800/80 flex items-center justify-between">
            <span class="text-sky-400 font-semibold">POST <span class="text-slate-200">/api/v1/sync/push</span></span>
            <span class="text-[11px] text-slate-500 font-sans">Trigger Webhook Push</span>
          </div>
        </div>
      </div>

      <!-- Right: Realtime Console Logs -->
      <div class="bg-slate-900 border border-slate-800 rounded-xl p-5 space-y-3 flex flex-col">
        <div class="flex items-center justify-between pb-2 border-b border-slate-800">
          <h3 class="font-semibold text-xs text-slate-200">Live Console Logs</h3>
          <button onclick="clearLogs()" class="text-[11px] text-slate-400 hover:text-white px-2 py-0.5 rounded bg-slate-800 transition-colors">Clear</button>
        </div>

        <div id="terminal-logs" class="flex-1 bg-slate-950 rounded-lg p-3 font-mono text-[11px] leading-relaxed text-slate-300 space-y-1 overflow-y-auto max-h-[240px] border border-slate-800">
          <div class="text-slate-500">// Dapodik Bridge v` + version + ` daemon online.</div>
          <div class="text-sky-400">[INFO] Listening on http://localhost:` + strconv.Itoa(cfg.Port) + `</div>
          <div class="text-emerald-400">[INFO] Strict read-only transaction mode active.</div>
        </div>
      </div>

    </div>

  </main>

  <!-- Footer -->
  <footer class="border-t border-slate-800 py-4 text-center text-xs text-slate-500 mt-auto">
    <p>Dapodik Read-Only Bridge Daemon • Lisensi MIT-NC • SMAN 1 Gedeg & Ryan Ardian</p>
  </footer>

  <!-- Interactivity Script -->
  <script>
    function addLog(message, type = 'info') {
      const term = document.getElementById('terminal-logs');
      const timeStr = new Date().toLocaleTimeString();
      const div = document.createElement('div');
      
      let colorClass = 'text-slate-300';
      if (type === 'success') colorClass = 'text-emerald-400';
      if (type === 'warn') colorClass = 'text-amber-400';
      if (type === 'error') colorClass = 'text-rose-400';
      
      div.className = colorClass;
      div.textContent = '[' + timeStr + '] ' + message;
      term.appendChild(div);
      term.scrollTop = term.scrollHeight;
    }

    function clearLogs() {
      const term = document.getElementById('terminal-logs');
      term.innerHTML = '<div class="text-slate-500">// Log cleared.</div>';
    }

    async function triggerTestHealth() {
      const pingLabel = document.getElementById('ping-label');
      const statusPill = document.getElementById('status-pill');
      const statusPillText = document.getElementById('status-pill-text');
      
      pingLabel.textContent = 'Pinging...';
      const start = performance.now();
      
      try {
        const res = await fetch('/api/v1/health');
        const end = performance.now();
        const duration = Math.round(end - start);
        const data = await res.json();
        
        if (data.data && data.data.database_host) {
          const targetEl = document.getElementById('header-db-target');
          if (targetEl) targetEl.textContent = data.data.database_host;
        }
        if (data.data && data.data.database_name) {
          const nameEl = document.getElementById('header-db-name');
          if (nameEl) nameEl.textContent = data.data.database_name;
        }

        if (data.data && data.data.database_up) {
          pingLabel.textContent = 'Active (' + duration + ' ms)';
          pingLabel.className = 'text-xs font-mono text-emerald-400 font-medium';
          statusPill.className = 'flex items-center gap-2 px-2.5 py-1 rounded text-xs font-medium bg-emerald-950/60 text-emerald-400 border border-emerald-800';
          statusPillText.textContent = 'Connected';
          addLog('Healthcheck OK (' + duration + 'ms): DB connected at ' + data.data.database_host + ' / ' + data.data.database_name, 'success');
        } else {
          pingLabel.textContent = 'Bridge UP, DB Standby';
          pingLabel.className = 'text-xs font-mono text-amber-400 font-medium';
          statusPill.className = 'flex items-center gap-2 px-2.5 py-1 rounded text-xs font-medium bg-amber-950/60 text-amber-400 border border-amber-800';
          statusPillText.textContent = 'Degraded';
          addLog('Bridge is running, awaiting PostgreSQL connection at ' + (data.data?.database_host || '127.0.0.1:5432'), 'warn');
        }
      } catch (err) {
        pingLabel.textContent = 'Offline';
        pingLabel.className = 'text-xs font-mono text-rose-400 font-medium';
        addLog('Healthcheck request failed: ' + err.message, 'error');
      }
    }

    function applyDBPreset(port, dbName) {
      document.getElementById('cfg-db-port').value = port;
      if (dbName) document.getElementById('cfg-db-name').value = dbName;
      addLog('Preset dipilih: port ' + port + (dbName ? ', database ' + dbName : ''), 'info');
    }

    async function loadDBConfig() {
      try {
        const res = await fetch('/api/v1/config/db');
        if (!res.ok) return;
        const json = await res.json();
        const d = json.data;
        if (!d) return;
        if (d.db_host) document.getElementById('cfg-db-host').value = d.db_host;
        if (d.db_port) document.getElementById('cfg-db-port').value = d.db_port;
        if (d.db_name) document.getElementById('cfg-db-name').value = d.db_name;
        if (d.db_user) document.getElementById('cfg-db-user').value = d.db_user;
      } catch (_) {}
    }

    async function saveDBConfig(e) {
      e.preventDefault();
      const btn = document.getElementById('cfg-save-btn');
      const msg = document.getElementById('cfg-status-msg');
      btn.disabled = true;
      btn.textContent = 'Menghubungkan...';
      msg.textContent = '';
      msg.className = 'text-xs text-slate-400';

      const payload = {
        db_host: document.getElementById('cfg-db-host').value.trim(),
        db_port: parseInt(document.getElementById('cfg-db-port').value, 10),
        db_name: document.getElementById('cfg-db-name').value.trim(),
        db_user: document.getElementById('cfg-db-user').value.trim(),
        db_password: document.getElementById('cfg-db-pass').value,
        save_to_env: document.getElementById('cfg-save-env').checked
      };

      try {
        const res = await fetch('/api/v1/config/db', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(payload)
        });
        const json = await res.json();
        if (res.ok && json.success) {
          const d = json.data || {};
          msg.textContent = 'Terhubung ke ' + d.db_host + ':' + d.db_port + '/' + d.db_name + (d.saved_to_env ? ' (disimpan ke .env)' : '');
          msg.className = 'text-xs text-emerald-400';
          addLog('Database connected: ' + d.db_host + ':' + d.db_port + '/' + d.db_name, 'success');
        } else {
          const errText = json.error || json.message || 'Koneksi gagal';
          msg.textContent = 'Gagal: ' + errText;
          msg.className = 'text-xs text-rose-400';
          addLog('DB reconnect failed: ' + errText, 'error');
        }
        await triggerTestHealth();
      } catch (err) {
        msg.textContent = 'Error: ' + err.message;
        msg.className = 'text-xs text-rose-400';
        addLog('Request config/db gagal: ' + err.message, 'error');
      } finally {
        btn.disabled = false;
        btn.textContent = 'Simpan & Hubungkan';
      }
    }

    async function triggerSyncNow() {
      addLog('Triggering manual push webhook...', 'info');
      try {
        const res = await fetch('/api/v1/sync/push?type=welfare', { method: 'POST' });
        const data = await res.json();
        addLog('Webhook push response: ' + JSON.stringify(data.data || data.message || 'Done'), 'success');
      } catch (err) {
        addLog('Sync webhook failed: ' + err.message, 'error');
      }
    }

    async function loadWSConfig() {
      try {
        const res = await fetch('/api/v1/config/ws');
        if (!res.ok) return;
        const json = await res.json();
        const d = json.data;
        if (!d) return;
        if (d.dapodik_ws_url) document.getElementById('cfg-ws-url').value = d.dapodik_ws_url;
        if (d.school_npsn) document.getElementById('cfg-ws-npsn').value = d.school_npsn;
        const badge = document.getElementById('ws-token-badge');
        if (badge) {
          badge.textContent = d.token_configured ? 'Token: Terpasang' : 'Token: Belum diatur';
          badge.className = d.token_configured
            ? 'px-2.5 py-1 rounded text-[11px] font-medium bg-emerald-950/60 text-emerald-400 border border-emerald-800'
            : 'px-2.5 py-1 rounded text-[11px] font-medium bg-amber-950/60 text-amber-400 border border-amber-800';
        }
      } catch (_) {}
    }

    async function saveWSConfig(e) {
      e.preventDefault();
      const btn = document.getElementById('cfg-ws-save-btn');
      const msg = document.getElementById('cfg-ws-status-msg');
      btn.disabled = true;
      btn.textContent = 'Menguji 5774...';
      msg.textContent = '';
      msg.className = 'text-xs text-slate-400';

      const payload = {
        dapodik_ws_url: document.getElementById('cfg-ws-url').value.trim(),
        school_npsn: document.getElementById('cfg-ws-npsn').value.trim(),
        dapodik_ws_token: document.getElementById('cfg-ws-token').value.trim(),
        save_to_env: document.getElementById('cfg-ws-save-env').checked
      };

      try {
        const res = await fetch('/api/v1/config/ws', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(payload)
        });
        const json = await res.json();
        if (res.ok && json.success) {
          const d = json.data || {};
          document.getElementById('cfg-ws-token').value = '';
          if (d.webservice_up) {
            msg.textContent = 'WebService 5774 terhubung OK' + (d.saved_to_env ? ' (disimpan ke .env)' : '');
            msg.className = 'text-xs text-emerald-400';
            addLog('WebService 5774 connected OK (NPSN ' + d.school_npsn + ')', 'success');
          } else if (d.webservice_error) {
            msg.textContent = 'Tersimpan, namun tes 5774 gagal: ' + d.webservice_error;
            msg.className = 'text-xs text-amber-400';
            addLog('WebService 5774 test warning: ' + d.webservice_error, 'warn');
          } else {
            msg.textContent = 'Konfigurasi tersimpan' + (d.saved_to_env ? ' ke .env' : '');
            msg.className = 'text-xs text-emerald-400';
          }
          await loadWSConfig();
        } else {
          const errText = json.error || json.message || 'Gagal menyimpan';
          msg.textContent = 'Gagal: ' + errText;
          msg.className = 'text-xs text-rose-400';
          addLog('Save WS config failed: ' + errText, 'error');
        }
      } catch (err) {
        msg.textContent = 'Error: ' + err.message;
        msg.className = 'text-xs text-rose-400';
      } finally {
        btn.disabled = false;
        btn.textContent = 'Simpan & Tes 5774';
      }
    }

    document.addEventListener('DOMContentLoaded', () => {
      loadWSConfig();
      loadDBConfig();
      triggerTestHealth();
    });
  </script>
</body>
</html>`
}
