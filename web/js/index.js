import req from "./common/req.js";

// 接口返回的数据
let poetryList = [];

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

// 渲染表格
async function renderTable() {
  const rs = await req.request("/api/poetries");
  console.log(rs);

  poetryList = rs.list || [];
  const currentPage = (rs.offset || 0) + 1;
  const limit = rs.limit || 20;
  const totalCount = rs.totalCount || 0;
  const totalPages = Math.ceil(totalCount / limit);

  // 渲染：表格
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

  // 渲染：总数、分页数据
  totalCountBottomEl.textContent = totalCount;
  currentPageEl.textContent = currentPage;
  totalPagesEl.textContent = totalPages;

  prevPageEl.disabled = currentPage <= 1;
  nextPageEl.disabled = currentPage >= totalPages;

  jumpPageInputEl.max = totalPages;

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

renderTable();
