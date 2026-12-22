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
