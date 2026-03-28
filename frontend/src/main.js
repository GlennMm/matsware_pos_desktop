import { EventsOn } from '../wailsjs/runtime/runtime.js';
import {
  GetDiscoveredURL,
  GetTerminalState,
  RegisterTerminal,
  Rediscover,
} from '../wailsjs/go/main/App.js';

const STORAGE_KEY = 'matsware_server_url';
const TIMEOUT_MS  = 20_000;
const DEFAULT_API_PORT = 80;

// ── DOM references ───────────────────────────────────────────────────────────

const discoveryArea    = document.getElementById('discovery-area');
const spinnerEl        = document.getElementById('spinner');
const statusEl         = document.getElementById('status-text');
const manualForm       = document.getElementById('manual-form');
const savedBanner      = document.getElementById('saved-banner');
const savedUrlEl       = document.getElementById('saved-url');
const registeringArea  = document.getElementById('registering-area');
const pendingArea      = document.getElementById('pending-area');
const pendingTillId    = document.getElementById('pending-till-id');
const errorArea        = document.getElementById('error-area');
const errorText        = document.getElementById('error-text');
const retryBtn         = document.getElementById('retry-btn');
const hintText         = document.getElementById('hint-text');
const infoOverlay      = document.getElementById('terminal-info-overlay');

// ── Show/hide helpers (use inline style for reliability in dev mode) ─────────

function show(el) { if (el) el.style.display = ''; }
function hide(el) { if (el) el.style.display = 'none'; }

// ── State machine ────────────────────────────────────────────────────────────

const State = Object.freeze({
  DISCOVERING:  'discovering',
  REGISTERING:  'registering',
  PENDING:      'pending',
  ACTIVE:       'active',
  ERROR:        'error',
});

let currentState = null;
let timeoutId    = null;

function hideAll() {
  [discoveryArea, registeringArea, pendingArea, errorArea, manualForm, savedBanner, hintText]
    .forEach(hide);
}

function setState(newState, data = {}) {
  currentState = newState;
  hideAll();

  switch (newState) {
    case State.DISCOVERING:
      show(discoveryArea);
      show(hintText);
      spinnerEl.style.display = '';
      statusEl.textContent = 'Discovering MATSware POS server on your network...';
      break;

    case State.REGISTERING:
      show(registeringArea);
      break;

    case State.PENDING:
      show(pendingArea);
      if (data.tillId) pendingTillId.textContent = data.tillId;
      break;

    case State.ACTIVE:
      navigateTo(data.adminUrl);
      break;

    case State.ERROR:
      show(errorArea);
      errorText.textContent = data.message || 'An error occurred.';
      break;
  }
}

// ── Helpers ──────────────────────────────────────────────────────────────────

function saveURL(url) {
  try { localStorage.setItem(STORAGE_KEY, url); } catch { /* quota / private */ }
}

function navigateTo(url) {
  saveURL(url);
  window.location.href = url;
}

function deriveApiUrl(adminUrl) {
  // Fallback: assume API is on same origin as admin
  try {
    const u = new URL(adminUrl);
    return `${u.protocol}//${u.host}`;
  } catch {
    return adminUrl;
  }
}

function startDiscoveryTimeout() {
  clearTimeout(timeoutId);
  timeoutId = setTimeout(() => {
    if (currentState === State.DISCOVERING) {
      showManualForm();
    }
  }, TIMEOUT_MS);
}

function showManualForm() {
  show(discoveryArea);
  spinnerEl.style.display = 'none';
  statusEl.textContent = 'Server not found automatically.';
  show(manualForm);
  show(hintText);
}

// ── Discovery → Registration flow ───────────────────────────────────────────

async function onDiscovered(adminUrl, apiUrl) {
  if (currentState !== State.DISCOVERING) return;
  clearTimeout(timeoutId);

  const serverUrl = apiUrl || deriveApiUrl(adminUrl);

  setState(State.REGISTERING);
  const error = await RegisterTerminal(serverUrl, adminUrl);
  if (error) {
    setState(State.ERROR, { message: error });
  }
  // Success is handled by Go events: terminal:registered or terminal:activated.
}

// ── Initialisation ──────────────────────────────────────────────────────────

