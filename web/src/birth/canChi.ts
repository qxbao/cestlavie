const stems = ["Giáp", "Ất", "Bính", "Đinh", "Mậu", "Kỷ", "Canh", "Tân", "Nhâm", "Quý"] as const;
const branches = ["Tý", "Sửu", "Dần", "Mão", "Thìn", "Tỵ", "Ngọ", "Mùi", "Thân", "Dậu", "Tuất", "Hợi"] as const;

/** The sexagenary (Can Chi) name of a Gregorian year: 1984 is Giáp Tý, 2015 is Ất Mùi. */
export function canChi(year: number): { stem: string; branch: string; name: string } {
  const stem = stems[(((year + 6) % 10) + 10) % 10]!;
  const branch = branches[(((year + 8) % 12) + 12) % 12]!;
  return { stem, branch, name: `${stem} ${branch}` };
}
