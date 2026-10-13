"use strict";

// 当前页面协议：明文 8080 访问时提示切换到 TLS 地址体验服务端推送
const isTLS = location.protocol === "https:";
document.getElementById("tls-link").textContent = isTLS
    ? "https://127.0.0.1:8443/（当前已是 TLS 连接）"
    : "https://127.0.0.1:8443/（点此体验 HTTP/2 服务端推送，需信任自签证书）";

function appendLine(el, text) {
    const line = document.createElement("div");
    line.textContent = text;
    el.appendChild(line);
    while (el.childElementCount > 100) {
        el.removeChild(el.firstChild);
    }
    el.scrollTop = el.scrollHeight;
}

// ============ 1. API 演示 ============
const apiOutput = document.getElementById("api-output");

async function callApi(path, options) {
    try {
        const resp = await fetch(path, options);
        const body = await resp.json();
        appendLine(apiOutput, `[${new Date().toLocaleTimeString()}] ${options ? options.method : "GET"} ${path} -> ${resp.status}`);
        appendLine(apiOutput, JSON.stringify(body, null, 2));
    } catch (err) {
        appendLine(apiOutput, `请求失败: ${err}`);
    }
}

document.getElementById("btn-list").addEventListener("click", () => {
    callApi("/users?page=1&size=5");
});

document.getElementById("btn-create").addEventListener("click", () => {
    const name = "用户" + Math.floor(Math.random() * 9000 + 1000);
    callApi("/users", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ name: name, email: name + "@example.com", age: 18 + Math.floor(Math.random() * 40) }),
    });
});

document.getElementById("btn-create-invalid").addEventListener("click", () => {
    callApi("/users", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ name: "", email: "bad@example.com" }),
    });
});

document.getElementById("btn-doc").addEventListener("click", async () => {
    const resp = await fetch("/doc");
    const doc = await resp.json();
    appendLine(apiOutput, `GET /doc -> ${resp.status}，OpenAPI ${doc.openapi || "?"}，接口数量 ${doc.paths ? Object.keys(doc.paths).length : 0}`);
    if (doc.paths) {
        for (const [path, methods] of Object.entries(doc.paths)) {
            appendLine(apiOutput, `  ${Object.keys(methods).join(",").toUpperCase().padEnd(8)} ${path}`);
        }
    }
});

document.getElementById("btn-upload").addEventListener("click", async () => {
    const input = document.getElementById("upload-input");
    if (!input.files.length) {
        appendLine(apiOutput, "请先选择文件，再点击上传");
        return;
    }
    const fd = new FormData();
    fd.append("file", input.files[0]);
    fd.append("description", "来自仪表盘页面的上传");
    try {
        const resp = await fetch("/upload", { method: "POST", body: fd });
        const body = await resp.json();
        appendLine(apiOutput, `[${new Date().toLocaleTimeString()}] POST /upload -> ${resp.status}`);
        appendLine(apiOutput, JSON.stringify(body, null, 2));
    } catch (err) {
        appendLine(apiOutput, `上传失败: ${err}`);
    }
});

// 路由形态：可选参数 {name?}（留空走 default）与通配尾段 {path...}（捕获任意深度子路径）
document.getElementById("btn-greet").addEventListener("click", () => {
    const name = document.getElementById("greet-name").value.trim();
    callApi("/greet" + (name ? "/" + encodeURIComponent(name) : ""));
});

document.getElementById("btn-proxy").addEventListener("click", () => {
    const path = document.getElementById("proxy-path").value.trim().replace(/^\/+/, "");
    callApi("/proxy" + (path ? "/" + path : ""));
});

// ============ 2. SSE 演示 ============
const sseOutput = document.getElementById("sse-output");
const sseState = document.getElementById("sse-state");
const sseCount = document.getElementById("sse-count");
let sseReceived = 0;