async function init() {
  // Check if we already have a saved terminal state (from a previous session).
  const stateJson = await GetTerminalState();
  if (stateJson) {
    try {
      const state = JSON.parse(stateJson);
      if (state.status === 'active' && state.admin_url) {
        setState(State.ACTIVE, { adminUrl: state.admin_url });
        return;
      }
      if (state.status === 'registered' && state.server_url) {
        setState(State.PENDING, { tillId: state.till_id });
        // Go backend is already polling for activation.
        return;
      }
    } catch { /* corrupt state — fall through to discovery */ }
  }

  // No usable state — start discovery.
  setState(State.DISCOVERING);
  startDiscoveryTimeout();

  // Check if Go already discovered a server before the frontend loaded.
  const url = await GetDiscoveredURL();
  if (url) onDiscovered(url);
}

init();

// ── Event listeners from Go backend ─────────────────────────────────────────

EventsOn('server:discovered', (adminUrl, apiUrl) => {
  onDiscovered(adminUrl, apiUrl);
});

EventsOn('terminal:registered', (tillId) => {
  setState(State.PENDING, { tillId });
});

EventsOn('terminal:activated', (adminUrl) => {
  setState(State.ACTIVE, { adminUrl });
});

EventsOn('terminal:active', (adminUrl) => {
  setState(State.ACTIVE, { adminUrl });
});

EventsOn('terminal:pending', (tillId) => {
  setState(State.PENDING, { tillId });
});

EventsOn('terminal:decommissioned', () => {
  setState(State.ERROR, { message: 'This terminal has been decommissioned. Contact your administrator.' });
});

EventsOn('terminal:reset', () => {
  setState(State.DISCOVERING);
  startDiscoveryTimeout();
});

// ── Manual form ─────────────────────────────────────────────────────────────

manualForm.addEventListener('submit', (e) => {
  e.preventDefault();
  const host = document.getElementById('server-host').value.trim();
  if (host) {
    clearTimeout(timeoutId);
    onDiscovered(`http://${host}`);
  }
});

// ── Retry button ────────────────────────────────────────────────────────────

retryBtn.addEventListener('click', () => {
  setState(State.DISCOVERING);
  startDiscoveryTimeout();
  Rediscover();
});

// ── Menu action events ──────────────────────────────────────────────────────

EventsOn('discovery:restarted', () => {
  setState(State.DISCOVERING);
  startDiscoveryTimeout();
});

EventsOn('show:manual-form', () => {
  clearTimeout(timeoutId);
  setState(State.DISCOVERING);
  showManualForm();
});

EventsOn('server:forgotten', () => {
  try { localStorage.removeItem(STORAGE_KEY); } catch { /* ignore */ }
});

EventsOn('page:reload', () => {
  window.location.reload();
});

EventsOn('app:restart', () => {
  try { localStorage.removeItem(STORAGE_KEY); } catch { /* ignore */ }
  window.location.reload();
});

// ── Terminal info overlay ───────────────────────────────────────────────────

EventsOn('show:terminal-info', async () => {
  const content = document.getElementById('terminal-info-content');
  const stateJson = await GetTerminalState();
  if (stateJson) {
    try {
      const s = JSON.parse(stateJson);
      content.innerHTML = `
        <p><strong>Device ID:</strong> ${s.device_id || 'Unknown'}</p>
        <p><strong>Till ID:</strong> ${s.till_id || 'Not registered'}</p>
        <p><strong>Status:</strong> ${s.status || 'Unknown'}</p>
        <p><strong>Server:</strong> ${s.server_url || 'Not connected'}</p>
        <p><strong>Admin URL:</strong> ${s.admin_url || 'Not set'}</p>
        <p><strong>Registered:</strong> ${s.registered_at || 'Never'}</p>
        <p><strong>Activated:</strong> ${s.activated_at || 'Not yet'}</p>
        <p><strong>App Version:</strong> ${s.app_version || 'Unknown'}</p>
      `;
    } catch {
      content.innerHTML = '<p>Could not parse terminal state.</p>';
    }
  } else {
    content.innerHTML = '<p>No terminal state. Terminal has not been registered.</p>';
  }
  show(infoOverlay);
});

document.getElementById('close-info-btn').addEventListener('click', () => {
  hide(infoOverlay);
});

// ── Zoom controls ───────────────────────────────────────────────────────────

EventsOn('view:zoom-in', () => {
  document.body.style.zoom = (parseFloat(document.body.style.zoom || 1) + 0.1).toString();
});

EventsOn('view:zoom-out', () => {
  document.body.style.zoom = (parseFloat(document.body.style.zoom || 1) - 0.1).toString();
});

EventsOn('view:zoom-reset', () => {
  document.body.style.zoom = '1';
});
