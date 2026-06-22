const eventLabels = {
  temperature: "温度超标",
  delay: "配送延误",
  package_damage: "包装破损",
  shortage: "缺货少件",
};

const statusLabels = {
  pending: "待处理",
  approved: "已通过",
  rejected: "已驳回",
  more_info: "补充资料",
};

const state = {
  claims: [],
  config: {
    claimValidityHours: 72,
  },
};

const claimForm = document.querySelector("#claimForm");
const formMessage = document.querySelector("#formMessage");
const validityWarning = document.querySelector("#validityWarning");
const claimList = document.querySelector("#claimList");
const statusFilter = document.querySelector("#statusFilter");
const eventFilter = document.querySelector("#eventFilter");
const template = document.querySelector("#claimTemplate");
const eventOccurredAtInput = claimForm.elements.eventOccurredAt;

function setDefaultEventTime() {
  const now = new Date();
  now.setMinutes(now.getMinutes() - now.getTimezoneOffset());
  eventOccurredAtInput.value = now.toISOString().slice(0, 16);
}

eventOccurredAtInput.addEventListener("change", validateEventTime);
eventOccurredAtInput.addEventListener("input", validateEventTime);

function validateEventTime() {
  const value = eventOccurredAtInput.value;
  if (!value) {
    validityWarning.textContent = "";
    validityWarning.className = "message validity-warning";
    return;
  }

  const eventTime = new Date(value);
  const now = new Date();

  if (isNaN(eventTime.getTime())) {
    validityWarning.textContent = "请选择有效的异常发生时间";
    validityWarning.className = "message validity-warning error";
    return;
  }

  if (eventTime > now) {
    validityWarning.textContent = "异常发生时间不能是未来时间";
    validityWarning.className = "message validity-warning error";
    return;
  }

  const validityMs = state.config.claimValidityHours * 60 * 60 * 1000;
  const deadline = new Date(eventTime.getTime() + validityMs);
  const remaining = deadline - now;

  if (remaining <= 0) {
    const overdue = Math.abs(remaining);
    const overdueHours = Math.floor(overdue / (1000 * 60 * 60));
    const overdueDays = Math.floor(overdueHours / 24);
    const remainingHours = overdueHours % 24;
    let overdueStr;
    if (overdueDays > 0) {
      overdueStr = `${overdueDays}天${remainingHours}小时`;
    } else {
      overdueStr = `${overdueHours}小时`;
    }
    validityWarning.textContent = `⚠️ 申请已超期：超出${state.config.claimValidityHours}小时有效期${overdueStr}。赔付申请需在异常发生后${state.config.claimValidityHours}小时内提交。`;
    validityWarning.className = "message validity-warning error";
    return;
  }

  const remainingHours = Math.floor(remaining / (1000 * 60 * 60));
  const remainingDays = Math.floor(remainingHours / 24);
  const remainingHoursDisp = remainingHours % 24;
  const remainingMinutes = Math.floor((remaining % (1000 * 60 * 60)) / (1000 * 60));

  let remainingStr;
  if (remainingDays > 0) {
    remainingStr = `${remainingDays}天${remainingHoursDisp}小时`;
  } else if (remainingHoursDisp > 0) {
    remainingStr = `${remainingHoursDisp}小时${remainingMinutes}分钟`;
  } else {
    remainingStr = `${remainingMinutes}分钟`;
  }

  const urgencyThreshold = 24 * 60 * 60 * 1000;
  if (remaining < urgencyThreshold) {
    validityWarning.textContent = `⚠️ 剩余申请时效：${remainingStr}，请尽快提交！`;
    validityWarning.className = "message validity-warning warning";
  } else {
    validityWarning.textContent = `✓ 剩余申请时效：${remainingStr}（有效期${state.config.claimValidityHours}小时）`;
    validityWarning.className = "message validity-warning success";
  }
}

claimForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  const form = new FormData(claimForm);
  const eventOccurredAtVal = form.get("eventOccurredAt");
  const eventTime = new Date(eventOccurredAtVal);
  const eventOccurredAtISO = eventTime.toISOString();

  const payload = {
    shipmentNo: form.get("shipmentNo"),
    storeName: form.get("storeName"),
    contactName: form.get("contactName"),
    eventType: form.get("eventType"),
    eventOccurredAt: eventOccurredAtISO,
    temperatureCelsius: Number(form.get("temperatureCelsius")),
    requestedAmount: Number(form.get("requestedAmount")),
    description: form.get("description"),
  };

  setMessage("正在提交...", "");
  try {
    const response = await fetch("/api/claims", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
    const result = await response.json();
    if (!response.ok) {
      throw new Error(result.error || "提交失败");
    }
    claimForm.reset();
    claimForm.elements.temperatureCelsius.value = "8.5";
    setDefaultEventTime();
    validityWarning.textContent = "";
    validityWarning.className = "message validity-warning";
    setMessage("赔付申请已创建。", "success");
    await loadClaims();
  } catch (error) {
    setMessage(error.message, "error");
  }
});

statusFilter.addEventListener("change", loadClaims);
eventFilter.addEventListener("change", loadClaims);

async function loadConfig() {
  try {
    const response = await fetch("/api/config");
    const result = await response.json();
    if (response.ok && result.claimValidityHours) {
      state.config.claimValidityHours = result.claimValidityHours;
    }
  } catch (error) {
    console.warn("Failed to load config, using default:", error.message);
  }
}

async function loadClaims() {
  const query = new URLSearchParams();
  if (statusFilter.value) query.set("status", statusFilter.value);
  if (eventFilter.value) query.set("eventType", eventFilter.value);

  try {
    const response = await fetch(`/api/claims?${query.toString()}`);
    const result = await response.json();
    if (!response.ok) {
      throw new Error(result.error || "读取失败");
    }
    state.claims = result;
    renderClaims();
    renderSummary();
  } catch (error) {
    claimList.innerHTML = `<div class="empty">${escapeHTML(error.message)}</div>`;
  }
}

function renderClaims() {
  claimList.replaceChildren();
  if (state.claims.length === 0) {
    const empty = document.createElement("div");
    empty.className = "empty";
    empty.textContent = "暂无符合条件的赔付申请";
    claimList.append(empty);
    return;
  }

  state.claims.forEach((claim) => {
    const node = template.content.firstElementChild.cloneNode(true);
    node.querySelector("h3").textContent = `${claim.shipmentNo} · ${claim.storeName}`;
    node.querySelector(".meta").textContent = `${eventLabels[claim.eventType]} · ${claim.contactName} · ${formatTime(claim.createdAt)}`;
    node.querySelector(".amount-block strong").textContent = formatMoney(claim.requestedAmount);
    node.querySelector(".description").textContent = claim.description;

    const status = node.querySelector(".status-pill");
    status.textContent = statusLabels[claim.status];
    status.classList.add(`status-${claim.status}`);

    const eventTimeDisplay = claim.eventOccurredAt
      ? formatTime(claim.eventOccurredAt)
      : "时间未记录";

    const details = node.querySelector(".details");
    details.append(
      detailItem("异常发生时间", eventTimeDisplay),
      detailItem("到货温度", `${claim.temperatureCelsius.toFixed(1)} C`),
      detailItem("处理状态", statusLabels[claim.status]),
      detailItem("赔付金额", formatMoney(claim.approvedAmount)),
      detailItem("处理说明", claim.handlerNote || "未处理")
    );

    if (claim.eventOccurredAt) {
      const validityMs = getValidityMs();
      const submitDelay = getSubmitDelayMs(claim);
      const overdue = isClaimOverdue(claim);

      let timingLabel, timingValue;
      if (overdue) {
        const overdueMs = submitDelay - validityMs;
        const overdueHours = Math.floor(overdueMs / (1000 * 60 * 60));
        timingLabel = "提交时效";
        timingValue = `超期 ${overdueHours} 小时`;
        const timingItem = detailItem(timingLabel, timingValue);
        timingItem.style.color = "var(--danger)";
        timingItem.style.fontWeight = "700";
        details.append(timingItem);
      } else {
        const remaining = validityMs - submitDelay;
        const remainingHours = Math.floor(remaining / (1000 * 60 * 60));
        timingLabel = "提交时效";
        timingValue = `剩余 ${remainingHours} 小时`;
        const timingItem = detailItem(timingLabel, timingValue);
        timingItem.style.color = "var(--ok)";
        details.append(timingItem);
      }
    }

    const resolveForm = node.querySelector(".resolve-form");
    if (claim.status !== "pending") {
      resolveForm.hidden = true;
    } else {
      resolveForm.addEventListener("submit", (event) => resolveClaim(event, claim.id));
      resolveForm.elements.status.addEventListener("change", () => syncApprovedAmount(resolveForm));
      syncApprovedAmount(resolveForm);
    }

    claimList.append(node);
  });
}

