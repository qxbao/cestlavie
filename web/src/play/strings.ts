/** Player-facing strings of the play screen (docs/ui-design.md §5–6). Game names come from `vi` in ../i18n. */
export const play = {
  tabsLabel: "Mục xem",
  lifeTabs: { feed: "Sổ đời", self: "Bản thân", family: "Gia đình", world: "Thế giới", money: "Tiền" },
  afterlifeTabs: { feed: "Sổ đời", soul: "Linh hồn", quests: "Nhiệm vụ", living: "Dương gian", money: "Tiền" },
  hud: {
    label: "Bảng theo dõi Kiếp",
    age: "tuổi",
    year: "Năm",
    pause: "Tạm dừng",
    resume: "Tiếp tục",
    speed: "Tốc độ",
    nextDecision: "Đến quyết định tiếp theo",
    progress: (age: number, expected: number) => `Đã sống ${age} trên ${expected} tuổi kỳ vọng`,
    realmYear: (n: number) => `Năm thứ ${n}`,
  },
  identity: {
    page: "Trang sổ Nam Tào",
    born: (year: number, place: string) => place ? `Sinh năm ${year} tại ${place}` : `Sinh năm ${year}`,
    seal: (canChi: string) => `Con dấu năm sinh ${canChi}`,
    soulPage: "Trang sổ Linh hồn",
  },
  feed: {
    title: "Sổ đời",
    empty: "Trang sổ còn trắng. Năm đầu tiên sắp được ghi.",
    older: "Xem các năm trước",
    source: "Nguồn",
    ageAt: (age: number) => `${age} tuổi`,
  },
  stats: {
    label: "Chỉ số",
    realmLabel: "Chỉ số Cõi giới",
  },
  focus: {
    title: "Năm nay dồn sức cho",
    hints: {
      balanced: "Không thiên về mặt nào",
      work: "Kỹ năng của nghề +1 mỗi năm",
      "family-friends": "Quan hệ +1 mỗi năm",
      health: "Sức khỏe +1 mỗi năm",
      "self-improvement": "Tri thức +1 mỗi năm",
      hobby: "Hạnh phúc +1 mỗi năm",
    },
  },
  money: {
    rank: {
      top: "Nhóm thu nhập cao nhất lãnh thổ",
      high: "Khá giả so với lãnh thổ",
      middle: "Vào hạng trung bình của lãnh thổ",
      low: "Eo hẹp hơn đa số trong lãnh thổ",
      bottom: "Nhóm thu nhập thấp nhất lãnh thổ",
    },
    above: (percent: string) => `Thu nhập cao hơn khoảng ${percent}% số người trong lãnh thổ.`,
  },
} as const;
