export function myMessageError(msg, duration = 2000) {
  const wrap = document.createElement("div");
  wrap.className = `
    fixed top-5 left-1/2 -translate-x-1/2 min-w-[200px] px-4 py-2
    bg-[#fef0f0] border border-[#fbc4c4] text-[#f56c6c] rounded
    flex items-center justify-between z-[9999]
  `.replace(/\s+/g, " ");

  wrap.innerHTML = `
    <span class="text-sm font-bold">${msg}</span>
    <span class="ml-3 cursor-pointer select-none font-bold">×</span>
  `;
  document.body.appendChild(wrap);

  const remove = () => wrap.remove();
  wrap.querySelector("span:last-child").onclick = remove;
  setTimeout(remove, duration);
}

export default {
  myMessageError,
};
