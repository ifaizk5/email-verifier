const backend = window.go.main.App;
const element = (id) => document.getElementById(id);

const STATUS_LABELS = { valid: "Valid", invalid: "Invalid", risky: "Risky", unknown: "Unknown" };
const SAVED_FIELDS = ["helo", "sender"];
const COUNT_DELAY_MS = 150;
const MAX_REPLY_LENGTH = 120;

let explanations = { statuses: {}, reasons: {} };
let results = [];
let counts = {};
let filter = "all";
let total = 0;
let isRunning = false;
let countTimer;

function showMessage(text, isError = false) {
  element("message").textContent = text;
  element("message").classList.toggle("error", isError);
}

const plural = (count) => `${count} ${count === 1 ? "address" : "addresses"}`;
const isShown = (result) => filter === "all" || result.status === filter;

// ---- Input ----

async function updateCount() {
  total = await backend.Count(element("addresses").value);
  if (isRunning) return;
  element("check").disabled = total === 0;
  element("check").textContent = total > 0 ? `Check ${plural(total)}` : "Check addresses";
}

function scheduleCount() {
  clearTimeout(countTimer);
  countTimer = setTimeout(updateCount, COUNT_DELAY_MS);
}

async function loadFile(file) {
  if (!file) return;
  element("addresses").value = await file.text();
  await updateCount();
  showMessage(total > 0 ? `Found ${plural(total)} in ${file.name}` : `No addresses found in ${file.name}`, total === 0);
}

// ---- Connection ----

function describeNetwork({ canReachMailServers, hasReverseDNS }) {
  if (element("fast").checked) {
    return ["Quick check", "Mailboxes are not checked. Turn off “Quick check only” in Settings to check them.", ""];
  }
  if (!canReachMailServers && !element("helo").value) {
    return ["Quick check only", "This network blocks port 25, which is needed to ask whether a mailbox exists. Spelling and domains are still checked. Another network or a server may allow it.", "limited"];
  }
  if (!hasReverseDNS && !element("helo").value) {
    return ["Full check ready", "Mailboxes can be checked. This connection has no confirmed hostname, so some mail servers may refuse to answer.", "ready"];
  }
  return ["Full check ready", "This network can ask mail servers whether each mailbox exists. Mail servers will see your IP address, but no email is sent.", "ready"];
}

async function showNetwork() {
  const [label, tip, state] = describeNetwork(await backend.Network());
  element("network-text").textContent = label;
  element("network-tip").dataset.tip = tip;
  element("network").className = state;
  element("retry").hidden = state !== "limited";
}

async function retryNetwork() {
  element("retry").hidden = true;
  element("network-text").textContent = "Checking your connection…";
  await backend.ForgetNetwork();
  await showNetwork();
}

// ---- Results ----

function addBadge(cell, status) {
  const badge = document.createElement("span");
  badge.className = `badge ${status}`;
  badge.textContent = STATUS_LABELS[status];
  badge.dataset.tip = explanations.statuses[status];
  cell.append(badge);
}

function shorten(reply) {
  const line = reply.replace(/\s+/g, " ");
  return line.length > MAX_REPLY_LENGTH ? `${line.slice(0, MAX_REPLY_LENGTH)}…` : line;
}

function addReason(cell, { reason, smtp_reply: reply }) {
  const { title, detail } = explanations.reasons[reason];
  const text = document.createElement("span");
  text.className = "hint";
  text.textContent = title;
  text.dataset.tip = reply ? `${detail}\n\nMail server said: ${shorten(reply)}` : detail;
  cell.append(text);
}

function addNotes(cell, { suggestion, flags }) {
  const notes = [
    suggestion && [`Did you mean ${suggestion}?`, "The domain looks like a common typo."],
    flags.role && ["Shared inbox", "Addresses such as info@ or sales@ usually reach a team, not one person."],
    flags.disposable && ["Temporary email", "This domain provides short-lived mailboxes."],
  ].filter(Boolean);
  for (const [label, tip] of notes) {
    const note = document.createElement("span");
    note.className = "hint note";
    note.textContent = label;
    note.dataset.tip = tip;
    cell.append(note);
  }
}

function addRow(result) {
  const row = element("results").insertRow();
  row.dataset.status = result.status;
  row.hidden = !isShown(result);
  row.insertCell().textContent = result.email;
  addBadge(row.insertCell(), result.status);
  addReason(row.insertCell(), result);
  addNotes(row.insertCell(), result);
}

const countOf = (status) => status === "all" ? results.length : counts[status] ?? 0;

