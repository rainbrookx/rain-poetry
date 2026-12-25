import req from "./common/req.js";
import msgTool from "./common/msg-tool.js";
import validation from "./common/validation.js";

// 接口返回的数据
let poetryList = [];

let currentPage = 1;

const searchFormEl = document.getElementById("searchForm");
const poetryTableBodyEl = document.getElementById("poetryTableBody");
const totalCountBottomEl = document.getElementById("totalCountBottom");
const currentPageEl = document.getElementById("currentPage");
const totalPagesEl = document.getElementById("totalPages");
const prevPageEl = document.getElementById("prevPage");
const nextPageEl = document.getElementById("nextPage");
const jumpPageInputEl = document.getElementById("jumpPageInput");
const jumpPageBtnEl = document.getElementById("jumpPageBtn");

function escapeHtml(str) {
  if (str === null || str === undefined) return "";
  return String(str)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#039;");
}

// 渲染表格
let renderToken = 0; // 加请求令牌防竞态
async function renderTable(isFetch) {
  const token = ++renderToken;

  if (isFetch === true) {
    poetryTableBodyEl.innerHTML = req.loadingHTML;

    // 获取前端页面的查询参数
    const formData = new FormData(searchFormEl);
    const data = Object.fromEntries(formData.entries());
    const res = validateDownloadDocxFile(data);
    if (!res.ok) {
      msgTool.myMessageError(res.msg);
      return;
    }

    const params = new URLSearchParams({
      minID: data.minID,
      limit: data.limit,
    });

    const rs = await req.request(`/api/gen-quick-preview?${params.toString()}`);

    if (token !== renderToken) {
      return; // 旧请求直接丢弃
    }

    // 列表，总数据条数 totalCount = poetryList.length
    poetryList = rs || [];
    // 当前页码
    currentPage = 1;
  }

  // 每页条数
  const pageSize = 20;
  // 总数据条数
  const totalCount = poetryList.length || 0;
  // 总页数
  const totalPages = Math.ceil(totalCount / pageSize);

  // 前端分页
  const startIndex = (currentPage - 1) * pageSize;
  const endIndex = startIndex + pageSize;
  const pageData = poetryList.slice(startIndex, endIndex);

  // 渲染：表格
  poetryTableBodyEl.innerHTML = pageData
    .map((item) => {
      // tags 是 JSON 字符串，需要解析
      let tags = [];
      try {
        tags = JSON.parse(item.tags);
      } catch (err) {
        tags = [];
      }
      return /* HTML */ `
        <tr
          class="border-b border-gray-200 transition-colors hover:bg-gray-100/70"
        >
          <td class="px-4 py-3">
            <input type="checkbox" class="h-4 w-4 accent-gray-700" disabled />
          </td>
          <td class="px-4 py-3 text-gray-500">${escapeHtml(item.poetryId)}</td>
          <td
            class="px-4 py-3 font-medium text-gray-800"
            title="${escapeHtml(item.title)}"
          >
            <div class="line-clamp-3">${escapeHtml(item.title)}</div>
          </td>
          <td
            class="max-w-md px-4 py-3 text-gray-600"
            title="${escapeHtml(item.content)}"
          >
            <div class="line-clamp-3">${escapeHtml(item.content)}</div>
          </td>
          <td class="px-4 py-3 text-gray-600">${escapeHtml(item.dynasty)}</td>
          <td class="px-4 py-3 text-gray-700">
            <div class="line-clamp-3">${escapeHtml(item.author)}</div>
          </td>
          <td
            class="px-4 py-3 text-gray-600"
            title="${escapeHtml(tags.join("、"))}"
          >
            <div class="line-clamp-3">${escapeHtml(tags.join("、"))}</div>
          </td>
        </tr>
      `;
    })
    .join("");

  // 渲染：总数、分页数据
  totalCountBottomEl.textContent = totalCount;
  currentPageEl.textContent = currentPage;
  totalPagesEl.textContent = totalPages;

  prevPageEl.disabled = currentPage <= 1;
  nextPageEl.disabled = currentPage >= totalPages;
}

// 参数校验
function validateDownloadDocxFile(data) {
  // minID：大于0
  const minID = Number(data.minID);
  if (!Number.isInteger(minID) || minID < 1) {
    return { ok: false, msg: "起始ID 范围 正整数" };
  }

  // limit：1~100
  const limit = Number(data.limit);
  if (!Number.isInteger(limit) || limit < 1 || limit > 100) {
    return { ok: false, msg: "生成数量 范围 1~100 的整数" };
  }

  // margin：1~5
  const margin = Number(data.margin);
  if (margin < 1 || margin > 5) {
    return { ok: false, msg: "页边距 范围 1~5" };
  }

  // columnCount：1~3
  const columnCount = Number(data.columnCount);
  if (!Number.isInteger(columnCount) || columnCount < 1 || columnCount > 3) {
    return { ok: false, msg: "分栏数 范围 1~3 的整数" };
  }

  // docxFilename：非空、长度≤100
  const docxFilename = (data.docxFilename ?? "").trim();
  if (docxFilename === "") {
    return { ok: false, msg: "文件名 不能为空" };
  }
  if (docxFilename.length > 100) {
    return { ok: false, msg: "文件名 不能超过100个字符" };
  }

  return { ok: true, msg: "校验通过" };
}

// 搜索事件（预览）
searchFormEl.addEventListener("submit", (e) => {
  e.preventDefault();
  currentPage = 1;

  renderTable(true);
});

// 重置事件
searchFormEl.addEventListener("reset", () => {
  requestAnimationFrame(() => {
    currentPage = 1;
    poetryList = [];

    renderTable(false);
  });
});

// 上一页按钮
prevPageEl.addEventListener("click", () => {
  if (currentPage > 1) {
    currentPage--;
    renderTable(false);
  }
});

// 下一页按钮
nextPageEl.addEventListener("click", () => {
  if (currentPage < poetryList.length) {
    currentPage++;
    renderTable(false);
  }
});

// 指定跳转按钮
jumpPageBtnEl.addEventListener("click", () => {
  const target = parseInt(jumpPageInputEl.value, 10);

  if (!Number.isNaN(target) && target >= 1 && target <= poetryList.length) {
    currentPage = target;
    renderTable(false);
  } else {
    msgTool.myMessageError(`请输入 1 到 ${poetryList.length} 之间的页码`);
  }
});

// 指定跳转输入框
jumpPageInputEl.addEventListener("keydown", (e) => {
  if (e.key === "Enter") {
    jumpPageBtnEl.click();
  }
});

function loadPage() {}

loadPage();

// ---------------------------------------------

// 下载 DOCX dialog
const genDocxBtnEl = document.getElementById("genDocxBtn");

function downloadDocxFile() {
  const formData = new FormData(searchFormEl);
  const data = Object.fromEntries(formData.entries());

  const res = validateDownloadDocxFile(data);
  if (!res.ok) {
    msgTool.myMessageError(res.msg);
    return;
  }

  const params = new URLSearchParams({
    mt: data.margin,
    mb: data.margin,
    ml: data.margin,
    mr: data.margin,
    col: data.columnCount,
    filename: `${data.docxFilename}.docx`,

    // enablePage=1开启页码
    enablePage: data.enablePageNumber === "on" ? 1 : 0,
    minID: data.minID,
    limit: data.limit,
  });

  req.downloadFile(`/api/gen-quick?${params.toString()}`);
}

genDocxBtnEl.addEventListener("click", (e) => {
  e.preventDefault();

  downloadDocxFile();
});
