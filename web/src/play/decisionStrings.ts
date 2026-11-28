/** Player-facing strings of the decision card and the spend dialog (Vietnamese). */
export const decisionStrings = {
  kicker: { event: "Sự kiện", quest: "Nhiệm vụ", crossing: "Dương gian" },
  ageYear: (age: number, year: number) => `${age} tuổi · năm ${year}`,
  fact: "Số liệu",
  effectsLabel: "Có thể thay đổi",
  dark: "Việc ngầm",
  autoPick: "Tự động sẽ chọn",
  lastTime: "Lần trước bạn chọn",
  aside: { button: "Để sau", waiting: "Một quyết định đang chờ bạn", reopen: "Mở lại" },
  affordable: "Đủ tiền",
  job: { perYear: "/năm", samePay: "bằng lương cũ" },
} as const;
