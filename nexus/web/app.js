"use strict";

const $ = (id) => document.getElementById(id);
const model = { page: "overview", tab: "Tasks", project: null, overview: null, detail: null,
  renderKey: "", ticket: null, prefill: null, refreshBusy: false };
let token = location.hash.slice(1) || sessionStorage.getItem("nyra-session") || "";
if (location.hash) {
  sessionStorage.setItem("nyra-session", token);
  history.replaceState(null, "", "/");
}

function node(tag, name, ...children) {
  const block = document.createElement(tag);
  if (name) block.className = name;
  for (const child of children.flat()) {
    if (child !== null && child !== undefined) block.append(child);
  }
  return block;
}
const p = (message, name) => node("p", name, message);
const title = (message, level = "h2") => node(level, "", message);
const card = (...children) => node("section", "card", ...children);
const stateBadge = (value) => node("span", "state " + String(value || "").replace(/[^a-z]/g, ""), value || "Unknown");
const mono = (value) => node("span", "mono", value || "—");
const when = (seconds) => seconds ? new Date(seconds * 1000).toLocaleString() : "—";

function button(label, fn, name = "button", disabled = false) {
  const item = node("button", name, label);
  item.type = "button";
  item.disabled = disabled;
  item.addEventListener("click", async () => {
    try { await fn(); } catch (error) { notify(error.message, true); }
  });
  return item;
}

let toastTimer;
function notify(message, error = false) {
  const box = $("toast");
  box.className = "toast" + (error ? " error" : "");
  box.textContent = message;
  box.hidden = false;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { box.hidden = true; }, error ? 8500 : 3600);
}

async function api(path, data) {
  const headers = { Authorization: "Bearer " + token };
  const options = { headers };
  if (data !== undefined) {
    options.method = "POST";
    headers["Content-Type"] = "application/json";
    options.body = JSON.stringify(data);
  }
  const response = await fetch(path, options);
  const result = await response.json();
  if (!response.ok) throw new Error(result.error || "Request failed.");
  return result;
}

const projectAPI = (operation, data, id = model.project) =>
  api("/api/project/" + id + (operation ? "/" + operation : ""), data);

async function finishOperation(start) {
  for (;;) {
    await new Promise((resolve) => setTimeout(resolve, 750));
    const status = await api("/api/operation/" + start.operation);
    if (!status.done) continue;
    if (status.error) throw new Error(status.error);
    return status.value;
  }
}

function showDialog(label, ...body) {
  $("modal-title").textContent = label;
  $("modal-body").replaceChildren(...body);
  if (!$("modal").open) $("modal").showModal();
}
const close = () => $("modal").close();
$("close-modal").addEventListener("click", close);

function field(key, label, initial = "", kind = "text", opts = null, hint = "") {
  const control = node(opts ? "select" : (kind === "textarea" ? "textarea" : "input"), "");
  control.name = key;
  if (opts) {
    for (const [value, display] of opts) {
      const option = node("option", "", display);
      option.value = value;
      control.append(option);
    }
  } else if (control.tagName === "INPUT") {
    control.type = kind;
  }
  if (kind === "checkbox") {
    control.checked = !!initial;
    return node("label", "check", control, node("span", "", label));
  }
  if (kind === "number") control.step = "any";
  control.value = initial === undefined || initial === null ? "" : initial;
  control.autocomplete = "off";
  return node("label", "field", node("span", "", label), control, hint ? node("small", "", hint) : null);
}

function form(fields, label, submit) {
  const element = node("form", "", ...fields);
  const send = node("button", "button primary", label);
  send.type = "submit";
  element.append(node("div", "actions", send));
  element.addEventListener("submit", async (event) => {
    event.preventDefault();
    send.disabled = true;
    const values = {};
    for (const item of element.elements) {
      if (!item.name) continue;
      values[item.name] = item.type === "checkbox" ? item.checked
        : item.type === "number" ? (item.value === "" ? null : Number(item.value))
        : item.value;
    }
    try { await submit(values); } catch (error) { notify(error.message, true); } finally { send.disabled = false; }
  });
  return element;
}

