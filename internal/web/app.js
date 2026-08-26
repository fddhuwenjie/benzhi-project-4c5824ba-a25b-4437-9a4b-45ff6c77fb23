const state = { items: [], view: null, audit: [] };
const $ = (selector, root = document) => root.querySelector(selector);
const $$ = (selector, root = document) => [...root.querySelectorAll(selector)];
const statuses = {
  draft: "草稿", ready: "待执行", executing: "执行中", remediation: "待整改",
  rerun: "待复演", review: "待复核", archived: "已封存"
};
const statusOrder = ["draft", "ready", "executing", "remediation", "rerun", "review", "archived"];
const categories = [
  ["personnel_confirmation", "人员确认", "值守、操作与复核人员均已到位"],
  ["equipment_status", "设备状态", "发射机与传输设备状态满足切换条件"],
  ["rollback_path", "回退路径", "备用链路和回退操作已核验"],
  ["monitoring_validation", "监听验证", "监听点与告警通道均有效"]
];
const checkpoints = [
  ["switch_started", "切换开始"], ["path_transfer", "主备链路转换"],
  ["frequency_stable", "目标频率稳定"], ["monitor_confirmed", "监听确认"]
];

function requestID() {
  if (crypto.randomUUID) return crypto.randomUUID();
  return `req-${Date.now()}-${Math.random().toString(16).slice(2)}`;
}

async function api(path, options = {}) {
  const response = await fetch(path, { headers: { "Content-Type": "application/json" }, ...options });
  const data = await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(data.error?.message || `请求失败 (${response.status})`);
  return data;
}

function mutation(body = {}) {
  return { request_id: requestID(), expected_revision: state.view?.case.revision || 0, actor: currentActor(), ...body };
}

function currentActor() { return state.view?.case.lead_engineer || "演练负责人"; }
function fmt(value) { return value ? new Date(value).toLocaleString("zh-CN", { hour12: false }) : "-"; }
function escapeHTML(value) { const node = document.createElement("span"); node.textContent = value ?? ""; return node.innerHTML; }

async function loadList(selectID) {
  const data = await api("/api/drills");
  state.items = data.items;
  renderList();
  if (selectID) await selectCase(selectID);
}

function renderList() {
  const list = $("#case-list");
  if (!state.items.length) { list.innerHTML = '<p class="empty-line">暂无演练个案</p>'; return; }
  list.innerHTML = state.items.map(v => `<button class="case-item ${state.view?.case.id === v.case.id ? "active" : ""}" data-id="${v.case.id}">
    <strong>${escapeHTML(v.case.site_code)} · ${escapeHTML(v.case.target_frequency)}</strong>
    <span>${statuses[v.case.status]} · rev ${v.case.revision}</span>
    <span>${fmt(v.case.planned_start_at)}</span>
  </button>`).join("");
  $$(".case-item", list).forEach(button => button.addEventListener("click", () => selectCase(button.dataset.id)));
}

async function selectCase(id) {
  state.view = await api(`/api/drills/${id}`);
  $("#empty-state").classList.add("hidden");
  $("#create-view").classList.add("hidden");
  $("#detail-view").classList.remove("hidden");
  renderDetail();
  renderList();
  await loadAudit();
}

function renderDetail() {
  const c = state.view.case;
  $("#case-site").textContent = c.site_code;
  $("#case-title").textContent = `${c.target_frequency} 频率切换演练`;
  $("#case-meta").textContent = `个案 ${c.id}`;
  $("#status-badge").textContent = statuses[c.status];
  $("#revision").textContent = `revision ${c.revision}`;
  renderStepper(c.status);
  renderOverview(c);
  renderPreflight(c);
  renderExecution(c);
  renderDeviations(c);
  renderArchive(c);
}

function renderStepper(status) {
  const current = statusOrder.indexOf(status);
  $("#stepper").innerHTML = statusOrder.map((value, index) => `<li class="${index < current ? "done" : ""} ${index === current ? "current" : ""}">${statuses[value]}</li>`).join("");
}

function renderOverview(c) {
  const facts = [["负责人", c.lead_engineer], ["备用链路", c.fallback_path], ["计划窗口", fmt(c.planned_start_at)], ["参与角色", c.participant_roles.join("、")], ["创建时间", fmt(c.created_at)], ["封存时间", fmt(c.archived_at)]];
  $("#overview").innerHTML = facts.map(([key, value]) => `<div><dt>${key}</dt><dd>${escapeHTML(value)}</dd></div>`).join("");
}

