/** Player-facing strings of the play screen (docs/ui-design.md §5–6). Game names come from `vi` in ../i18n. */
export const play = {
  tabsLabel: "Mục xem",
  lifeTabs: { feed: "Ghi chép", self: "Bản thân", family: "Gia đình", world: "Thế giới", money: "Tiền" },
  afterlifeTabs: { feed: "Ghi chép", soul: "Linh hồn", quests: "Nhiệm vụ", living: "Dương gian", money: "Tiền" },
  hud: {
    label: "Bảng theo dõi Kiếp",
    age: "tuổi",
    year: "Năm",
    pause: "Tạm dừng",
    resume: "Tiếp tục",
    yearClock: "Tiến trình năm hiện tại",
    speed: "Tốc độ",
    nextDecision: "Đến quyết định tiếp theo",
    progress: (age: number, expected: number) => `Đã sống ${age} trên ${expected} tuổi kỳ vọng`,
    realmYear: (n: number) => `Năm thứ ${n}`,
  },
  menu: "Tùy chọn khác",
  path: { title: "Con đường", hint: "Hướng đi, nghề nghiệp, kỹ năng" },
  family: { initial: (name: string) => name.trim().charAt(0).toUpperCase(), bond: (attachment: number, loyalty: number) => `Gắn bó ${attachment} · Trung thành ${loyalty}` },
  worldDetails: "Xem dữ kiện địa phương",
  identity: {
    page: "Trang sổ Nam Tào",
    born: (year: number, place: string) => place ? `Sinh năm ${year} tại ${place}` : `Sinh năm ${year}`,
    seal: (canChi: string) => `Con dấu năm sinh ${canChi}`,
    soulPage: "Trang sổ Linh hồn",
    book: "Sổ Nam Tào",
    soulBook: "Sổ Linh hồn",
    bornYear: (year: number) => `Sinh ${year}`,
    fields: {
      sex: "Giới tính", born: "Sinh", residence: "Nơi ở", faith: "Tôn giáo", income: "Gia cảnh", education: "Học vấn",
      occupation: "Nghề nghiệp", temperament: "Tính khí", gifts: "Năng khiếu", facts: "Dấu mốc",
      realm: "Cõi giới", role: "Vai trò", rank: "Bậc",
    },
    bornAt: (place: string, year: number) => place ? `${place} · ${year}` : `${year}`,
    income: (fifth: number) => `Nhóm thu nhập ${fifth} trên 5, từ thấp đến cao`,
    wandering: "Hồn lang thang",
  },
  caption: {
    /** "Nông thôn Miền Bắc · sống cùng cha mẹ và 2 anh chị em" from the living household roles. */
    line: (where: string, roles: string[]) => {
      const count = (role: string) => roles.filter((r) => r === role).length;
      const parents = count("mother") && count("father") ? "cha mẹ" : count("mother") ? "mẹ" : count("father") ? "cha" : "";
      const parts = [
        parents,
        count("spouse") ? "người bạn đời" : "",
        count("child") ? `${count("child")} con` : "",
        count("sibling") ? `${count("sibling")} anh chị em` : "",
      ].filter(Boolean);
      const who = parts.length > 1 ? `${parts.slice(0, -1).join(", ")} và ${parts.at(-1)}` : parts[0];
      return [where, who ? `sống cùng ${who}` : "sống một mình"].filter(Boolean).join(" · ");
    },
    household: "Người trong nhà",
    member: (name: string, age: number) => `${name} ${age}`,
  },
  feed: {
    title: "Ghi chép cuộc đời",
    newestFirst: "Mới nhất ở trên",
    decided: "Quyết định",
    empty: "Chưa có dòng nào. Năm đầu tiên sắp được ghi.",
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
    noWork: "chưa có việc làm",
    babyNote: "Bạn còn bé, chưa tự chọn được. Từ 6 tuổi bạn mới quyết định dồn sức vào đâu.",
    /** Effect hints as arrows, like the decision cards (engine focus.go). */
    hints: {
      balanced: "Không thiên về mặt nào",
      work: "Kỹ năng nghề↑",
      "family-friends": "Quan hệ↑",
      health: "Sức khỏe↑",
      "self-improvement": "Học vấn↑",
      hobby: "Hạnh phúc↑",
    },
  },
  money: {
    netWorth: "Tài sản ròng",
    yearlyIncome: "Thu nhập hằng năm",
    householdIncome: "Thu nhập hằng năm của cả gia đình",
    rankLabel: "Vị trí thu nhập",
    familyStanding: "Gia cảnh",
    householdGroup: (group: number) => `Thu nhập gia đình · nhóm ${group}/5`,
    noOwnMoney: "Bạn chưa có tiền riêng",
    livesWithParents: "Vẫn sống cùng bố mẹ",
    lastYear: (amount: string) => `Tài sản ròng năm qua: ${amount}`,
    holdings: "Những thứ bạn có",
    savingsItem: (amount: string) => `tiền để dành ${amount}`,
    debtItem: (amount: string) => `nợ ${amount}`,
    howCalculated: "Số tiền được tính thế nào?",
    howCalculatedBody: "Số tiền ghi bằng đơn vị tiền của lãnh thổ vào thời kỳ bạn sống. Số đô la tính theo giá cả ngày nay, để so sánh được giữa các thời.",
    monthly: (amount: string) => `${amount} mỗi tháng`,
    where: "Thu nhập một năm được chi vào đâu (ước tính)",
    rank: {
      top: "Nhóm thu nhập cao nhất lãnh thổ",
      high: "Khá giả so với lãnh thổ",
      middle: "Vào hạng trung bình của lãnh thổ",
      low: "Eo hẹp hơn đa số trong lãnh thổ",
      bottom: "Nhóm thu nhập thấp nhất lãnh thổ",
    },
  },
  /** Readable names for the source ids of the facts panel. An id missing here is not shown at all. */
  sources: {
    wpp2024: "Liên Hợp Quốc (WPP 2024)",
    gapminder: "Gapminder",
    estimate: "ước tính",
    model: "mô hình của dự án",
    economic_estimate: "ước tính kinh tế",
    death_cause_estimate: "ước tính nguyên nhân tử vong",
  } as Readonly<Record<string, string>>,
} as const;
