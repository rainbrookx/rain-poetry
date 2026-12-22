// 模拟数据，实际项目替换为接口返回的数据
const poetryList = [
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

const searchForm = document.getElementById("searchForm");
const tableBody = document.getElementById("poetryTableBody");
const totalCountBottomEl = document.getElementById("totalCountBottom");
const currentPageEl = document.getElementById("currentPage");
const totalPagesEl = document.getElementById("totalPages");
const prevBtn = document.getElementById("prevPage");
const nextBtn = document.getElementById("nextPage");
const jumpInput = document.getElementById("jumpPageInput");
const jumpBtn = document.getElementById("jumpPageBtn");
const selectAllPage = document.getElementById("selectAllPage");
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

function updateSelectedCount() {
  selectedCountEl.textContent = selectedIds.size;
}

function updateSelectAllState(pageData) {
  if (pageData.length === 0) {
    selectAllPage.checked = false;
    selectAllPage.indeterminate = false;
    return;
  }

  const selectedInPage = pageData.filter((item) =>
    selectedIds.has(item.poetryId),
  ).length;

  selectAllPage.checked = selectedInPage === pageData.length;
  selectAllPage.indeterminate =
    selectedInPage > 0 && selectedInPage < pageData.length;
}

function renderTable() {
  const total = poetryList.length;
  const totalPages = Math.max(1, Math.ceil(total / pageSize));

  if (currentPage > totalPages) currentPage = totalPages;
  if (currentPage < 1) currentPage = 1;

  const start = (currentPage - 1) * pageSize;
  const pageData = poetryList.slice(start, start + pageSize);

  tableBody.innerHTML = pageData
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
        <td class="px-4 py-3 text-gray-500 whitespace-nowrap">${escapeHtml(item.poetryId)}</td>
        <td class="px-4 py-3 text-gray-800 font-medium whitespace-nowrap">${escapeHtml(item.title)}</td>
        <td class="px-4 py-3 text-gray-600 max-w-md" title="${escapeHtml(item.content)}">${escapeHtml(item.content)}</td>
        <td class="px-4 py-3 text-gray-600 whitespace-nowrap">${escapeHtml(item.dynasty)}</td>
        <td class="px-4 py-3 text-gray-700 whitespace-nowrap">${escapeHtml(item.author)}</td>
        <td class="px-4 py-3 text-gray-600 whitespace-nowrap" title="${escapeHtml(item.tags)}">${escapeHtml(item.tags)}</td>
      </tr>
    `,
    )
    .join("");

  totalCountBottomEl.textContent = total;
  currentPageEl.textContent = currentPage;
  totalPagesEl.textContent = totalPages;

  prevBtn.disabled = currentPage <= 1;
  nextBtn.disabled = currentPage >= totalPages;

  jumpInput.max = totalPages;

  updateSelectAllState(pageData);
  updateSelectedCount();

  // 单行选择
  document.querySelectorAll(".row-checkbox").forEach((checkbox) => {
    checkbox.addEventListener("change", (e) => {
      const id = Number(e.target.dataset.id);

      if (e.target.checked) {
        selectedIds.add(id);
      } else {
        selectedIds.delete(id);
      }

      updateSelectAllState(pageData);
      updateSelectedCount();
    });
  });
}

// 搜索
searchForm.addEventListener("submit", function (e) {
  e.preventDefault();

  const formData = new FormData(searchForm);
  const params = new URLSearchParams({
    title: formData.get("title") || "",
    author: formData.get("author") || "",
    limit: 20,
    offset: 0,
  });

  const url = `/api/poetries?${params.toString()}`;
  
});





// 全选 / 取消全选当前页
selectAllPage.addEventListener("change", () => {
  const start = (currentPage - 1) * pageSize;
  const pageData = poetryList.slice(start, start + pageSize);

  if (selectAllPage.checked) {
    pageData.forEach((item) => selectedIds.add(item.poetryId));
  } else {
    pageData.forEach((item) => selectedIds.delete(item.poetryId));
  }

  renderTable();
});

prevBtn.addEventListener("click", () => {
  if (currentPage > 1) {
    currentPage--;
    renderTable();
  }
});

nextBtn.addEventListener("click", () => {
  const totalPages = Math.ceil(poetryList.length / pageSize);
  if (currentPage < totalPages) {
    currentPage++;
    renderTable();
  }
});

jumpBtn.addEventListener("click", () => {
  const target = parseInt(jumpInput.value, 10);
  const totalPages = Math.max(1, Math.ceil(poetryList.length / pageSize));

  if (!Number.isNaN(target) && target >= 1 && target <= totalPages) {
    currentPage = target;
    renderTable();
  } else {
    alert(`请输入 1 到 ${totalPages} 之间的页码`);
  }
});

jumpInput.addEventListener("keydown", (e) => {
  if (e.key === "Enter") jumpBtn.click();
});

renderTable();
