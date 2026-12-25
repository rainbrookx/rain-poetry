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
    method: "GET",
  });

  if (!response.ok) {
    throw new Error(`下载失败：${response.status}`);
  }

  const disposition = response.headers.get("Content-Disposition");
  let fileName = "download";

  if (disposition) {
    let f = parseFileName(disposition);
    if (f !== null && f !== "") {
      fileName = f;
    }
  }

  const blob = await response.blob();
  const objectUrl = URL.createObjectURL(blob);

  try {
    const a = document.createElement("a");
    a.href = objectUrl;
    a.download = fileName;
    document.body.appendChild(a);
    a.click();
    a.remove();
  } finally {
    setTimeout(() => URL.revokeObjectURL(objectUrl), 1000);
  }
}

function parseFileName(disposition) {
  if (!disposition) return null;

  // 1) 优先 filename*（RFC 5987/6266）
  let m = disposition.match(/filename\*\s*=\s*([^;]+)/i);
  if (m) {
    let v = m[1].trim().replace(/^["']|["']$/g, "");
    const parts = v.split("'");
    // charset'lang'value → 取最后一段（value 里也可能含 '）
    const encoded = parts.length >= 3 ? parts.slice(2).join("'") : v;
    try {
      return decodeURIComponent(encoded);
    } catch (_) {
      /* 落到 filename= */
    }
  }

  // 2) 再 filename=（带引号时引号内允许 ' 和 ;）
  m = disposition.match(/filename\s*=\s*(?:"([^"]*)"|([^;]+))/i);
  if (m) {
    const v = (m[1] ?? m[2]).trim();
    try {
      return decodeURIComponent(v); // 兼容少数服务端对 filename= 也做 percent-encoding
    } catch (_) {
      return v;
    }
  }
  return null;
}

const loadingHTML = /* HTML */ `
  <tr>
    <td colspan="7" class="py-8 text-center">
      <div
        class="inline-flex items-center gap-1.5 text-sm font-medium text-indigo-600"
      >
        <span>加载中</span>
        <span class="flex gap-0.5">
          <span
            class="h-1 w-1 animate-bounce rounded-full bg-indigo-500 [animation-delay:-0.3s]"
          ></span>
          <span
            class="h-1 w-1 animate-bounce rounded-full bg-indigo-500 [animation-delay:-0.15s]"
          ></span>
          <span
            class="h-1 w-1 animate-bounce rounded-full bg-indigo-500"
          ></span>
        </span>
      </div>
    </td>
  </tr>
`;

export default {
  BASE_URL,
  request,
  downloadFile,
  loadingHTML,
};
