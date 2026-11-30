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
	arc, heavy, env                                  map[string]string
	events, moments                                  string
	noteArc, noteIllness, noteMajor                  string
	noteHeavy, noteSmall, noteEnv                    string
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
				"arc": "Life arc", "illness": "Illness", "major": "Major events", "heavy": "Heavy tag",
				"small": "Small choices", "env": "Household and material context",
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
				"folk": "Folk religion", "jewish": "Jewish", "none": "No religion", "other": "Other faith", "shinto": "Shinto",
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
			arc: map[string]string{
				"love_family": "Love and family", "schooling": "Schooling", "emigration": "Emigration",
				"business": "Business (Cơ nghiệp)", "work": "Work and career", "illness": "Illness",
				"late_life": "Late life and debt", "kin": "Friends and kin", "assisted_dying": "Assisted dying",
				"milestones": "Milestones", "prison": "Prison", "service": "Military service",
				"hard_years": "Hard years", "karma": "Karma Ledger", "world_shift": "World Line Shifts", "kin_duties": "Kin and village duties", "homeward": "Homesickness and the way home", "courts": "Courts and trials", "women": "Women's lives",
			},
			heavy: map[string]string{
				"suicide": "Suicide", "sexual_violence": "Sexual violence", "violence": "Violence",
				"drugs": "Drugs", "abuse": "Abuse", "death_of_child": "Death of a child",
			},
			env: map[string]string{
				"home": "Household (home.*)", "home_has": "What the home has (home_has.*)", "kin": "Friends and kin (kin.*)", "karma": "Karma Ledger (karma.*)",
				"world_now": "World Line now (world_now.*)", "world_ahead": "World Line ahead (world_ahead.*)",
				"abroad": "Abroad", "in_school": "In school", "in_service": "In military service",
				"in_prison": "In prison", "in_care": "In a care home", "bank": "Bank",
				"stock_market": "Stock market", "state_housing": "State housing", "disaster": "Hard year (disaster)", "disaster_event": "Sourced disaster",
			},
			events: "events and decisions", moments: "Moments",
			noteArc:     "By the file a card lives in (the mapping table `arcs` in collect.go); Moments files of the same arc count too. The _any row is every card outside those files.",
			noteIllness: "Cards and Moments whose `when` has `facts.illness == \"<id>\"` (or `in [..]`), one row per disease of life.yml.",
			noteMajor:   "Cards with `salience: major` per Territory and period (the matrix attribution); an empty row is a Territory-period with no defining event.",
			noteHeavy:   "Cards and Moments carrying each heavy tag; the sensitive count is how many of them are also `sensitive`. No target: more is not better.",
			noteSmall:   "Cards with `small: true` per life stage (the age window of the card's `when`).",
			noteEnv:     "Cards that read each household or material guard; informational, no target.",
		}
	}
	return lang{
		dim: map[string]string{
			"kind": "Loại thẻ", "territory": "Lãnh thổ", "period": "Giai đoạn", "stage": "Lứa tuổi",
			"pursuit": "Hướng đi", "occupation": "Nghề nghiệp", "sector": "Ngành", "faith": "Tôn giáo",
			"conversion": "Cải đạo sang", "scenario": "Kịch bản tương lai", "tone": "Sắc thái khoảnh khắc",
			"cosmology": "Vũ trụ quan", "realm": "Cõi giới", "role": "Vai trò", "file": "Tệp",
			"scene": "Nhãn cảnh", "fact": "Dữ kiện đời",
			"arc": "Mạch đời", "illness": "Bệnh tật", "major": "Biến cố lớn", "heavy": "Nhãn cảnh nặng",
			"small": "Lựa chọn nhỏ", "env": "Ngữ cảnh",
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
			"folk": "Tín ngưỡng dân gian", "jewish": "Do Thái giáo", "none": "Không tôn giáo", "other": "Tín ngưỡng khác", "shinto": "Thần đạo",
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
		arc: map[string]string{
			"love_family": "Tình yêu và gia đình", "schooling": "Học hành", "emigration": "Di cư và xuất ngoại",
			"business": "Cơ nghiệp", "work": "Công việc và sự nghiệp", "illness": "Bệnh tật",
			"late_life": "Tuổi già và nợ nần", "kin": "Bạn bè và họ hàng", "assisted_dying": "Lựa chọn cuối đời",
			"milestones": "Cột mốc đời người", "prison": "Ở tù", "service": "Đi nghĩa vụ quân sự",
			"hard_years": "Năm thiên tai", "karma": "Nợ ân oán", "world_shift": "Xoay thế tuyến", "kin_duties": "Bổn phận họ hàng, làng xóm", "homeward": "Nhớ quê và đường về", "courts": "Tòa án và xét xử", "women": "Đời người phụ nữ",
		},
		heavy: map[string]string{
			"suicide": "Tự tử", "sexual_violence": "Bạo lực tình dục", "violence": "Bạo lực",
			"drugs": "Ma túy", "abuse": "Bạo hành", "death_of_child": "Con nhỏ qua đời",
		},
		env: map[string]string{
			"home": "Hộ gia đình (home.*)", "home_has": "Đồ dùng trong nhà (home_has.*)", "kin": "Bạn bè và họ hàng (kin.*)", "karma": "Nợ ân oán (karma.*)",
			"world_now": "Thế tuyến đang diễn ra (world_now.*)", "world_ahead": "Thế tuyến sắp tới (world_ahead.*)",
			"abroad": "Sống ở nước ngoài", "in_school": "Đang đi học", "in_service": "Đang đi lính",
			"in_prison": "Đang ở tù", "in_care": "Đang ở viện dưỡng lão", "bank": "Ngân hàng",
			"stock_market": "Sàn chứng khoán", "state_housing": "Nhà nước cấp nhà", "disaster": "Năm thiên tai", "disaster_event": "Thiên tai có nguồn",
		},
		events: "biến cố và quyết định", moments: "khoảnh khắc",
		noteArc:     "Tính theo tệp chứa thẻ (bảng ánh xạ `arcs` trong collect.go); tệp khoảnh khắc cùng mạch cũng được tính. Dòng _any là mọi thẻ nằm ngoài các tệp đó.",
		noteIllness: "Thẻ và khoảnh khắc có `facts.illness == \"<id>\"` (hoặc `in [..]`) trong `when`, mỗi dòng một bệnh trong life.yml.",
		noteMajor:   "Thẻ có `salience: major` theo lãnh thổ và giai đoạn (cách tính như ma trận); dòng trống là một ô lãnh thổ-giai đoạn chưa có biến cố lớn.",
		noteHeavy:   "Thẻ và khoảnh khắc mang từng nhãn nặng; số nhạy cảm là phần cũng có `sensitive`. Không đặt mục tiêu: nhiều hơn chưa chắc tốt hơn.",
		noteSmall:   "Thẻ có `small: true` theo lứa tuổi (khoảng tuổi trong `when` của thẻ).",
		noteEnv:     "Số thẻ đọc từng điều kiện hộ gia đình hoặc vật chất; chỉ để tham khảo, không có mục tiêu.",
	}
}