async function resolveClaim(event, id) {
  event.preventDefault();
  const form = event.currentTarget;
  const status = form.elements.status.value;
  const payload = {
    status,
    approvedAmount: status === "approved" ? Number(form.elements.approvedAmount.value) : 0,
    handlerNote: form.elements.handlerNote.value,
  };

  try {
    const response = await fetch(`/api/claims/${encodeURIComponent(id)}`, {
      method: "PATCH",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
    const result = await response.json();
    if (!response.ok) {
      throw new Error(result.error || "处理失败");
    }
    setMessage("处理结果已保存。", "success");
    await loadClaims();
  } catch (error) {
    setMessage(error.message, "error");
  }
}

function syncApprovedAmount(form) {
  const approved = form.elements.status.value === "approved";
  form.elements.approvedAmount.disabled = !approved;
  form.elements.approvedAmount.required = approved;
  if (!approved) {
    form.elements.approvedAmount.value = "";
  }
}

function renderSummary() {
  const allClaims = state.claims;
  const pending = allClaims.filter((claim) => claim.status === "pending").length;
  const approvedAmount = allClaims.reduce((sum, claim) => sum + claim.approvedAmount, 0);

  const newDataClaims = allClaims.filter((claim) => claim.eventOccurredAt);
  const oldDataClaims = allClaims.filter((claim) => !claim.eventOccurredAt);

  let overdueCount = 0;
  newDataClaims.forEach((claim) => {
    if (isClaimOverdue(claim)) {
      overdueCount++;
    }
  });

  document.querySelector("#totalCount").textContent = String(allClaims.length);
  document.querySelector("#pendingCount").textContent = String(pending);
  document.querySelector("#approvedAmount").textContent = formatMoney(approvedAmount);

  let statsEl = document.querySelector("#timingStats");
  if (!statsEl) {
    const summaryDiv = document.querySelector(".summary");
    statsEl = document.createElement("div");
    statsEl.id = "timingStats";
    summaryDiv.append(statsEl);
  }
  statsEl.innerHTML = `
    <span id="overdueCount">${overdueCount}</span>
    <small>超期申请</small>
    <div style="font-size:11px;color:var(--muted);margin-top:4px;">
      新数据: ${newDataClaims.length} 笔 · 旧数据: ${oldDataClaims.length} 笔
    </div>
  `;
}

function detailItem(label, value) {
  const item = document.createElement("span");
  const title = document.createElement("strong");
  title.textContent = label;
  item.append(title, document.createTextNode(value));
  return item;
}

function getSubmitDelayMs(claim) {
  if (!claim.eventOccurredAt) return null;
  const eventTime = new Date(claim.eventOccurredAt);
  const submitted = new Date(claim.createdAt);
  return submitted - eventTime;
}

function getValidityMs() {
  return state.config.claimValidityHours * 60 * 60 * 1000;
}

function isClaimOverdue(claim) {
  const delay = getSubmitDelayMs(claim);
  if (delay === null) return false;
  return delay >= getValidityMs();
}

function formatMoney(value) {
  return new Intl.NumberFormat("zh-CN", {
    style: "currency",
    currency: "CNY",
    maximumFractionDigits: 2,
  }).format(value || 0);
}

function formatTime(value) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat("zh-CN", {
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  }).format(date);
}

function setMessage(text, type) {
  formMessage.textContent = text;
  formMessage.className = `message ${type || ""}`.trim();
}

function escapeHTML(value) {
  return value.replace(/[&<>"']/g, (char) => {
    const replacements = {
      "&": "&amp;",
      "<": "&lt;",
      ">": "&gt;",
      '"': "&quot;",
      "'": "&#039;",
    };
    return replacements[char];
  });
}

async function init() {
  await loadConfig();
  setDefaultEventTime();
  await loadClaims();
}

init();
