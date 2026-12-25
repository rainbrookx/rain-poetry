import req from "./common/req.js";
import msgTool from "./common/msg-tool.js";
import validation from "./common/validation.js";

// 接口返回的数据
let poetryList = [];

const pageSize = 20;
let currentPage = 1;
let totalPages = 1;

// 使用 Set 保存已选 poetryId，翻页后选择状态不会丢失
const selectedIds = new Set();

const searchFormEl = document.getElementById("searchForm");
const poetryTableBodyEl = document.getElementById("poetryTableBody");
const totalCountBottomEl = document.getElementById("totalCountBottom");
const currentPageEl = document.getElementById("currentPage");
const totalPagesEl = document.getElementById("totalPages");
const prevPageEl = document.getElementById("prevPage");
const nextPageEl = document.getElementById("nextPage");
const jumpPageInputEl = document.getElementById("jumpPageInput");
const jumpPageBtnEl = document.getElementById("jumpPageBtn");
const selectAllPageEl = document.getElementById("selectAllPage");
const selectedCountEl = document.getElementById("selectedCount");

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
async function renderTable() {
  const token = ++renderToken;
  // 获取前端页面的查询参数
  const formData = new FormData(searchFormEl);
  const params = new URLSearchParams({
    limit: pageSize,
    offset: (currentPage - 1) * pageSize,
  });

  for (const [key, value] of formData.entries()) {
    const v = String(value).trim();
    if (v) {
      params.set(key, v);
    }
  }

  poetryTableBodyEl.innerHTML = /* HTML */ `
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

  const rs = await req.request(`/api/poetry?${params.toString()}`);

  if (token !== renderToken) {
    return; // 旧请求直接丢弃
  }

  poetryList = rs.list || [];
  const limit = rs.limit || 20;
  const offset = rs.offset || 0;
  currentPage = Math.floor(offset / limit) + 1;
  const totalCount = rs.totalCount || 0;
  totalPages = Math.ceil(totalCount / limit);

  // 渲染：表格
  poetryTableBodyEl.innerHTML = poetryList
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
            <input
              type="checkbox"
              class="row-checkbox h-4 w-4 cursor-pointer accent-gray-700"
              data-id="${item.poetryId}"
              ${selectedIds.has(item.poetryId) ? "checked" : ""}
            />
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

  jumpPageInputEl.max = totalPages;

  updateSelectAllState();

  // 绑定单行选择事件（需要在渲染表格之后绑定）
  document.querySelectorAll(".row-checkbox").forEach((checkbox) => {
    checkbox.addEventListener("change", (e) => {
      const id = Number(e.target.dataset.id);

      if (e.target.checked) {
        selectedIds.add(id);
      } else {
        selectedIds.delete(id);
      }

      updateSelectAllState();
      updateSelectedCount();
    });
  });
}

// 更新【全选复选框】的状态（选中 / 半选 / 未选）
function updateSelectAllState() {
  if (poetryList.length === 0) {
    selectAllPageEl.checked = false;
    selectAllPageEl.indeterminate = false;
    return;
  }

  const selectedInPage = poetryList.filter((item) =>
    selectedIds.has(item.poetryId),
  ).length;

  selectAllPageEl.checked = selectedInPage === poetryList.length;
  selectAllPageEl.indeterminate =
    selectedInPage > 0 && selectedInPage < poetryList.length;
}

// 更新选中的数量
function updateSelectedCount() {
  selectedCountEl.textContent = selectedIds.size;
}

// 通用：同步 currentPage 到地址栏，保留其他 query 参数
function syncPageToUrl() {
  const url = new URL(window.location.href);
  url.searchParams.set("currentPage", currentPage);
  history.replaceState(null, "", url.toString());
}

// 全选 / 取消全选当前页
selectAllPageEl.addEventListener("change", () => {
  if (selectAllPageEl.checked) {
    poetryList.forEach((item) => selectedIds.add(item.poetryId));
  } else {
    poetryList.forEach((item) => selectedIds.delete(item.poetryId));
  }

  // 同步当前页每一行的复选框
  document.querySelectorAll(".row-checkbox").forEach((checkbox) => {
    checkbox.checked = selectAllPageEl.checked;
  });

  updateSelectAllState();
  updateSelectedCount();
});

// 搜索事件
searchFormEl.addEventListener("submit", (e) => {
  e.preventDefault();
  currentPage = 1;

  const params = new URLSearchParams();
  for (const [key, value] of new FormData(searchFormEl).entries()) {
    const v = String(value).trim();
    if (v) params.set(key, v);
  }

  const url = new URL(window.location.href);
  url.search = params.toString();
  window.history.pushState({}, "", url.toString());

  renderTable();
});

// 重置事件
searchFormEl.addEventListener("reset", () => {
  requestAnimationFrame(() => {
    currentPage = 1;

    // 清除地址栏的 query 参数
    const url = new URL(window.location.href);
    url.search = "";
    history.replaceState(null, "", url.toString());

    renderTable();
  });
});

// 上一页按钮
prevPageEl.addEventListener("click", () => {
  if (currentPage > 1) {
    currentPage--;
    renderTable();
    syncPageToUrl();
  }
});

// 下一页按钮
nextPageEl.addEventListener("click", () => {
  if (currentPage < totalPages) {
    currentPage++;
    renderTable();
    syncPageToUrl();
  }
});

// 指定跳转按钮
jumpPageBtnEl.addEventListener("click", () => {
  const target = parseInt(jumpPageInputEl.value, 10);

  if (!Number.isNaN(target) && target >= 1 && target <= totalPages) {
    currentPage = target;
    syncPageToUrl();
    renderTable();
  } else {
    msgTool.myMessageError(`请输入 1 到 ${totalPages} 之间的页码`);
  }
});

// 指定跳转输入框
jumpPageInputEl.addEventListener("keydown", (e) => {
  if (e.key === "Enter") {
    jumpPageBtnEl.click();
  }
});

function loadSearchForm() {
  const params = new URLSearchParams(window.location.search);

  // 通用恢复所有 query 到同名表单控件，避开 form.title/action/method 等属性冲突
  for (const [key, value] of params.entries()) {
    if (key === "currentPage") continue;
    const field = searchFormEl.elements.namedItem(key);
    if (field) field.value = value;
  }

  const cp = parseInt(params.get("currentPage"), 10);
  if (!Number.isNaN(cp) && cp >= 1) currentPage = cp;

  // 参数校验的绑定
  // TODO 需要修改
  validation.bindIntRangeInput(jumpPageInputEl, 1, 5);

  renderTable();
}

loadSearchForm();

// ---------------------------------------------

// 下载 DOCX dialog
const genDocxBtnEl = document.getElementById("genDocxBtn");
const backdropEl = document.getElementById("backdrop");
const exportDialogEl = document.getElementById("exportDialog");
const dialogFormEl = document.getElementById("dialogForm");
const dialogCancelBtnEl = document.getElementById("dialogCancelBtn");

function downloadDocxFile() {
  msgTool.myMessageError("请先选择需要导出的诗词");
  if (selectedIds.size <= 0) {
    msgTool.myMessageError("请先选择需要导出的诗词");
    backdropEl.classList.add("hidden");
    exportDialogEl.close();
    return;
  }

  const formData = new FormData(dialogFormEl);
  const data = Object.fromEntries(formData.entries());
  const res = validateDownloadDocxFile(data);
  if (!res.ok) {
    msgTool.myMessageError(res.msg);
    return;
  }

  backdropEl.classList.add("hidden");
  exportDialogEl.close();

  const params = new URLSearchParams({
    mt: data.margin,
    mb: data.margin,
    ml: data.margin,
    mr: data.margin,
    col: data.columnCount,
    filename: `${data.docxFilename}.docx`,

    // enablePage=1开启页码
    enablePage: data.enablePageNumber === "on" ? 1 : 0,
    idList: Array.from(selectedIds).join(","),
  });
  req.downloadFile(`/api/gen-by-selected?${params.toString()}`);
}

// 参数校验
function validateDownloadDocxFile(data) {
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

// 打开 dialog
genDocxBtnEl.addEventListener("click", () => {
  backdropEl.classList.remove("hidden");
  exportDialogEl.show();
});

// 关闭 dialog
dialogCancelBtnEl.addEventListener("click", (e) => {
  e.preventDefault();
  backdropEl.classList.add("hidden");
  exportDialogEl.close();
});

// 提交事件 - 下载docx请求
dialogFormEl.addEventListener("submit", (e) => {
  e.preventDefault();

  downloadDocxFile();
});