function details(pairs) {
  return node("dl", "", pairs.map(([key, value]) => node("div", "", node("dt", "", key), node("dd", "", value ?? "—"))));
}
function header(label, ...actions) {
  return node("div", "card-head", title(label), node("div", "actions", ...actions));
}
function metric(label, value, note) {
  return node("section", "card metric", node("span", "metric-label", label),
    node("strong", "metric-value", value), node("span", "metric-note", note));
}
const gib = (value) => value === null || value === undefined ? "—" : (value / 1048576).toFixed(1) + " GiB";

async function navigate(page, ident = null, tab = "Tasks") {
  model.page = page;
  model.project = ident;
  model.tab = tab;
  model.detail = null;
  model.ticket = null;
  model.renderKey = "";
  draw();
  await refresh();
}

function drawNavigation() {
  const nav = [
    ["◈", "Overview", "overview"],
    ["◇", "Inference", "inference"],
    ["⚙", "System & setup", "setup"],
  ];
  $("nav").replaceChildren(...nav.map(([icon, label, page]) => {
    const item = button("", () => navigate(page), "nav-item" + (model.page === page ? " current" : ""));
    item.append(node("span", "nav-icon", icon), label);
    if (model.page === page) item.setAttribute("aria-current", "page");
    return item;
  }));
  const items = model.overview?.projects || [];
  $("project-menu").replaceChildren(...items.map((item) => {
    const link = button("", () => navigate("project", item.id), "nav-item" + (item.id === model.project ? " current" : ""));
    link.append(node("span", "signal" + (item.worker === "running" ? " online" : "")), node("span", "nav-project", item.name));
    return link;
  }));
}

async function refresh(force = false) {
  if (model.refreshBusy || !token) return;
  model.refreshBusy = true;
  try {
    model.overview = await api("/api/overview");
    const id = model.project;
    if (model.page === "project" && id) {
      const selected = await projectAPI("", undefined, id);
      if (model.project === id) model.detail = selected;
    }
    $("session-signal").classList.add("online");
    $("session-text").textContent = "Local session";
    $("add-project").disabled = !model.overview.worker_supported;
    const key = JSON.stringify([model.page, model.tab, model.page === "project" ? model.detail : model.overview]);
    if (force || key !== model.renderKey) {
      model.renderKey = key;
      draw();
    }
  } catch (error) {
    $("session-signal").classList.remove("online");
    $("session-text").textContent = "Console unavailable";
    if (force || !model.overview) {
      $("content").replaceChildren(card(title("Connect to your console", "h1"), p(error.message)));
    }
  } finally { model.refreshBusy = false; }
}

