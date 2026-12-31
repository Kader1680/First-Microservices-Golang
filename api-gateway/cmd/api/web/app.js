const state = { orders: [], inventory: [], notifications: [], services: {} };
const viewNames = { overview: "Overview", orders: "Orders", inventory: "Inventory", notifications: "Notifications" };
const $ = (selector) => document.querySelector(selector);
const money = (value) => new Intl.NumberFormat(undefined, { style: "currency", currency: "USD" }).format(Number(value) || 0);
const date = (value) => value ? new Date(value).toLocaleDateString(undefined, { month: "short", day: "numeric", year: "numeric" }) : "—";
const escapeHTML = (value) => String(value ?? "").replace(/[&<>"']/g, (char) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[char]);
const shortID = (value) => value ? `#${String(value).slice(0, 8).toUpperCase()}` : "—";
const statusClass = (value) => {
  const status = String(value || "pending").toLowerCase();
  const colors = {
    pending: "bg-amber-50 text-amber-700",
    confirmed: "bg-emerald-50 text-emerald-700",
    sent: "bg-emerald-50 text-emerald-700",
    shipped: "bg-blue-50 text-blue-700",
    cancelled: "bg-red-50 text-red-700",
    failed: "bg-red-50 text-red-700"
  };
  return `inline-flex items-center rounded-full px-[7px] py-1 text-[8px] font-bold capitalize before:mr-[5px] before:h-[5px] before:w-[5px] before:rounded-full before:bg-current before:content-[''] ${colors[status] || colors.pending}`;
};

async function request(path, options = {}) {
  const response = await fetch(path, {
    ...options,
    headers: { "Content-Type": "application/json", ...(options.headers || {}) }
  });
  if (!response.ok) {
    let message = `${response.status} ${response.statusText}`;
    try { message = (await response.json()).error || message; } catch (_) {}
    throw new Error(message);
  }
  if (response.status === 204) return null;
  return response.json();
}

function showNotice(message, type = "success") {
  const notice = $("#notice");
  notice.textContent = message;
  const colors = {
    success: "border-emerald-200 bg-emerald-50 text-emerald-800",
    error: "border-red-200 bg-red-50 text-red-800",
    info: "border-blue-200 bg-blue-50 text-blue-800"
  };
  notice.className = `mb-4 rounded-md border px-[13px] py-[10px] text-[10px] ${colors[type] || colors.success}`;
  notice.hidden = false;
  window.clearTimeout(showNotice.timer);
  showNotice.timer = window.setTimeout(() => { notice.hidden = true; }, 5000);
}

function showView(view) {
  document.querySelectorAll(".view").forEach((section) => { section.hidden = section.id !== `${view}View`; });
  document.querySelectorAll(".nav-item").forEach((button) => {
    const active = button.dataset.view === view;
    button.classList.toggle("active", active);
    button.classList.toggle("bg-emerald-50", active);
    button.classList.toggle("text-leaf", active);
    button.classList.toggle("text-stone-500", !active);
  });
  $("#breadcrumbCurrent").textContent = viewNames[view];
}

async function loadData() {
  $("#serviceSummary").textContent = "Checking API services…";
  const endpoints = [["orders", "/orders"], ["inventory", "/inventory"], ["notifications", "/notifications"]];
  await Promise.all(endpoints.map(async ([name, endpoint]) => {
    try {
      const data = await request(endpoint);
      state[name] = Array.isArray(data) ? data : [];
      state.services[name] = true;
    } catch (error) {
      state[name] = [];
      state.services[name] = false;
      state.services[`${name}Error`] = error.message;
    }
  }));
  render();
}

function render() {
  const orders = [...state.orders].sort((a, b) => new Date(b.created_at || b.createdAt || 0) - new Date(a.created_at || a.createdAt || 0));
  const inventory = [...state.inventory].sort((a, b) => String(a.name || "").localeCompare(String(b.name || "")));
  const notifications = [...state.notifications].sort((a, b) => new Date(b.createdAt || 0) - new Date(a.createdAt || 0));
  $("#metricOrders").textContent = String(orders.length);
  $("#metricRevenue").textContent = money(orders.reduce((sum, order) => sum + Number(order.totalAmount || 0), 0));
  $("#metricProducts").textContent = String(inventory.length);
  $("#metricNotifications").textContent = String(notifications.filter((item) => String(item.status).toUpperCase() === "SENT").length);
  $("#stockSummary").textContent = `${inventory.reduce((sum, item) => sum + Number(item.quantity || 0), 0)} available units`;
  $("#orderNavCount").textContent = String(orders.length);
  $("#ordersTotal").textContent = `${orders.length} ${orders.length === 1 ? "order" : "orders"}`;
  $("#inventoryTotal").textContent = `${inventory.length} ${inventory.length === 1 ? "product" : "products"}`;
  $("#notificationsTotal").textContent = `${notifications.length} ${notifications.length === 1 ? "message" : "messages"}`;
  $("#recentOrders").innerHTML = orderTable(orders.slice(0, 5), false);
  $("#ordersTable").innerHTML = orderTable(orders, true);
  $("#inventoryTable").innerHTML = inventoryTable(inventory);
  $("#notificationsTable").innerHTML = notificationTable(notifications);
  $("#stockSnapshot").innerHTML = inventory.length ? inventory.slice(0, 5).map(stockRow).join("") : emptyState("Nothing in the catalog yet", "Add products to start tracking available stock.");
  const healthy = Object.values(state.services).filter((value) => value === true).length;
  const total = Object.keys(state.services).filter((key) => !key.endsWith("Error")).length;
  $("#serviceSummary").textContent = `${healthy} of ${total} API services responding`;
  $("#serviceList").innerHTML = [
    ["orders", "Order service", "HTTP · :3001"],
    ["inventory", "Inventory service", "HTTP + gRPC · :3002 / :50052"],
    ["notifications", "Notification service", "HTTP · :3003"]
  ].map(([key, name, detail]) => `<div class="flex items-center gap-[9px] rounded-md border border-stone-100 bg-stone-50 p-[11px_12px]"><span class="h-[7px] w-[7px] shrink-0 rounded-full ${state.services[key] ? "bg-emerald-500 ring-[3px] ring-emerald-100" : "bg-red-500 ring-[3px] ring-red-100"}"></span><div><strong class="block text-[9px] font-semibold text-stone-700">${name}</strong><small class="mt-[3px] block text-[8px] text-stone-400">${state.services[key] ? detail : escapeHTML(state.services[`${key}Error`] || "Unavailable")}</small></div></div>`).join("");
}

function emptyState(title, detail) {
  return `<div class="px-3 py-7 text-center text-[10px] text-stone-400"><strong class="mb-[5px] block text-[11px] text-stone-600">${escapeHTML(title)}</strong>${escapeHTML(detail)}</div>`;
}

function orderTable(orders, actions) {
  if (!orders.length) return emptyState("No orders to show", "Create an order and it will appear here.");
  const rows = orders.map((order) => {
    const id = escapeHTML(order.id);
    const orderStatus = String(order.status || "pending");
    const options = ["pending", "Confirmed", "Shipped", "Cancelled"].map((item) => `<option value="${item}" ${item.toLowerCase() === orderStatus.toLowerCase() ? "selected" : ""}>${item}</option>`).join("");
    const action = actions ? `<select class="rounded-md border border-stone-200 bg-white px-[7px] py-[5px] text-[8px] font-bold text-leaf" aria-label="Update status" data-order-status="${id}">${options}</select>` : "";
    return `<tr class="border-b border-stone-100 last:border-0"><td class="px-2 py-[11px] text-[10px] font-semibold text-stone-700">${shortID(id)}</td><td class="px-2 py-[11px] text-[10px] text-stone-500">${escapeHTML(order.userId)}</td><td class="px-2 py-[11px] text-[10px] text-stone-500">${Number(order.items?.length || 0)} items</td><td class="px-2 py-[11px] text-[10px] text-stone-500">${money(order.totalAmount)}</td><td class="px-2 py-[11px] text-[10px] text-stone-500"><span class="${statusClass(orderStatus)}">${escapeHTML(orderStatus)}</span></td><td class="px-2 py-[11px] text-[10px] text-stone-500">${date(order.created_at || order.createdAt)}</td>${actions ? `<td class="px-2 py-[11px] text-[10px]">${action}</td>` : ""}</tr>`;
  }).join("");
  return `<table class="w-full border-collapse whitespace-nowrap"><thead><tr>${["ORDER", "CUSTOMER", "ITEMS", "TOTAL", "STATUS", "PLACED", ...(actions ? ["ACTION"] : [])].map((heading) => `<th class="border-b border-stone-100 px-2 py-[9px] text-left text-[8px] font-bold tracking-[.65px] text-stone-400">${heading}</th>`).join("")}</tr></thead><tbody>${rows}</tbody></table>`;
}

function stockRow(item) {
  const quantity = Number(item.quantity || 0);
  const reserved = Number(item.reserved || 0);
  const available = Math.max(0, quantity - reserved);
  const width = quantity ? Math.min(100, Math.round(available / quantity * 100)) : 0;
  return `<div class="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-3 border-b border-stone-100 py-[11px] last:border-0"><div><div class="mb-[5px] text-[10px] font-semibold text-stone-700">${escapeHTML(item.name || `Product ${item.product_id}`)}</div><div class="text-[8px] text-stone-400">Product ${escapeHTML(item.product_id)}</div><div class="mt-[7px] h-[3px] w-full overflow-hidden rounded bg-stone-100"><span class="block h-full rounded ${available < 5 ? "bg-amber-500" : "bg-emerald-500"} w-[${width}%]"></span></div></div><div class="text-right text-[10px] font-semibold text-stone-600">${available} available<small class="mt-[3px] block text-[8px] font-normal text-stone-400">${reserved} reserved</small></div></div>`;
}

function inventoryTable(items) {
  if (!items.length) return emptyState("Your catalog is empty", "Add a product to begin tracking inventory.");
  const rows = items.map((item) => `<tr class="border-b border-stone-100 last:border-0">${[escapeHTML(item.name || "Unnamed product"), escapeHTML(item.product_id), Number(item.quantity || 0), Number(item.reserved || 0), Math.max(0, Number(item.quantity || 0) - Number(item.reserved || 0)), date(item.updated_at)].map((value) => `<td class="px-2 py-[11px] text-[10px] text-stone-500">${value}</td>`).join("")}<td class="px-2 py-[11px] text-[10px]"><button class="rounded-md border border-emerald-100 bg-white px-[7px] py-[5px] text-[8px] font-bold text-leaf hover:bg-emerald-50" data-stock="${escapeHTML(item.product_id)}" data-quantity="${Number(item.quantity || 0)}">Adjust stock</button></td></tr>`).join("");
  return `<table class="w-full border-collapse whitespace-nowrap"><thead><tr>${["PRODUCT", "PRODUCT ID", "ON HAND", "RESERVED", "AVAILABLE", "UPDATED", "ACTION"].map((heading) => `<th class="border-b border-stone-100 px-2 py-[9px] text-left text-[8px] font-bold tracking-[.65px] text-stone-400">${heading}</th>`).join("")}</tr></thead><tbody>${rows}</tbody></table>`;
}

function notificationTable(items) {
  if (!items.length) return emptyState("No notifications yet", "Order events and customer messages will show up here.");
  const rows = items.map((item) => `<tr class="border-b border-stone-100 last:border-0"><td class="px-2 py-[11px] text-[10px] font-semibold text-stone-700">${shortID(item.id)}</td><td class="px-2 py-[11px] text-[10px] text-stone-500">${escapeHTML(item.userId)}</td><td class="px-2 py-[11px] text-[10px] text-stone-500">${escapeHTML(item.channel || "—")}</td><td class="max-w-[260px] truncate px-2 py-[11px] text-[10px] text-stone-500">${escapeHTML(item.message || "")}</td><td class="px-2 py-[11px] text-[10px]"><span class="${statusClass(item.status)}">${escapeHTML(item.status || "Pending")}</span></td><td class="px-2 py-[11px] text-[10px] text-stone-500">${date(item.createdAt)}</td><td class="px-2 py-[11px] text-[10px]"><select class="rounded-md border border-stone-200 bg-white px-[7px] py-[5px] text-[8px] font-bold text-leaf" aria-label="Update notification status" data-notification-status="${escapeHTML(item.id)}"><option value="PENDING" ${String(item.status).toUpperCase() === "PENDING" ? "selected" : ""}>Pending</option><option value="SENT" ${String(item.status).toUpperCase() === "SENT" ? "selected" : ""}>Sent</option><option value="FAILED" ${String(item.status).toUpperCase() === "FAILED" ? "selected" : ""}>Failed</option></select></td></tr>`).join("");
  return `<table class="w-full border-collapse whitespace-nowrap"><thead><tr>${["MESSAGE", "CUSTOMER", "CHANNEL", "CONTENT", "STATUS", "CREATED", "ACTION"].map((heading) => `<th class="border-b border-stone-100 px-2 py-[9px] text-left text-[8px] font-bold tracking-[.65px] text-stone-400">${heading}</th>`).join("")}</tr></thead><tbody>${rows}</tbody></table>`;
}

function field(name, label, type = "text", attributes = "") {
  return `<div class="mb-[13px] grid gap-[6px]"><label class="text-[10px] font-semibold text-stone-600" for="${name}">${label}</label><input class="w-full rounded-md border border-stone-200 bg-stone-50 px-[10px] py-[10px] text-[11px] text-stone-700 outline-none focus:border-emerald-600 focus:ring-2 focus:ring-emerald-100" id="${name}" name="${name}" type="${type}" ${attributes} required></div>`;
}

function openForm(kind, preset = {}) {
  const dialog = $("#formDialog");
  const title = { order: "Create an order", product: "Add a product", stock: "Adjust stock", notification: "New notification" }[kind];
  $("#dialogTitle").textContent = title;
  $("#dialogSubmit").textContent = kind === "stock" ? "Update stock" : kind === "order" ? "Place order" : "Save";
  let html = "";
  if (kind === "order") {
    const options = state.inventory.map((item) => `<option value="${escapeHTML(item.product_id)}">${escapeHTML(item.name)} · ${Number(item.quantity) - Number(item.reserved)} available</option>`).join("");
    html = `${field("userId", "Customer ID", "number", 'min="1" step="1" placeholder="e.g. 1042"')}${field("productId", "Product ID", "number", `min="1" step="1" placeholder="${state.inventory.length ? "Select from catalog below" : "e.g. 101"}"`)}<p class="mb-[13px] -mt-2 text-[9px] text-stone-400">${state.inventory.length ? "Choose an in-stock product or enter its ID." : "No catalog loaded; enter a product ID already registered in inventory."}</p>${state.inventory.length ? `<div class="mb-[13px] grid gap-[6px]"><label class="text-[10px] font-semibold text-stone-600" for="catalogProduct">Catalog products</label><select class="w-full rounded-md border border-stone-200 bg-stone-50 px-[10px] py-[10px] text-[11px] text-stone-700" id="catalogProduct"><option value="">Choose a product</option>${options}</select></div>` : ""}${field("quantity", "Quantity", "number", 'min="1" step="1" value="1"')}${field("price", "Unit price (USD)", "number", 'min="0" step="0.01" placeholder="24.00"')}`;
  } else if (kind === "product") {
    html = `${field("productId", "Product ID", "number", 'min="1" step="1" placeholder="e.g. 101"')}${field("productName", "Product name", "text", 'placeholder="Everyday canvas tote"')}${field("quantity", "Starting quantity", "number", 'min="0" step="1" value="0"')}`;
  } else if (kind === "stock") {
    html = `${field("quantity", "New on-hand quantity", "number", `min="0" step="1" value="${Number(preset.quantity)}`)}<p class="mb-[13px] -mt-2 text-[9px] text-stone-400">Reserved units stay tracked separately; set the total on-hand count.</p>`;
  } else {
    html = `${field("userId", "Customer ID", "number", 'min="1" step="1" placeholder="e.g. 1042"')}${field("orderId", "Order ID (optional)", "text", 'placeholder="Order reference"')}<div class="mb-[13px] grid gap-[6px]"><label class="text-[10px] font-semibold text-stone-600" for="channel">Channel</label><select class="w-full rounded-md border border-stone-200 bg-stone-50 px-[10px] py-[10px] text-[11px] text-stone-700" id="channel" name="channel"><option value="email">Email</option><option value="sms">SMS</option><option value="in_app">In-app</option></select></div><div class="mb-[13px] grid gap-[6px]"><label class="text-[10px] font-semibold text-stone-600" for="message">Message</label><textarea class="w-full rounded-md border border-stone-200 bg-stone-50 px-[10px] py-[10px] text-[11px] text-stone-700" id="message" name="message" rows="3" placeholder="Your order is on its way." required></textarea></div>`;
  }
  $("#dialogFields").innerHTML = html;
  const catalog = $("#catalogProduct");
  if (catalog) catalog.addEventListener("change", () => { if (catalog.value) $("#productId").value = catalog.value; });
  dialog.dataset.kind = kind;
  dialog.dataset.productId = preset.productId || "";
  dialog.showModal();
}

async function submitDialog(event) {
  event.preventDefault();
  const dialog = $("#formDialog");
  const kind = dialog.dataset.kind;
  const form = new FormData($("#dialogForm"));
  const number = (name) => Number(form.get(name));
  const button = $("#dialogSubmit");
  button.disabled = true;
  try {
    if (kind === "order") {
      const productId = number("productId");
      await request("/orders", { method: "POST", body: JSON.stringify({ userId: number("userId"), items: [{ product_id: productId, quantity: number("quantity"), price: number("price") }] }) });
      showNotice("Order created. Inventory reservation and notification event were submitted.");
    } else if (kind === "product") {
      await request("/inventory", { method: "POST", body: JSON.stringify({ product_id: number("productId"), name: form.get("productName"), quantity: number("quantity") }) });
      showNotice("Product added to inventory.");
    } else if (kind === "stock") {
      await request(`/inventory/${encodeURIComponent(dialog.dataset.productId)}`, { method: "PATCH", body: JSON.stringify({ quantity: number("quantity") }) });
      showNotice("Inventory quantity updated.");
    } else {
      await request("/notifications", { method: "POST", body: JSON.stringify({ userId: number("userId"), orderId: form.get("orderId"), channel: form.get("channel"), message: form.get("message") }) });
      showNotice("Notification created.");
    }
    dialog.close();
    await loadData();
  } catch (error) {
    showNotice(error.message, "error");
  } finally {
    button.disabled = false;
  }
}

document.addEventListener("click", async (event) => {
  const nav = event.target.closest("[data-view], [data-view-link]");
  if (nav) { showView(nav.dataset.view || nav.dataset.viewLink); return; }
  const action = event.target.closest("[data-action]");
  if (action) { openForm(({ "new-order": "order", "new-product": "product", "new-notification": "notification" })[action.dataset.action]); return; }
  const stock = event.target.closest("[data-stock]");
  if (stock) { openForm("stock", { productId: stock.dataset.stock, quantity: stock.dataset.quantity }); return; }
  if (event.target.closest("#refreshButton")) {
    $("#refreshButton").disabled = true;
    await loadData();
    $("#refreshButton").disabled = false;
  }
});

document.addEventListener("change", async (event) => {
  const order = event.target.closest("[data-order-status]");
  const notification = event.target.closest("[data-notification-status]");
  try {
    if (order) {
      await request(`/orders/${encodeURIComponent(order.dataset.orderStatus)}`, { method: "PATCH", body: JSON.stringify({ status: order.value }) });
      showNotice("Order status updated.");
    } else if (notification) {
      await request(`/notifications/${encodeURIComponent(notification.dataset.notificationStatus)}`, { method: "PATCH", body: JSON.stringify({ status: notification.value }) });
      showNotice("Notification status updated.");
    } else return;
    await loadData();
  } catch (error) {
    showNotice(error.message, "error");
    await loadData();
  }
});

$("#dialogForm").addEventListener("submit", submitDialog);
$("#formDialog").addEventListener("close", () => $("#dialogForm").reset());
loadData();
