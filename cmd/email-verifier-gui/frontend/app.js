const backend = window.go.main.App;
const element = (id) => document.getElementById(id);
const STATUSES = ["valid", "invalid", "risky", "unknown"];
const SAVED_FIELDS = ["helo", "sender"];

const REASONS = {
  bad_syntax: "Not a valid address",
  domain_no_mail: "Domain does not accept mail",
  mailbox_not_found: "Mailbox does not exist",
  mailbox_disabled: "Mailbox is disabled",
  mailbox_full: "Mailbox is full",
  catch_all: "Domain accepts every address",
  catch_all_unverified: "Accepted, but the domain may accept every address",
  disposable: "Disposable address",
  mailbox_accepted: "Mail server accepts this address",
  blocked: "Mail server refused this checker",
  provider_paused: "Paused after repeated refusals",
  temporary_failure: "Mail server asked to try later",
  timeout: "Mail server did not answer in time",
  connection_failed: "Could not reach the mail server",
  unsafe_mail_server: "Mail server has no public address",
  dns_failure: "Domain lookup failed",
  unsupported_address: "Address type is not supported",
  smtp_not_checked: "Domain accepts mail; mailbox not checked",
  unrecognised_reply: "Mail server gave an unclear answer",
};

let counts = {};
let unreachable = 0;

function showMessage(text, isError = false) {
  element("message").textContent = text;
  element("message").classList.toggle("error", isError);
}

function summary() {
  return STATUSES.filter((status) => counts[status]).map((status) => `${counts[status]} ${status}`).join(", ");
}

function notesFor({ suggestion, flags }) {
  const notes = [];
  if (suggestion) notes.push(`Did you mean ${suggestion}?`);
  if (flags.role) notes.push("Shared role address");
  if (flags.disposable) notes.push("Disposable domain");
  return notes.join(" · ");
}

function addResult(result) {
  counts[result.status] = (counts[result.status] ?? 0) + 1;
  if (result.reason === "connection_failed") unreachable++;
  const row = element("results").insertRow();
  const cells = [result.email, result.status, REASONS[result.reason] ?? result.reason, notesFor(result)];
  for (const text of cells) row.insertCell().textContent = text;
  row.cells[1].className = result.status;
  if (result.smtp_reply) row.cells[2].title = result.smtp_reply;
  showMessage(`Checking: ${summary()}`);
}

function setRunning(isRunning) {
  element("check").disabled = isRunning;
  element("stop").hidden = !isRunning;
  element("export").disabled = isRunning || element("results").rows.length === 0;
}

function clearResults() {
  counts = {};
  unreachable = 0;
  element("results").replaceChildren();
  element("empty").hidden = true;
}

function showFinished() {
  const total = element("results").rows.length;
  const isPortBlocked = total > 0 && unreachable === total;
  showMessage(isPortBlocked ? "No mail server could be reached. This network may block port 25." : summary(), isPortBlocked);
}

const isFast = () => document.querySelector("[name=mode]:checked").value === "fast";

async function runCheck(event) {
  event.preventDefault();
  clearResults();
  setRunning(true);
  showMessage("Checking…");
  try {
    await backend.Check({
      text: element("addresses").value,
      fast: isFast(),
      helo: element("helo").value.trim(),
      sender: element("sender").value.trim(),
    });
    showFinished();
  } catch (error) {
    showMessage(error.message ?? String(error), true);
  } finally {
    setRunning(false);
    element("empty").hidden = element("results").rows.length > 0;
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

for (const id of SAVED_FIELDS) {
  element(id).value = localStorage.getItem(id) ?? "";
  element(id).addEventListener("change", () => localStorage.setItem(id, element(id).value));
}
for (const choice of document.querySelectorAll("[name=mode]")) {
  choice.addEventListener("change", () => { element("server").hidden = isFast(); });
}
window.runtime.EventsOn("result", addResult);
element("form").addEventListener("submit", runCheck);
element("stop").addEventListener("click", () => backend.Stop());
element("export").addEventListener("click", exportResults);