function addProject() {
  if (!model.overview?.worker_supported) return;
  showDialog("Add a project", p("Use a local Git repository and a separate directory of trusted tests."),
    node("div", "actions",
      button("Configure repository", () => projectForm(), "button primary"),
      button("Use existing config", () => registerForm()),
      button("Run workflow lab", () => runLab())));
}
function registerForm() {
  showDialog("Register existing project", form([
    field("name", "Project name"), field("config", "Path to existing nexus.toml"),
  ], "Register project", async (data) => {
    const result = await api("/api/register", data);
    close(); await navigate("project", result.id);
  }));
}
function modelFields(settings = {}) {
  const preferred = model.prefill || {};
  return [
    node("div", "form-grid",
      field("provider", "Provider", settings.provider || (preferred.url ? "openai-compatible" : "llama.cpp"), "text",
        [["llama.cpp", "llama.cpp"], ["openai-compatible", "OpenAI-compatible"]]),
      field("connection", "Connection", settings.connection || "loopback", "text",
        [["loopback", "Loopback"], ["wsl2-nat", "WSL2 NAT"]]),
    ),
    field("base_url", "Local API base URL", settings.base_url || preferred.url || "http://127.0.0.1:8080/v1"),
    field("model", "Default model ID", settings.models?.developer || preferred.id || "local-model"),
    field("reviewer", "Reviewer override", settings.models?.reviewer === settings.models?.developer ? "" : settings.models?.reviewer || ""),
    field("planner", "Planner override", settings.models?.planner === settings.models?.developer ? "" : settings.models?.planner || ""),
    field("proposer", "Proposer override", settings.models?.proposer === settings.models?.developer ? "" : settings.models?.proposer || ""),
    field("api_key_env", "Optional local bearer environment variable", settings.api_key_env || "", "text", null, "NEXUS_* variable name only. The value stays in the launcher environment."),
    field("structured", "Use constrained response schemas", settings.schema_mode, "checkbox"),
  ];
}
function modelPayload(data) {
  const { reviewer, planner, proposer, ...result } = data;
  result.roles = Object.fromEntries(Object.entries({reviewer, planner, proposer}).filter(([, value]) => value));
  return result;
}
function projectForm() {
  showDialog("Configure local repository", form([
    field("name", "Project name"), field("repo", "Absolute Git repository path"),
    field("checks", "Absolute path to trusted unittest checks", "", "text", null, "Place checks outside the repository. They execute against /project."),
    node("div", "form-grid", field("base_ref", "Initial Git ref", "HEAD"), field("writable", "Writable paths, comma separated", "src")),
    field("workflow", "Workflow", "classic", "text", [["classic", "Classic planning and review"], ["repair", "Exact-edit repair and review"]]),
    ...modelFields(),
  ], "Add project", async (values) => {
    const result = await api("/api/create", modelPayload(values));
    model.prefill = null;
    close(); await navigate("project", result.id);
    notify("Project added. Run safety checks before starting work.");
  }));
}
async function runLab() {
  const selected = await api("/api/demo", {});
  await projectAPI("start", {}, selected.id);
  close(); await navigate("project", selected.id);
  notify("Workflow lab started with the deterministic reference provider.");
}

function runtimeNotice() {
  if (model.overview.worker_supported) return null;
  return node("section", "card warning", title("Native management mode"), p(
    "Hardware and local models are visible here. Run the development console inside Linux or a configured WSL2 distribution to use the verified worktree sandbox."
  ));
}

function overview() {
  const h = model.overview.hardware;
  const gpu = h.gpus[0];
  const running = model.overview.projects.filter((item) => ["running", "pausing", "stopping"].includes(item.worker)).length;
  const list = model.overview.projects;
  const hero = node("section", "card hero",
    node("div", "hero-body", p("Workspace overview", "eyebrow"), title("Development workspace", "h1"),
      p("Manage local workers, checked commits and operator-approved frontier assistance."),
      node("div", "actions hero-actions",
        button("Add project", addProject, "button primary", !model.overview.worker_supported),
        button("Run workflow lab", runLab, "button secondary", !model.overview.worker_supported))),
    Object.assign(node("img", "hero-art"), { src: "/mark.svg", alt: "" }));
  const cards = node("div", "metrics",
    metric("CPU utilization", h.cpu_percent === null ? "—" : h.cpu_percent + "%", h.cpu_name),
    metric("Memory in use", h.ram_total_kib && h.ram_available_kib !== null ? gib(h.ram_total_kib - h.ram_available_kib) : "—", "Host total " + gib(h.ram_total_kib)),
    metric("GPU / VRAM", (gpu && gpu.used_mib !== null ? (gpu.used_mib / 1024).toFixed(1) + " GiB" : "—"), gpu ? gpu.name : "NVIDIA telemetry unavailable"),
    metric("Active project workers", String(running), list.length + " registered projects"));
  const projects = card(header("Projects"),
    list.length ? list.map((item) => node("div", "project-row",
      title(item.name, "h3"),
      node("div", "actions", stateBadge(item.worker), button("Open", () => navigate("project", item.id), "quiet"))))
      : node("div", "empty", title("No projects yet", "h3"), p("Add a repository or use the workflow lab to verify this machine.")));
  return [hero, runtimeNotice(), cards, node("div", "columns", projects,
    card(header("Runtime checks", button("Setup", () => navigate("setup"), "quiet")),
      ["git", "bwrap", "prlimit", "libseccomp"].map((item) => node("div", "tool-row",
        node("span", "", item), stateBadge(model.overview.tools[item] ? "ready" : "unavailable")))))];
}

