import req from "./common/req.js";

// 模拟数据，实际项目替换为接口返回的数据
let poetryList = [
  {
    poetryId: 1,
    title: "静夜思",
    content: "床前明月光，疑是地上霜。举头望明月，低头思故乡。",
    dynasty: "唐",
    author: "李白",
    authorId: 1,
    tags: "思乡,月夜",
  },
  {
    poetryId: 2,
    title: "春晓",
    content: "春眠不觉晓，处处闻啼鸟。夜来风雨声，花落知多少。",
    dynasty: "唐",
    author: "孟浩然",
    authorId: 2,
    tags: "春日,写景",
  },
  // 继续补充数据，分页会自动生效
];

const pageSize = 20;
let currentPage = 1;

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

async function renderTable() {
  const rs = await req.request("/api/poetries");
  console.log(rs);

  poetryList = rs.list || [];
  const currentPage = (rs.offset || 0) + 1;
  const limit = rs.limit || 20;
  const totalCount = rs.totalCount || 0;
  const totalPages = Math.ceil(totalCount / limit);

  // 总数、分页数据
  totalCountBottomEl.textContent = totalCount;
  currentPageEl.textContent = currentPage;
  totalPagesEl.textContent = totalPages;

  poetryTableBodyEl.innerHTML = poetryList
    .map(
      (item) => `
      <tr class="border-b border-gray-200 hover:bg-gray-100/70 transition-colors">
        <td class="px-4 py-3">
          <input
            type="checkbox"
            class="row-checkbox w-4 h-4 accent-gray-700 cursor-pointer"
            data-id="${item.poetryId}"
            ${selectedIds.has(item.poetryId) ? "checked" : ""}
          />
        </td>
        <td class="px-4 py-3 text-gray-500">${escapeHtml(item.poetryId)}</td>
        <td class="px-4 py-3 text-gray-800 font-medium">
          <div class="line-clamp-3">${escapeHtml(item.title)}</div>
        </td>
        <td class="px-4 py-3 text-gray-600 max-w-md" title="${escapeHtml(item.content)}">
          <div class="line-clamp-3">${escapeHtml(item.content)}</div>
        </td>
        <td class="px-4 py-3 text-gray-600">${escapeHtml(item.dynasty)}</td>
        <td class="px-4 py-3 text-gray-700">
          <div class="line-clamp-3">${escapeHtml(item.author)}</div>
        </td>
        <td class="px-4 py-3 text-gray-600" title="${escapeHtml(item.tags)}">
          <div class="line-clamp-3">${escapeHtml(item.tags)}</div>
        </td>
      </tr>
    `,
    )
    .join("");
}

renderTable();
