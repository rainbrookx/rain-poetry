// 模拟数据，实际项目替换为接口返回的数据
const poetryList = [
  {
    poetry_id: 1,
    title: "静夜思",
    content: "床前明月光，疑是地上霜。举头望明月，低头思故乡。",
    dynasty: "唐",
    author: "李白",
    author_id: 1,
    tags: "思乡,月夜",
  },
  {
    poetry_id: 2,
    title: "春晓",
    content: "春眠不觉晓，处处闻啼鸟。夜来风雨声，花落知多少。",
    dynasty: "唐",
    author: "孟浩然",
    author_id: 2,
    tags: "春日,写景",
  },
  // 继续补充数据，分页会自动生效
];

const pageSize = 20;
let currentPage = 1;

const tableBody = document.getElementById("poetryTableBody");
const totalCountBottomEl = document.getElementById("totalCountBottom");
const currentPageEl = document.getElementById("currentPage");
const totalPagesEl = document.getElementById("totalPages");
const prevBtn = document.getElementById("prevPage");
const nextBtn = document.getElementById("nextPage");
const jumpInput = document.getElementById("jumpPageInput");
const jumpBtn = document.getElementById("jumpPageBtn");

function escapeHtml(str) {
  if (str === null || str === undefined) return "";
  return String(str)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#039;");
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
        <td class="px-4 py-3 text-gray-500 whitespace-nowrap">${escapeHtml(item.poetry_id)}</td>
        <td class="px-4 py-3 text-gray-800 font-medium whitespace-nowrap">${escapeHtml(item.title)}</td>
        <td class="px-4 py-3 text-gray-600 max-w-md">${escapeHtml(item.content)}</td>
        <td class="px-4 py-3 text-gray-600 whitespace-nowrap">${escapeHtml(item.dynasty)}</td>
        <td class="px-4 py-3 text-gray-700 whitespace-nowrap">${escapeHtml(item.author)}</td>
        <td class="px-4 py-3 text-gray-500 whitespace-nowrap">${escapeHtml(item.author_id)}</td>
        <td class="px-4 py-3 text-gray-600 whitespace-nowrap">${escapeHtml(item.tags)}</td>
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
}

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
