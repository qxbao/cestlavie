/**
 * Player-facing labels, Vietnamese first (the source language; English comes later). Terms follow
 * GLOSSARY.md. Ids are the ones the server sends.
 */
export const vi = {
  stats: {
    health: "Sức khỏe",
    happiness: "Hạnh phúc",
    relations: "Quan hệ",
    knowledge: "Tri thức",
    wealth: "Tài sản",
    power: "Quyền lực",
    renown: "Thanh danh",
    heat: "Hiềm nghi",
    underworld: "Mạng lưới ngầm",
    devotion: "Sùng đạo",
  },
  skills: {
    scholarship: "Học vấn",
    commerce: "Buôn bán",
    combat: "Võ lực",
    craft: "Tay nghề",
    persuasion: "Thuyết phục",
    deception: "Lừa lọc",
    stealth: "Ẩn mình",
    spirituality: "Tâm linh",
  },
  roles: {
    mother: "Mẹ",
    father: "Cha",
    sibling: "Anh chị em",
    spouse: "Vợ/chồng",
    child: "Con",
    friend: "Bạn",
    enemy: "Kẻ thù",
    accomplice: "Đồng bọn",
    patron: "Người đỡ đầu",
  },
  risk: {
    low: "Rủi ro thấp",
    medium: "Rủi ro vừa",
    high: "Rủi ro cao",
    reckless: "Liều lĩnh",
  },
  legacy: {
    wealth: "Tài sản",
    power: "Quyền lực",
    longevity: "Tuổi thọ",
    happiness: "Hạnh phúc",
    lineage: "Dòng dõi",
    historicalMark: "Dấu ấn lịch sử",
  },
  pursuit: {
    title: "Hướng đi",
    main: "Chính",
    secondary: "Phụ",
    none: "Không có",
  },
  figures: { title: "Nhân vật", dead: "đã mất", loyalty: "Trung thành", attachment: "Gắn bó", age: "tuổi" },
  afterlife: {
    yearInRealm: "Năm thứ",
    imprintsTitle: "Dấu ấn",
    imprintLeft: "còn lại",
    imprintLives: "kiếp",
    imprintNew: "Dấu ấn mới",
    drop: "Buông bỏ",
    toJudgment: "Đến Phán xét",
    judgmentRealm: "Cõi giới",
    forcedGate: "Bạn không còn lựa chọn: vòng luân hồi cuốn bạn đi.",
    dissolvedTitle: "Linh hồn đã tan biến",
    newSoul: "Bắt đầu một Linh hồn mới",
    abidedTitle: "Linh hồn đã an trú",
    abidedText: "Bạn đã rời khỏi vòng luân hồi và ở lại mãi mãi.",
    roleTitle: "Vai trò",
    rank: "Bậc",
    reigning: "Đang trị vì",
    questsTitle: "Nhật ký nhiệm vụ",
    questStates: { active: "Đang làm", done: "Đã xong", abandoned: "Bỏ dở" },
    questScene: "Nhiệm vụ",
    crossingScene: "Cảnh dương gian",
    crossingYear: "Năm",
    kinds: { positive: "Tốt", negative: "Xấu", mixed: "Lẫn lộn" },
  },
  skillsTitle: "Kỹ năng",
  legacyTitle: "Di sản",
} as const;

/** Looks an id up in one of the label groups, falling back to the id itself. */
export function label(group: Record<string, string>, id: string): string {
  return group[id] ?? id;
}