async function discover() {
  await api("/api/discover", {});
  await refresh(true);
  notify("Local model discovery complete.");
}
function chooseModel(url, ids) {
  showDialog("Select an advertised model", p(url, "mono"), form([
    field("id", "Model", ids[0], "text", ids.map((id) => [id, id])),
  ], "Use this model", async (values) => {
    model.prefill = {url, id: values.id};
    projectForm();
  }));
}
function llamaSettings() {
  const profile = model.overview.owned_model.profile;
  showDialog("Start installed llama.cpp", p("The launcher uses a local executable and an already downloaded GGUF."),
    form([
      field("executable", "Path to llama-server executable", profile.executable || model.overview.tools["llama-server"] || ""),
      field("weights", "Path to GGUF file", profile.weights || ""),
      field("alias", "API model alias", profile.alias || "local-model"),
      node("div", "form-grid", field("port", "Loopback port", profile.port || 8080, "number"),
        field("threads", "CPU inference threads", profile.threads || 4, "number"),
        field("gpu_layers", "GPU offload layers", profile.gpu_layers || 0, "number"),
        field("context", "Context tokens", profile.context || 8192, "number")),
      field("confirm", "Launch this installed program and load the selected local model", false, "checkbox"),
    ], "Start llama.cpp", async (data) => {
      await api("/api/llama/start", data); close(); await refresh(true);
      notify("Model process starting. Review its log or discover again when loading finishes.");
    }));
}
function inference() {
  const known = model.overview.local_models;
  const hardware = model.overview.hardware;
  return [card(p("Providers", "eyebrow"), title("Inference", "h1"),
    p("Discovery queries /v1/models on known loopback ports. Start a model server with your preferred local application.")),
    card(header("Detected local endpoints", button("Discover again", discover, "quiet")),
      known.length ? known.map((entry) => node("div", "split-row",
        node("div", "", title(entry.name, "h3"), p(entry.url, "mono mini"),
          p(entry.models.join(", ") || "Endpoint responded with no model IDs.")),
        entry.models.length ? button("Use in project", () => chooseModel(entry.url, entry.models), "quiet",
          !model.overview.worker_supported) : null))
        : p("No supported model endpoint responded. Open llama.cpp, Atomic Chat, Ollama or another local server and retry."),
      button("Query a custom loopback URL", () => showDialog("Inspect an endpoint", form([
        field("url", "Local /v1 URL", "http://127.0.0.1:8080/v1"),
      ], "Query model IDs", async (values) => {
        const result = await api("/api/models", values);
        if (result.models.length && model.overview.worker_supported) chooseModel(values.url, result.models);
        else showDialog("Advertised model IDs", p(values.url, "mono"), p(result.models.join(", ") || "No models listed."));
      })), "quiet")),
    card(header("Owned llama.cpp process", stateBadge(model.overview.owned_model.running ? "running" : "stopped"),
      button("Start installed llama.cpp", llamaSettings, "button primary", model.overview.owned_model.running),
      button("Stop model process", async () => {
        await finishOperation(await api("/api/llama/stop", {})); await refresh(true);
      }, "quiet", !model.overview.owned_model.running)),
      model.overview.owned_model.log ? node("pre", "log", model.overview.owned_model.log)
      : p("Use an existing local executable and GGUF file. Other servers can be left running independently.")),
    node("div", "columns", card(header("Telemetry"),
      details([["CPU", hardware.cpu_name], ["Logical threads", hardware.threads], ["Memory available", gib(hardware.ram_available_kib)],
        ["Console working set", hardware.console_rss_kib === null ? "—" : Math.round(hardware.console_rss_kib / 1024) + " MiB"]]),
      hardware.gpus.map((gpu) => details([["GPU " + gpu.index, gpu.name], ["GPU load", gpu.utilization === null ? "—" : gpu.utilization + "%"],
        ["VRAM", String(gpu.used_mib ?? "—") + " / " + String(gpu.total_mib ?? "—") + " MiB"]]))),
      card(header("External credentials"),
        details(Object.entries(model.overview.external_credentials).map(([name, ready]) => [name, ready ? "Environment variable present" : "Not configured"])),
        p("Budget and enable routes per project. Authorize the exact payload before dispatch.")))];
}

