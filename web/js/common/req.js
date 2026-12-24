const BASE_URL = "http://127.0.0.1:8080";

async function request(url, options = {}) {
  const config = {
    method: options.method || "GET",
    headers: {
      "Content-Type": "application/json",
      ...options.headers,
    },
    ...options,
  };

  // 如果是对象，自动转 JSON
  if (config.body && typeof config.body === "object") {
    config.body = JSON.stringify(config.body);
  }

  const res = await fetch(BASE_URL + url, config);

  // HTTP 层面失败
  if (!res.ok) {
    // 尝试解析错误信息
    let errMsg = `请求失败：${res.status}`;
    try {
      const errData = await res.json();
      errMsg = errData.message || errMsg;
    } catch {}
    throw new Error(errMsg);
  }

  const result = await res.json();

  // 业务层面失败
  if (result.code !== "0") {
    throw new Error(result.message || "业务异常");
  }

  return result.data;
}

async function downloadFile(url) {
  const response = await fetch(BASE_URL + url, {
    method: 'GET'
  });

  if (!response.ok) {
    throw new Error(`下载失败：${response.status}`);
  }

  const disposition = response.headers.get('Content-Disposition');
  let fileName = 'download';

  if (disposition) {
    const match = disposition.match(/filename\*?=(?:UTF-8'')?["']?([^"';]+)/i);
    if (match) {
      fileName = decodeURIComponent(match[1]);
    }
  }

  const blob = await response.blob();
  const objectUrl = URL.createObjectURL(blob);

  try {
    const a = document.createElement('a');
    a.href = objectUrl;
    a.download = fileName;
    document.body.appendChild(a);
    a.click();
    a.remove();
  } finally {
    setTimeout(() => URL.revokeObjectURL(objectUrl), 1000);
  }
}


export default {
    BASE_URL,
    request,
    downloadFile,
}
