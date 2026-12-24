import req from "./common/req.js";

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
const genDocxBtnEl = document.getElementById("genDocxBtn");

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

  poetryTableBodyEl.innerHTML = `
  <tr>
    <td colspan="7" class="py-8 text-center">
      <div class="inline-flex items-center gap-1.5 text-sm font-medium text-indigo-600">
        <span>加载中</span>
        <span class="flex gap-0.5">
          <span class="w-1 h-1 rounded-full bg-indigo-500 animate-bounce [animation-delay:-0.3s]"></span>
          <span class="w-1 h-1 rounded-full bg-indigo-500 animate-bounce [animation-delay:-0.15s]"></span>
          <span class="w-1 h-1 rounded-full bg-indigo-500 animate-bounce"></span>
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
      return `
      <tr class="border-b border-gray-200 hover:bg-gray-100/70 transition-colors">
        <td class="px-4 py-3">
          <input
            type="checkbox"
            disabled
            class="row-checkbox w-4 h-4 accent-gray-700"
          />
        </td>
        <td class="px-4 py-3 text-gray-500">${escapeHtml(item.poetryId)}</td>
        <td class="px-4 py-3 text-gray-800 font-medium" title="${escapeHtml(item.title)}">
          <div class="line-clamp-3">${escapeHtml(item.title)}</div>
        </td>
        <td class="px-4 py-3 text-gray-600 max-w-md" title="${escapeHtml(item.content)}">
          <div class="line-clamp-3">${escapeHtml(item.content)}</div>
        </td>
        <td class="px-4 py-3 text-gray-600">${escapeHtml(item.dynasty)}</td>
        <td class="px-4 py-3 text-gray-700">
          <div class="line-clamp-3">${escapeHtml(item.author)}</div>
        </td>
        <td class="px-4 py-3 text-gray-600" title="${escapeHtml(tags.join("、"))}">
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

function loadPage() {
    renderTable();
}

loadPage();
