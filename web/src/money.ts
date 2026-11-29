const exact = new Intl.NumberFormat("vi-VN", { maximumFractionDigits: 2 });
const whole = new Intl.NumberFormat("vi-VN", { maximumFractionDigits: 0 });
const oneDecimal = new Intl.NumberFormat("vi-VN", { maximumFractionDigits: 1 });

/** The exact number, as shown in a tooltip. */
export function moneyNumber(amount: number | bigint): string {
  return exact.format(amount);
}

/** The exact amount with its full currency name. */
export function nominalMoney(amount: number, unit: string): string {
  return unit ? `${moneyNumber(amount)} ${unit}` : moneyNumber(amount);
}

/** Short names for the period currencies the content uses; any other name is shown as it is. */
const SHORT_UNITS: Record<string, string> = {
  "đồng Việt Nam": "đồng",
  "đồng Việt Nam Cộng hòa": "đồng",
  "đồng Việt Nam Dân chủ Cộng hòa": "đồng",
  "đồng giải phóng": "đồng",
  "đồng bạc Đông Dương": "đồng bạc",
  "rúp Nga": "rúp",
  "Rúp Nga": "rúp",
  "rúp Xô Viết": "rúp",
  "rúp giấy Nga Xô Viết": "rúp",
  "rupee Ấn Độ": "rupee",
  "bảng Anh": "bảng",
  "đô la Mỹ": "đô la",
  "nhân dân tệ": "tệ",
};

export function shortUnit(unit: string): string {
  return SHORT_UNITS[unit] ?? unit;
}

/** One decimal below 100, none from 100 up. */
function rounded(value: number): string {
  return Math.abs(value) >= 100 ? whole.format(value) : oneDecimal.format(value);
}

/** The number rounded to save space: "20,8 triệu", "1,2 tỷ", "245.000", "483", "9,3", "0". */
export function compactNumber(amount: number): string {
  const abs = Math.abs(amount);
  if (abs >= 1e9 || Math.round(abs / 1e6) >= 1000) {
    return `${rounded(amount / 1e9)} tỷ`;
  }
  if (abs >= 1e6) return `${rounded(amount / 1e6)} triệu`;
  return rounded(amount);
}

/** A readable amount with its short currency name: "20,8 triệu đồng", "245.000 đồng". */
export function compactMoney(amount: number, unit: string): string {
  const text = compactNumber(amount);
  // A unit of several words stays on one line ("17.503 nhân / dân tệ" read badly in the narrow money panel).
  const short = shortUnit(unit).replaceAll(" ", "\u00a0");
  return short ? `${text} ${short}` : text;
}