function renderPreflight(c) {
  const editable = c.status === "draft";
  const byCategory = Object.fromEntries(c.preflight_items.map(item => [item.category, item]));
  $("#blocker-count").textContent = `${state.view.blocking_count ?? state.view.preflight_blockers.length} 项阻断`;
  $("#preflight-list").innerHTML = categories.map(([code, name, requirement]) => {
    const item = byCategory[code];
    const result = item ? `<span class="outcome-${item.result}">${item.result === "pass" ? "已通过" : "未通过"}</span><span>${escapeHTML(item.evidence_ref)}</span>` : "<span>待检查</span>";
    if (!editable) return `<div class="preflight-row"><div class="preflight-name"><strong>${name}</strong><span>${requirement}</span></div><div>${result}</div><div>${item ? escapeHTML(item.checked_by) : "-"}</div><div>${item ? fmt(item.checked_at) : "-"}</div></div>`;
    return `<form class="preflight-row" data-category="${code}"><div class="preflight-name"><strong>${name}</strong><span>${requirement}</span></div>
      <label>证据引用<input name="evidence_ref" required value="${escapeHTML(item?.evidence_ref || "")}"></label>
      <label>实测结论<select name="result"><option value="pass" ${item?.result === "pass" ? "selected" : ""}>通过</option><option value="fail" ${item?.result === "fail" ? "selected" : ""}>不通过</option></select></label>
      <button class="quiet" type="submit">保存</button></form>`;
  }).join("");
  $$(".preflight-row[data-category]").forEach(form => form.addEventListener("submit", submitPreflight));
  $("#submit-panel").classList.toggle("hidden", !editable);
  $("#submit-execution").disabled = state.view.preflight_blockers.length > 0;
}

async function submitPreflight(event) {
  event.preventDefault();
  const form = event.currentTarget;
  const category = form.dataset.category;
  const info = categories.find(item => item[0] === category);
  const data = new FormData(form);
  await perform(`/api/drills/${state.view.case.id}/preflight`, mutation({ category, requirement: info[2], evidence_ref: data.get("evidence_ref"), result: data.get("result") }));
}

function renderExecution(c) {
  $("#progress-count").textContent = `${state.view.checkpoint_completed} / ${state.view.checkpoint_total}`;
  $("#timeline").innerHTML = checkpoints.map(([code, name], index) => {
    const item = c.checkpoints.find(cp => cp.checkpoint_code === code);
    return `<div class="timeline-item ${item ? "complete" : ""}"><span class="timeline-index">${index + 1}</span><strong>${name}</strong><span>${item ? `${escapeHTML(item.measured_value)} ${escapeHTML(item.unit)} · ${escapeHTML(item.evidence_ref)}` : "等待记录"}</span><span class="${item ? `outcome-${item.outcome}` : ""}">${item ? (item.outcome === "pass" ? "通过" : "异常") : "-"}</span></div>`;
  }).join("");
  const mayRecord = ["ready", "executing"].includes(c.status) && !c.deviations.some(d => d.status === "open") && c.checkpoints.length < checkpoints.length;
  $("#checkpoint-form").classList.toggle("hidden", !mayRecord);
  if (mayRecord) $("#checkpoint-form [name=code]").value = checkpoints[c.checkpoints.length][0];
  const mayDeviation = ["executing", "review"].includes(c.status) && c.checkpoints.length > 0 && c.status !== "archived";
  $("#deviation-form").classList.toggle("hidden", !mayDeviation);
  $("#deviation-form [name=checkpoint_id]").innerHTML = c.checkpoints.map(cp => `<option value="${cp.id}">${escapeHTML(cp.checkpoint_code)} · ${fmt(cp.recorded_at)}</option>`).join("");
}