function updateFilters() {
  for (const button of element("filters").children) {
    const { status } = button.dataset;
    button.lastChild.textContent = countOf(status);
    button.setAttribute("aria-pressed", status === filter);
  }
  element("none").hidden = countOf(filter) > 0 || results.length === 0;
}

function selectFilter(status) {
  filter = status;
  for (const row of element("results").rows) row.hidden = !isShown({ status: row.dataset.status });
  updateFilters();
}

function createFilters() {
  const labels = { all: "All", ...STATUS_LABELS };
  for (const [status, label] of Object.entries(labels)) {
    const button = document.createElement("button");
    button.type = "button";
    button.dataset.status = status;
    button.dataset.tip = explanations.statuses[status] ?? "Shows every result.";
    button.append(`${label} `, document.createElement("b"));
    button.addEventListener("click", () => selectFilter(status));
    element("filters").append(button);
  }
}

function createGuide() {
  for (const [status, label] of Object.entries(STATUS_LABELS)) {
    const term = document.createElement("dt");
    const badge = document.createElement("span");
    badge.className = `badge ${status}`;
    badge.textContent = label;
    term.append(badge);
    const meaning = document.createElement("dd");
    meaning.textContent = explanations.statuses[status];
    element("meanings").append(term, meaning);
  }
}

function addResult(result) {
  results.push(result);
  counts[result.status] = countOf(result.status) + 1;
  addRow(result);
  updateFilters();
  element("progress").value = results.length;
  showMessage(`${results.length} of ${element("progress").max} checked`);
}

// ---- Actions ----

function setRunning(running) {
  isRunning = running;
  element("check").disabled = running;
  element("stop").hidden = !running;
  element("progress").hidden = !running;
  element("export").disabled = running;
}

function startResults() {
  results = [];
  counts = {};
  element("results").replaceChildren();
  selectFilter("all");
  element("guide").hidden = true;
  element("output").hidden = false;
  element("progress").max = total;
  element("progress").value = 0;
}

function showFinished() {
  const expected = element("progress").max;
  const isStopped = results.length < expected;
  showMessage(isStopped ? `Stopped after ${results.length} of ${expected}` : `Done: ${plural(results.length)} checked`);
}

async function runCheck(event) {
  event.preventDefault();
  if (isRunning) return;
  await updateCount();
  if (total === 0) return;
  startResults();
  setRunning(true);
  showMessage("Starting…");
  try {
    await backend.Check({
      text: element("addresses").value,
      fast: element("fast").checked,
      helo: element("helo").value.trim(),
      sender: element("sender").value.trim(),
    });
    showFinished();
  } catch (error) {
    showMessage(error.message ?? String(error), true);
  } finally {
    setRunning(false);
    await updateCount();
  }
}

async function exportResults() {
  try {
    const path = await backend.Export();
    if (path) showMessage(`Saved to ${path}`);
  } catch (error) {
    showMessage(error.message ?? String(error), true);
  }
}

async function copyShown() {
  const shown = results.filter(isShown).map((result) => result.email);
  await window.runtime.ClipboardSetText(shown.join("\n"));
  showMessage(`Copied ${plural(shown.length)}`);
}

// ---- Start ----

function restoreSettings() {
  for (const id of SAVED_FIELDS) {
    element(id).value = localStorage.getItem(id) ?? "";
    element(id).addEventListener("change", () => localStorage.setItem(id, element(id).value.trim()));
  }
  element("fast").checked = localStorage.getItem("fast") === "true";
  element("fast").addEventListener("change", () => localStorage.setItem("fast", element("fast").checked));
  for (const id of ["fast", "helo"]) element(id).addEventListener("change", showNetwork);
}

function acceptDrops() {
  document.addEventListener("dragover", (event) => event.preventDefault());
  document.addEventListener("drop", (event) => {
    event.preventDefault();
    loadFile(event.dataTransfer.files[0]);
  });
}

async function start() {
  restoreSettings();
  acceptDrops();
  explanations = await backend.Explanations();
  createFilters();
  createGuide();
  window.runtime.EventsOn("result", addResult);
  element("addresses").addEventListener("input", scheduleCount);
  element("form").addEventListener("submit", runCheck);
  element("stop").addEventListener("click", () => backend.Stop());
  element("open").addEventListener("click", () => element("file").click());
  element("file").addEventListener("change", async ({ target }) => {
    await loadFile(target.files[0]);
    target.value = "";
  });
  element("retry").addEventListener("click", retryNetwork);
  element("copy").addEventListener("click", copyShown);
  element("export").addEventListener("click", exportResults);
  await showNetwork();
}

start();
