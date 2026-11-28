/** Player-facing Vietnamese text of the birth sequence (docs/ui-design.md §7, Birth). */
export const birthText = {
  drumLabel: "Đang bốc thăm nơi sinh",
  drawing: "Bốc thăm đầu thai…",
  pageTitle: "Trang mới trong Sổ Nam Tào",
  scribe: "Nam Tào ghi tên bạn vào sổ sinh.",
  yearAt: (year: number) => `Năm ${year}`,
  sealLabel: (stem: string, branch: string) => `Dấu son năm ${stem} ${branch}`,
  facts: {
    territory: "Lãnh thổ",
    polity: "Chính thể",
    standing: "Thân phận",
    household: "Gia cảnh",
    family: "Cha mẹ và anh chị em",
    faith: "Tôn giáo",
    lifeExpectancy: "Tuổi thọ kỳ vọng lúc sinh",
  },
  standings: {
    free: "Người tự do",
    slave: "Nô lệ",
    serf: "Nông nô",
    caste: "Thuộc đẳng cấp",
    persecuted: "Nhóm bị kỳ thị",
  } as Record<string, string>,
  income: (fifth: number) => ["", "nghèo nhất", "khá thiếu thốn", "trung bình", "khá giả", "giàu nhất"][fifth] ?? "",
  incomeLine: (text: string) => `Thuộc nhóm ${text} trong năm nhóm thu nhập`,
  parents: (mother: boolean, father: boolean) =>
    mother && father ? "Cha mẹ còn đủ" : mother ? "Chỉ có mẹ" : father ? "Chỉ có cha" : "Mồ côi cả cha lẫn mẹ",
  siblings: (n: number) => n === 0 ? "con một" : `${n} anh chị em`,
  years: (age: number) => `${age} tuổi`,
  begin: "Bắt đầu Kiếp này",
  skip: "Bỏ qua bốc thăm",
} as const;