function renderDeviations(c) {
  const list = $("#deviation-list");
  if (!c.deviations.length) { list.innerHTML = '<p class="empty-line">未登记执行偏差</p>'; return; }
  list.innerHTML = "";
  c.deviations.forEach(deviation => {
    const node = $("#deviation-template").content.firstElementChild.cloneNode(true);
    $(".deviation-head", node).innerHTML = `<strong>${escapeHTML(deviation.id)}</strong><span>${deviation.severity.toUpperCase()} · ${escapeHTML(deviation.status)}</span>`;
    $(".deviation-body", node).innerHTML = `<p>影响<strong>${escapeHTML(deviation.impact)}</strong></p><p>临时控制<strong>${escapeHTML(deviation.containment || "未控制")}</strong></p><p>责任人<strong>${escapeHTML(deviation.owner || "待指定")}</strong></p><p>复演标准<strong>${escapeHTML(deviation.rerun_criteria || "待编制")}</strong></p><p>目标检查点<strong>${escapeHTML(deviation.target_checkpoints.join("、") || "-")}</strong></p><p>关闭证据<strong>${escapeHTML(deviation.closure_evidence_ref || "-")}</strong></p>`;
    $(".deviation-action", node).appendChild(deviationAction(c, deviation));
    list.appendChild(node);
  });
}

function deviationAction(c, d) {
  const wrap = document.createElement("div");
  if (c.status === "archived" || d.status === "closed") return wrap;
  if (d.status === "open") {
    wrap.innerHTML = '<form class="mini-form"><label class="wide">临时控制措施<textarea name="containment" required></textarea></label><button class="danger">确认受控并进入整改</button></form>';
    $("form", wrap).addEventListener("submit", e => { e.preventDefault(); perform(`/api/drills/${c.id}/deviations/${d.id}/contain`, mutation({ containment: new FormData(e.currentTarget).get("containment") })); });
  } else if (c.status === "remediation" && ["contained", "planned"].includes(d.status)) {
    if (d.status === "contained") {
      wrap.innerHTML = `<form class="mini-form"><label>责任人<input name="owner" required value="${escapeHTML(c.lead_engineer)}"></label><label>截止时间<input name="due_at" type="datetime-local" required></label><label class="wide">目标检查点<select name="target_checkpoints" multiple>${checkpoints.map(([code, name]) => `<option value="${code}">${name}</option>`).join("")}</select></label><label class="wide">通过标准<textarea name="criteria" required placeholder="例如读数稳定且人工监听无异常"></textarea></label><button class="primary">提交整改与复演方案</button></form>`;
      $("form", wrap).addEventListener("submit", e => { e.preventDefault(); const data = new FormData(e.currentTarget); perform(`/api/drills/${c.id}/deviations/${d.id}/plan`, mutation({ owner: data.get("owner"), due_at: new Date(data.get("due_at")).toISOString(), target_checkpoints: data.getAll("target_checkpoints"), criteria: data.get("criteria") })); });
    } else {
      wrap.innerHTML = '<form class="mini-form"><label class="wide">审批意见<textarea name="note"></textarea></label><button class="primary" name="decision" value="approve">批准方案</button><button class="quiet" name="decision" value="reject">退回修改</button></form>';
      $("form", wrap).addEventListener("submit", e => { e.preventDefault(); const data = new FormData(e.currentTarget); const decision = e.submitter.value; perform(`/api/drills/${c.id}/deviations/${d.id}/review`, mutation({ decision, note: data.get("note") })); });
    }
  } else if (c.status === "rerun" && d.status === "approved") {
    const passed = d.target_checkpoints.findIndex(code => { const rows = d.rerun_results.filter(r => r.checkpoint_code === code); return !rows.length || rows[rows.length - 1].outcome !== "pass"; });
    const target = passed >= 0 ? d.target_checkpoints[passed] : "";
    if (target) {
      wrap.innerHTML = `<form class="mini-form"><p class="wide">当前目标：<strong>${escapeHTML(target)}</strong></p><label>结果读数<input name="measured_value" required></label><label>证据引用<input name="evidence_ref" required></label><label>判定<select name="outcome"><option value="pass">通过</option><option value="fail">不通过</option></select></label><button class="primary">提交定向复演结果</button></form>`;
      $("form", wrap).addEventListener("submit", e => { e.preventDefault(); const data = new FormData(e.currentTarget); perform(`/api/drills/${c.id}/deviations/${d.id}/reruns`, mutation({ checkpoint_code: target, measured_value: data.get("measured_value"), evidence_ref: data.get("evidence_ref"), outcome: data.get("outcome") })); });
    }
  }
  return wrap;
}

