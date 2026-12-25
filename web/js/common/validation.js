/**
 * @param {HTMLInputElement} input
 * @param {number} min
 * @param {number} max
 */
function bindIntRangeInput(input, min, max) {
  input.addEventListener("input", () => {
    let raw = input.value.trim();
    // 允许暂时为空，方便中间输入
    if (raw === "") return;
    let val = parseInt(raw, 10);
    if (isNaN(val)) {
      input.value = "";
      return;
    }
    if (val < min) val = min;
    if (val > max) val = max;
    input.value = val;
  });
}

export default {
  bindIntRangeInput,
};
