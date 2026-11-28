const STEMS = ["Giáp", "Ất", "Bính", "Đinh", "Mậu", "Kỷ", "Canh", "Tân", "Nhâm", "Quý"];
const BRANCHES = ["Tý", "Sửu", "Dần", "Mão", "Thìn", "Tỵ", "Ngọ", "Mùi", "Thân", "Dậu", "Tuất", "Hợi"];

/** The sexagenary (Can Chi) name of a Gregorian year, e.g. 2015 is "Ất Mùi" (Tết is ignored). */
export function canChi(year: number): string {
  const stem = (((year + 6) % 10) + 10) % 10;
  const branch = (((year + 8) % 12) + 12) % 12;
  return `${STEMS[stem]} ${BRANCHES[branch]}`;
}