function renderArchive(c) {
  $("#archive-form").classList.toggle("hidden", c.status !== "review");
  const summary = $("#archive-summary");
  summary.classList.toggle("hidden", !c.archive);
  if (c.archive) summary.innerHTML = `<h4>只读封存摘要</h4><p><strong>最终结论：</strong>${escapeHTML(c.archive.final_conclusion)}</p><p><strong>签署：</strong>${escapeHTML(c.archive.signed_by)} · ${fmt(c.archive.signed_at)}</p><p><strong>完整性：</strong>预检通过 · 检查点 ${escapeHTML(c.archive.checkpoint_progress)} · 偏差全部关闭</p><p><strong>摘要哈希：</strong>${escapeHTML(c.archive.content_hash || "-")} ${c.archive.hash_valid ? "（校验一致）" : ""}</p>`;
}

async function loadAudit() {
  if (!state.view) return;
  const data = await api(`/api/drills/${state.view.case.id}/audit`);
  state.audit = data.items;
  $("#audit-list").innerHTML = state.audit.length ? [...state.audit].reverse().map(event => `<div class="audit-event"><time>${fmt(event.occurred_at)}</time><strong>${escapeHTML(event.event_type)}</strong><small>${escapeHTML(event.actor)} · rev ${event.revision}</small></div>`).join("") : '<p class="empty-line">暂无审计事件</p>';
}

async function perform(path, body) {
  try {
    state.view = await api(path, { method: "POST", body: JSON.stringify(body) });
    showNotice("操作已提交并持久化", false);
    renderDetail();
    await loadList();
    await loadAudit();
  } catch (error) { showNotice(error.message, true); }
}

function showNotice(message, error) {
  const notice = $("#notice");
  notice.textContent = message;
  notice.classList.remove("hidden");
  notice.classList.toggle("error", error);
  window.setTimeout(() => notice.classList.add("hidden"), 5000);
}

function showCreate() {
  $("#empty-state").classList.add("hidden");
  $("#detail-view").classList.add("hidden");
  $("#create-view").classList.remove("hidden");
  const local = new Date(Date.now() + 3600000); local.setMinutes(local.getMinutes() - local.getTimezoneOffset());
  $("#create-form [name=planned_start_at]").value = local.toISOString().slice(0, 16);
  const end = new Date(local.getTime() + 3600000); $("#create-form [name=planned_end_at]").value = end.toISOString().slice(0, 16);
}

$("#new-case").addEventListener("click", showCreate);
$$('[data-action="show-create"]').forEach(button => button.addEventListener("click", showCreate));
$("[data-action=cancel-create]").addEventListener("click", () => { $("#create-view").classList.add("hidden"); $(state.view ? "#detail-view" : "#empty-state").classList.remove("hidden"); });
$("#create-form").addEventListener("submit", async event => {
  event.preventDefault(); const data = new FormData(event.currentTarget);
  try {
    const view = await api("/api/drills", { method: "POST", body: JSON.stringify({ request_id: requestID(), actor: data.get("lead_engineer"), site_code: data.get("site_code"), target_frequency: data.get("target_frequency"), fallback_path: data.get("fallback_path"), planned_start_at: new Date(data.get("planned_start_at")).toISOString(), planned_end_at: new Date(data.get("planned_end_at")).toISOString(), lead_engineer: data.get("lead_engineer"), participant_roles: data.get("participant_roles").split(",").map(v => v.trim()).filter(Boolean) }) });
    event.currentTarget.reset(); await loadList(view.case.id);
  } catch (error) { alert(error.message); }
});
$("#submit-execution").addEventListener("click", () => perform(`/api/drills/${state.view.case.id}/submit`, mutation()));
$("#checkpoint-form").addEventListener("submit", event => { event.preventDefault(); const data = Object.fromEntries(new FormData(event.currentTarget)); perform(`/api/drills/${state.view.case.id}/checkpoints`, mutation(data)); });
$("#deviation-form").addEventListener("submit", event => { event.preventDefault(); const data = Object.fromEntries(new FormData(event.currentTarget)); perform(`/api/drills/${state.view.case.id}/deviations`, mutation(data)); });
$("#archive-form").addEventListener("submit", event => { event.preventDefault(); perform(`/api/drills/${state.view.case.id}/archive`, mutation({ conclusion: new FormData(event.currentTarget).get("conclusion") })); });
$("#refresh-audit").addEventListener("click", loadAudit);
loadList().catch(error => { $("#connection").textContent = error.message; });