function setup() {
  return [card(p("Runtime and storage", "eyebrow"), title("System & setup", "h1"),
    p("The console does not download model weights or sign in to providers.")), runtimeNotice(),
    node("div", "columns", card(header("Environment"),
      details([["Platform", model.overview.hardware.platform], ["Persistent data", mono(model.overview.data_dir)],
        ["Development worker", model.overview.worker_supported ? "Requires per-project sandbox preflight" : "Requires a Linux or WSL2 session"],
        ...Object.entries(model.overview.tools).map(([name, path]) => [name, path || "Not detected"])])),
      card(header("Setup checklist"),
        p("1. Linux / WSL2 needs Git, Bubblewrap, libseccomp and prlimit. Make trusted checks available outside the managed repository."),
        p("2. Start a loopback model server. Use Inference to discover its models, then configure a project."),
        p("3. Submit an objective, run safety checks and start the worker. Pause finishes the active attempt before returning control."),
        p("Codex uses the installed official CLI and its established login. Claude and Gemini use operator-supplied API key environment variables."),
        button("Shut down console", shutdown, "quiet")))];
}

async function queuedAction(name, data, message) {
  await projectAPI(name, data);
  await refresh(true);
  if (message) notify(message);
}
function startWorker(project) {
  showDialog(project.worker === "paused" ? "Resume worker" : "Start worker",
    p("The same integration ref, tasks and memory are used when the worker restarts."),
    form([field("autostart", "Restart this local worker when the console next launches", project.autostart, "checkbox"),
      project.settings.supervisor ? field("confirm", "Allow configured external Codex review for this start", false, "checkbox") : null],
    "Start worker", async (values) => { await queuedAction("start", values, "Worker starting."); close(); }));
}
function safetyChecks() {
  showDialog("Safety checks", p("Run the actual sandbox preflight. A local model check is optional."),
    form([field("probe_model", "Also send the configured local model a bounded test request", false, "checkbox")], "Run checks", async (values) => {
      const start = await projectAPI("doctor", values);
      showDialog("Checking runtime", p("The result will appear here when the operation completes."));
      const result = await finishOperation(start);
      showDialog("Safety check result", node("pre", "", JSON.stringify(result, null, 2)));
    }));
}
function goalForm() {
  showDialog("Queue development goal", form([
    field("title", "Task title"), field("goal", "Objective and acceptance criteria", "", "textarea"),
    field("after", "Prerequisite task IDs", "", "text", null, "Optional, comma separated."),
  ], "Queue task", async (values) => {
    values.after = values.after ? values.after.split(",").map((item) => Number(item.trim())) : [];
    await queuedAction("task", values, "Task queued."); close();
  }));
}
function taskView(project) {
  const tasks = project.tasks;
  return card(header("Tasks", button("Queue goal", goalForm, "button primary")),
    tasks.length ? tasks.map((task) => {
      const parents = project.dependencies.filter((item) => item.task === task.id).map((item) => "#" + item.prerequisite);
      const hasDiff = task.base && (task.result || task.candidate ||
          project.events.some((event) => event.task === task.id && event.kind === "candidate"));
      return node("article", "task-row",
        node("div", "", title("#" + task.id + " · " + task.title, "h3"), p(task.description),
          p("Attempts " + task.attempts + (parents.length ? "  ·  Depends on " + parents.join(", ") : ""), "mini"),
          task.result ? p(task.result, "mini mono") : null),
        node("div", "actions task-buttons", stateBadge(task.status),
          task.status === "proposed" ? button("Approve", () => queuedAction("approve", { task: task.id }, "Proposal approved."), "quiet") : null,
          hasDiff ? button("View diff", async () => {
            const result = await projectAPI("diff", { task: task.id });
            showDialog("Candidate " + result.commit.slice(0, 12), node("pre", "", result.diff));
          }, "quiet") : null));
    }) : p("Queue a goal with acceptance criteria. The worker claims it when prerequisites are met."));
}
function eventLabel(event) {
  return event.kind.replaceAll("_", " ");
}
function eventRows(events) {
  return events.length ? events.map((event) => {
    const detail = node("details", "event",
      node("summary", "", node("span", "", eventLabel(event) + (event.task ? " · #" + event.task : "")),
        node("time", "mini", when(event.time))),
      node("pre", "", event.detail || ""),
      Object.keys(event.data).length ? node("pre", "", JSON.stringify(event.data, null, 2)) : null);
    return detail;
  }) : p("No matching events recorded.");
}
function journalView(project) {
  return node("div", "stack", card(header("Project journal"), ...eventRows(project.events)),
    card(header("Worker log"), project.log ? node("pre", "log", project.log) : p("No supervisor log written yet.")));
}
function memoryView(project) {
  const entries = project.events.filter((event) => ["hybrid_decision", "hybrid_lesson", "hybrid_handoff"].includes(event.kind));
  return card(header("Project memory", button("Search lessons", () => showDialog("Search verified lessons", form([
    field("query", "Subject or problem", ""),
  ], "Search the journal", async (data) => {
    const results = await projectAPI("lesson", data);
    showDialog("Verified lessons", ...(results.length ? results.map((item) => details(Object.entries(item))) : [p("No matching verified lessons.")]));
  })), "quiet"), button("Record decision", () => showDialog("Record a project decision", form([
    field("note", "Decision and reason", "", "textarea"),
  ], "Record decision", async (data) => { await queuedAction("decision", data, "Decision recorded."); close(); })), "quiet")),
    ...eventRows(entries));
}
function modelConfig(project) {
  const settings = project.settings;
  const activity = project.events.find((event) => event.kind === "model");
  const busy = ["running", "stopping", "pausing"].includes(project.worker);
  const editLimits = () => showDialog("Operator limits", form([
    node("div", "form-grid", field("attempts", "Attempts per task", settings.attempts, "number"),
      field("test_seconds", "Test time in seconds", settings.test_seconds, "number"),
      field("memory_mib", "Test memory limit in MiB", settings.memory_mib, "number"),
      field("model_seconds", "Model timeout in seconds", settings.model_seconds, "number"),
      field("max_tokens", "Completion token limit", settings.max_tokens, "number"),
      field("context_chars", "Context character limit", settings.context_chars, "number")),
    field("proposal_seconds", "Collect proposals after this many seconds. Use 0 to disable.", settings.proposal_seconds, "number"),
    field("supervisor", "Allow scheduled Codex reviews when each start is explicitly confirmed", settings.supervisor, "checkbox"),
  ], "Save operator limits", async (values) => {
    await queuedAction("edit", values, "Limits saved."); close();
  }));
  return card(header("Agent roles and limits", button("Edit local model", () => showDialog("Edit local model", form(
    modelFields(settings), "Save local model", async (values) => {
      await queuedAction("edit", modelPayload(values), "Local model configuration saved."); close();
    })), "quiet", !project.managed || busy),
    button("Edit limits", editLimits, "quiet", !project.managed || busy)),
    details([["Workflow", settings.workflow], ["Provider", settings.provider], ["Endpoint", settings.base_url],
      ...Object.entries(settings.models), ["Candidate writable paths", settings.writable.join(", ")],
      ["Attempt limit", settings.attempts], ["Sandbox memory limit", settings.memory_mib + " MiB"],
      ["Sandbox test time", settings.test_seconds + " seconds"], ["Model request time", settings.model_seconds + " seconds"],
      ["Token and context limits", settings.max_tokens + " output tokens / " + settings.context_chars + " input characters"],
      ["Idle proposals", settings.proposal_seconds ? "Every " + settings.proposal_seconds + " seconds when eligible" : "Disabled"],
      ["Most recent model call", activity ? activity.detail + " · " + when(activity.time) : "No model calls recorded"],
      ["Worker resident memory", project.worker_rss_kib == null ? "—" : Math.round(project.worker_rss_kib / 1024) + " MiB"],
      ["Scheduled Codex review", settings.supervisor ? "Enabled, explicit start required" : "Disabled"],
      ["Operator configuration", mono(project.config)]]));
}
function routeForm() {
  showDialog("Configure frontier budget", form([
    field("provider", "Official provider", "claude", "text", [["claude", "Claude (Anthropic)"], ["gemini", "Gemini (Google)"]]),
    field("model", "Official model ID"), node("div", "form-grid",
      field("daily_calls", "Calls per rolling day", 1, "number"), field("daily_tokens", "Tokens per rolling day", 8000, "number"),
      field("daily_micro_usd", "Estimated daily ceiling, µUSD", 100000, "number"),
      field("max_output", "Maximum output tokens per call", 1000, "number"),
      field("input_usd_per_million", "USD per million input tokens", "", "number"),
      field("output_usd_per_million", "USD per million output tokens", "", "number")),
    field("priority", "Priority (lower first)", 10, "number"),
    field("enabled", "Enable the route for explicit dispatch", false, "checkbox"),
    field("confirm", "I verified the operator budget and provider pricing", false, "checkbox"),
  ], "Save route", async (data) => { await queuedAction("route", data, "Route saved."); close(); }));
}
function previewPacket() {
  const opts = model.detail.tasks.map((item) => [String(item.id), "#" + item.id + " " + item.title]);
  showDialog("Prepare assistance request", form([
    field("task", "Task", opts[0]?.[0], "text", opts),
    field("question", "Specific question for the provider", "", "textarea"),
    field("share_task", "Include a bounded task summary", false, "checkbox"),
    field("share_memory", "Include relevant verified lessons", false, "checkbox"),
  ], "Generate local preview", async (values) => {
    values.task = Number(values.task);
    model.ticket = await projectAPI("prepare", values);
    close(); await refresh(true);
    notify("Preview prepared. Review the exact payload before dispatch.");
  }));
}
function dispatchPacket() {
  const ticket = model.ticket;
  showDialog("Authorize frontier dispatch", p("This sends the reviewed text to the provider and can consume paid quota."),
    node("pre", "", ticket.prompt), form([
      field("provider", "Eligible route", "", "text",
        [["", "Use configured priority"], ...model.detail.routes.map((route) => [route.provider, route.provider])]),
      field("confirm", "Authorize this exact payload and one provider call", false, "checkbox"),
    ], "Dispatch approved packet", async (values) => {
      if (!values.confirm) throw new Error("Confirm the exact payload before dispatch.");
      const start = await projectAPI("dispatch", { ...values, fingerprint: ticket.fingerprint });
      showDialog("Dispatch reserved", p("Waiting for the bounded provider response."));
      const response = await finishOperation(start);
      await refresh(true);
      showDialog("Recorded provider response", node("pre", "", JSON.stringify(response, null, 2)));
    }));
}
function handleReply(event) {
  const opts = model.detail.tasks.filter((item) => item.status === "queued")
    .map((item) => [String(item.id), "#" + item.id + " " + item.title]);
  showDialog("Use provider reply", p("Advice remains unverified. It can be attached to a queued task or proposed for approval."),
    button("Queue suggested tasks for approval", async () => {
      await queuedAction("propose", { fingerprint: event.data.fingerprint }, "Proposals recorded."); close();
    }),
    opts.length ? form([field("task", "Queued task to receive advice", opts[0][0], "text", opts)], "Record handoff", async (values) => {
      await queuedAction("handoff", { fingerprint: event.data.fingerprint, task: Number(values.task) }, "Handoff recorded."); close();
    }) : p("Queue a task before attaching advice."));
}
function escalationView(project) {
  const rows = [...project.routes.map((route) => {
    const use = project.usage[route.provider] || {};
    return [route.provider + " · " + route.model, (use.calls || 0) + "/" + route.daily_calls +
      " calls · " + (use.tokens || 0) + "/" + route.daily_tokens + " tokens · " +
      (use.micro_usd || 0) + "/" + route.daily_micro_usd + " µUSD"];
  }), ["Codex scheduled use", (project.usage.codex?.calls || 0) + "/1 in the last 24 hours"]];
  const replies = project.events.filter((event) => event.kind === "hybrid_result" && event.data.answer);
  return node("div", "stack", card(header("Approval and quota", button("Prepare request", previewPacket, "button primary", !project.tasks.length),
    button("Configure route", routeForm, "quiet")), details(rows),
    p("Usage comes from local reservations. Vendor account quotas may differ.", "mini")),
    model.ticket ? card(header("Approved-payload preview", button("Review and dispatch", dispatchPacket, "button secondary", !project.routes.length)),
      mono(model.ticket.fingerprint), node("pre", "", model.ticket.prompt || model.ticket.payload)) : null,
    replies.length ? card(header("Provider replies"), replies.map((event) => node("div", "split-row",
      p((event.data.provider || "Provider") + " · " + when(event.time)), button("Use reply", () => handleReply(event), "quiet")))) : null,
    card(header("Escalation journal"), ...eventRows(project.events.filter((event) => event.kind.startsWith("hybrid_")))));
}
function projectView() {
  const item = model.detail;
  if (!item) return [card(p("Loading project state…"))];
  if (item.error) return [card(title(item.name, "h1"), p(item.error))];
  const busy = ["running", "pausing", "stopping"].includes(item.worker);
  const top = card(header(item.name,
    stateBadge(item.worker), button(item.worker === "paused" ? "Resume" : "Start", () => startWorker(item), "button primary", busy),
    button("Pause", () => queuedAction("pause", {}, "Pause requested. The active attempt can finish."), "quiet", item.worker !== "running"),
    button("Stop", () => queuedAction("stop", {}, "Stop requested. The active attempt can finish."), "quiet", !busy),
    button("Safety checks", safetyChecks, "quiet")),
    p(item.settings.repo, "mono mini"), item.demo ? p("Deterministic workflow lab with real sandbox, tests and Git.", "note") : null);
  const tabs = {"Tasks": taskView, "Journal": journalView, "Memory": memoryView,
    "Models & limits": modelConfig, "Escalations": escalationView};
  return [top, node("nav", "tabs", Object.keys(tabs).map((tab) => button(tab, () => {
    model.tab = tab; model.renderKey = ""; draw();
  }, "tab" + (model.tab === tab ? " current" : "")))), tabs[model.tab](item)];
}
function draw() {
  if (!model.overview) return;
  drawNavigation();
  const names = {overview: "Overview", inference: "Inference", setup: "System & setup", project: model.detail?.name || "Project"};
  $("breadcrumb").textContent = "Workspace / " + names[model.page];
  const pages = {overview, inference, setup, project: projectView};
  $("content").replaceChildren(...pages[model.page]().filter(Boolean));
  $("content").removeAttribute("aria-busy");
}
function shutdown() {
  showDialog("Shut down console", p("Owned workers stop after their current attempt. Autostart selections are kept for the next launch."),
    button("Stop console", async () => {
      await api("/api/shutdown", {});
      close(); notify("The console is draining its workers.");
    }, "button primary"));
}
$("home").addEventListener("click", (event) => { event.preventDefault(); navigate("overview").catch((error) => notify(error.message, true)); });
$("add-project").addEventListener("click", addProject);
$("refresh").addEventListener("click", () => refresh(true));
$("shutdown").addEventListener("click", shutdown);

if (token) {
  refresh(true);
  setInterval(() => { if (!document.hidden && !$("modal").open) refresh(); }, 4000);
} else {
  $("content").replaceChildren(card(title("Connect to your console", "h1"),
    p("Open the local session URL printed by the Nyra_Nexus launcher.")));
}
