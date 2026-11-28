package main

// lang holds the report's fixed labels. Vietnamese names follow GLOSSARY.md and web/src/i18n.ts.
type lang struct {
	dim                                              map[string]string
	kind, stage, tone, faith                         map[string]string
	any, anyTerritory, notInCatalog                  string
	ranks, quests, steps, crossings                  string
	credentials, imprints, judgments, focuses        string
	setBy, readBy                                    string
	notePeriod, noteOccupation, noteFaith, noteScene string
	noteFact                                         string
}

func labels(code string) lang {
	if code == "en" {
		return lang{
			dim: map[string]string{
				"kind": "Card kind", "territory": "Territory", "period": "Period", "stage": "Life stage",
				"pursuit": "Pursuit", "occupation": "Occupation", "sector": "Sector", "faith": "Faith",
				"conversion": "Conversion to", "scenario": "World Line scenario", "tone": "Moment tone",
				"cosmology": "Cosmology", "realm": "Realm", "role": "Afterlife Role", "file": "File",
				"scene": "Scene tag", "fact": "Life fact",
			},
			kind: map[string]string{
				kindEvent: "Event", kindDecision: "Decision", kindMoment: "Moment",
				kindAfterlifeEvent: "Afterlife event", kindAfterlifeMoment: "Afterlife moment",
				kindQuestStep: "Quest step", kindCrossing: "Crossing",
			},
			stage: map[string]string{"childhood": "Childhood", "youth": "Youth", "adult": "Adult", "elder": "Elder"},
			tone:  map[string]string{"good": "Good", "plain": "Plain", "hard": "Hard"},
			faith: map[string]string{
				"christian": "Christian", "muslim": "Muslim", "hindu": "Hindu", "buddhist": "Buddhist",
				"folk": "Folk religion", "jewish": "Jewish", "none": "No religion", "other": "Other faith",
			},
			any: "(not restricted)", anyTerritory: "(any Territory)", notInCatalog: "not in the catalog",
			ranks: "ranks", quests: "quests", steps: "steps", crossings: "crossings",
			credentials: "Credential", imprints: "Imprint", judgments: "Judgment", focuses: "Focus set",
			setBy: "set by", readBy: "read by",
			notePeriod:     "From the card's brief, else the year window of its condition; brief periods share their end years.",
			noteOccupation: "Rank cards (occupations.yml) and conditions on occupation; Pursuit cards are counted under Pursuit.",
			noteFaith:      "Conditions on faith or branch (branch:<id>).",
			noteScene:      "Only tags written on cards; scenes inferred by the engine are not counted.",
			noteFact:       "Cards that set or read each declared fact; set_only = never read, read_only = never set.",
		}
	}
	return lang{
		dim: map[string]string{
			"kind": "Loại thẻ", "territory": "Lãnh thổ", "period": "Giai đoạn", "stage": "Lứa tuổi",
			"pursuit": "Hướng đi", "occupation": "Nghề nghiệp", "sector": "Ngành", "faith": "Tôn giáo",
			"conversion": "Cải đạo sang", "scenario": "Kịch bản tương lai", "tone": "Sắc thái khoảnh khắc",
			"cosmology": "Vũ trụ quan", "realm": "Cõi giới", "role": "Vai trò", "file": "Tệp",
			"scene": "Nhãn cảnh", "fact": "Dữ kiện đời",
		},
		kind: map[string]string{
			kindEvent: "Biến cố", kindDecision: "Quyết định", kindMoment: "Khoảnh khắc",
			kindAfterlifeEvent: "Biến cố cõi sau", kindAfterlifeMoment: "Khoảnh khắc cõi sau",
			kindQuestStep: "Bước nhiệm vụ", kindCrossing: "Lần trở lại cõi trần",
		},
		stage: map[string]string{"childhood": "Thơ ấu", "youth": "Tuổi trẻ", "adult": "Trưởng thành", "elder": "Tuổi già"},
		tone:  map[string]string{"good": "Vui", "plain": "Bình thường", "hard": "Khó khăn"},
		faith: map[string]string{
			"christian": "Kitô giáo", "muslim": "Hồi giáo", "hindu": "Ấn Độ giáo", "buddhist": "Phật giáo",
			"folk": "Tín ngưỡng dân gian", "jewish": "Do Thái giáo", "none": "Không tôn giáo", "other": "Tín ngưỡng khác",
		},
		any: "(không giới hạn)", anyTerritory: "(mọi lãnh thổ)", notInCatalog: "không có trong danh mục",
		ranks: "bậc", quests: "nhiệm vụ", steps: "bước", crossings: "lần trở lại",
		credentials: "Văn bằng", imprints: "Dấu ấn", judgments: "Phán xét", focuses: "Bộ trọng tâm",
		setBy: "đặt bởi", readBy: "đọc bởi",
		notePeriod:     "Lấy theo brief của thẻ, nếu không có thì theo khoảng năm trong điều kiện; các giai đoạn brief dùng chung năm đầu/cuối.",
		noteOccupation: "Thẻ theo bậc nghề (occupations.yml) và điều kiện về nghề; thẻ theo Hướng đi được tính ở mục Hướng đi.",
		noteFaith:      "Điều kiện về tôn giáo hoặc nhánh (branch:<id>).",
		noteScene:      "Chỉ đếm nhãn ghi trên thẻ; cảnh do engine tự suy ra không được tính.",
		noteFact:       "Số thẻ đặt hoặc đọc từng dữ kiện; set_only = đặt mà không thẻ nào đọc, read_only = đọc mà không thẻ nào đặt.",
	}
}