const es = new EventSource("/sse");
es.onopen = () => {
    sseState.textContent = "open";
    sseState.className = "badge open";
};
es.onerror = () => {
    sseState.textContent = "closed（EventSource 将自动重连）";
    sseState.className = "badge closed";
};
es.addEventListener("clock", (e) => {
    sseReceived++;
    sseCount.textContent = String(sseReceived);
    appendLine(sseOutput, `[${new Date().toLocaleTimeString()}] event: clock  data: ${e.data}`);
});
es.addEventListener("notice", (e) => {
    sseReceived++;
    sseCount.textContent = String(sseReceived);
    const msg = JSON.parse(e.data);
    appendLine(sseOutput, `[${new Date().toLocaleTimeString()}] event: notice  data: ${msg.content}`);
});

// ============ 3. WebSocket 演示 ============
const wsOutput = document.getElementById("ws-output");
const wsState = document.getElementById("ws-state");
const wsClients = document.getElementById("ws-clients");
const wsInput = document.getElementById("ws-input");

function connectWs() {
    const scheme = isTLS ? "wss" : "ws";
    const socket = new WebSocket(`${scheme}://${location.host}/ws`);

    socket.onopen = () => {
        wsState.textContent = "open";
        wsState.className = "badge open";
        appendLine(wsOutput, `[${new Date().toLocaleTimeString()}] 已连接 ${socket.url}`);
    };
    socket.onmessage = (e) => {
        const msg = JSON.parse(e.data);
        if (msg.type === "join") {
            appendLine(wsOutput, `[${msg.time}] 系统消息：${msg.content}（当前客户端数 ${msg.clients ?? "-"}）`);
        } else if (msg.type === "leave") {
            appendLine(wsOutput, `[${msg.time}] 系统消息：${msg.content}`);
        } else if (msg.type === "echo") {
            appendLine(wsOutput, `[${msg.time}] 回显 #${msg.seq}：${msg.content}`);
        } else if (msg.type === "server-time") {
            appendLine(wsOutput, `[${msg.time}] 服务器广播：当前在线客户端数 ${msg.clients ?? "-"}，服务器时间 ${msg.time}`);
        }
    };
    socket.onclose = () => {
        wsState.textContent = "closed（2 秒后自动重连）";
        wsState.className = "badge closed";
        setTimeout(connectWs, 2000);
    };
    socket.onerror = () => {
        appendLine(wsOutput, `[${new Date().toLocaleTimeString()}] 连接出错`);
    };

    function send() {
        const text = wsInput.value.trim();
        if (!text || socket.readyState !== WebSocket.OPEN) {
            return;
        }
        socket.send(text);
        appendLine(wsOutput, `[${new Date().toLocaleTimeString()}] 我：${text}`);
        wsInput.value = "";
    }
    document.getElementById("ws-send").onclick = send;
    wsInput.onkeydown = (e) => {
        if (e.key === "Enter") {
            send();
        }
    };
}

connectWs();

// ============ 4. HTTP/2 推送演示 ============
const pushOutput = document.getElementById("push-output");
if (performance && performance.getEntriesByType) {
    const resources = performance.getEntriesByType("resource")
        .filter((r) => r.name.includes("/assets/"))
        .map((r) => {
            const url = new URL(r.name);
            return `  ${url.pathname.padEnd(20)} ${Math.round(r.duration)}ms（传输 ${Math.round(r.transferSize / 1024)}KB，协议 ${r.nextHopProtocol}）`;
        });
    if (resources.length) {
        appendLine(pushOutput, "本页资源加载耗时（performance API）：");
        resources.forEach((r) => appendLine(pushOutput, r));
    }
    appendLine(pushOutput, `当前连接协议：${isTLS ? "HTTPS（HTTP/2 已启用）" : "HTTP（HTTP/1.1，无服务端推送）"}`);
} else {
    appendLine(pushOutput, "浏览器不支持 performance API，无法展示资源加载耗时");
}
