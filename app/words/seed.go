package words

import (
	"gorm.io/gorm"
)

// SeedWord 种子数据结构, 用于批量导入基础词.
type SeedWord struct {
	Text     string
	Pos      string
	IPA      string
	Category string
	ImageURL string // 主图 URL
}

// SeedBasicWords 返回 50 个 Tier 0 基础词的种子数据.
//
// 这些词是最基础的具体名词/形容词, 通过图片即可理解含义,
// 无需任何中文翻译. 图片来源: Pixabay (免费商用).
func SeedBasicWords() []SeedWord {
	return []SeedWord{
		// ---- fruit ----
		{Text: "apple", Pos: PosNoun, IPA: "/ˈæp.əl/", Category: "fruit", ImageURL: "https://cdn.pixabay.com/photo/2016/01/05/13/58/apple-1122537_640.jpg"},
		{Text: "banana", Pos: PosNoun, IPA: "/bəˈnæn.ə/", Category: "fruit", ImageURL: "https://cdn.pixabay.com/photo/2017/06/27/22/21/banana-2449019_640.jpg"},
		{Text: "orange", Pos: PosNoun, IPA: "/ˈɒr.ɪndʒ/", Category: "fruit", ImageURL: "https://cdn.pixabay.com/photo/2017/01/20/15/06/oranges-1995056_640.jpg"},
		{Text: "grape", Pos: PosNoun, IPA: "/ɡreɪp/", Category: "fruit", ImageURL: "https://cdn.pixabay.com/photo/2015/12/09/17/11/grapes-1084769_640.jpg"},
		{Text: "strawberry", Pos: PosNoun, IPA: "/ˈstrɔː.bər.i/", Category: "fruit", ImageURL: "https://cdn.pixabay.com/photo/2017/11/18/17/09/strawberry-2960533_640.jpg"},

		// ---- animal ----
		{Text: "cat", Pos: PosNoun, IPA: "/kæt/", Category: "animal", ImageURL: "https://cdn.pixabay.com/photo/2017/02/20/18/03/cat-2083492_640.jpg"},
		{Text: "dog", Pos: PosNoun, IPA: "/dɒɡ/", Category: "animal", ImageURL: "https://cdn.pixabay.com/photo/2016/12/13/05/15/puppy-1903313_640.jpg"},
		{Text: "bird", Pos: PosNoun, IPA: "/bɜːd/", Category: "animal", ImageURL: "https://cdn.pixabay.com/photo/2018/08/12/16/59/bird-3601194_640.jpg"},
		{Text: "fish", Pos: PosNoun, IPA: "/fɪʃ/", Category: "animal", ImageURL: "https://cdn.pixabay.com/photo/2016/11/29/09/32/koi-1868779_640.jpg"},
		{Text: "horse", Pos: PosNoun, IPA: "/hɔːs/", Category: "animal", ImageURL: "https://cdn.pixabay.com/photo/2019/07/11/15/34/horse-4331043_640.jpg"},

		// ---- body ----
		{Text: "hand", Pos: PosNoun, IPA: "/hænd/", Category: "body", ImageURL: "https://cdn.pixabay.com/photo/2016/11/29/01/34/hands-1866619_640.jpg"},
		{Text: "eye", Pos: PosNoun, IPA: "/aɪ/", Category: "body", ImageURL: "https://cdn.pixabay.com/photo/2017/04/03/16/32/eye-2198288_640.jpg"},
		{Text: "mouth", Pos: PosNoun, IPA: "/maʊθ/", Category: "body", ImageURL: "https://cdn.pixabay.com/photo/2017/06/23/04/49/lips-2433960_640.jpg"},
		{Text: "ear", Pos: PosNoun, IPA: "/ɪr/", Category: "body", ImageURL: "https://cdn.pixabay.com/photo/2013/10/07/18/52/ear-192781_640.jpg"},
		{Text: "foot", Pos: PosNoun, IPA: "/fʊt/", Category: "body", ImageURL: "https://cdn.pixabay.com/photo/2016/09/02/00/10/feet-1638105_640.jpg"},

		// ---- color ----
		{Text: "red", Pos: PosAdj, IPA: "/red/", Category: "color", ImageURL: "https://cdn.pixabay.com/photo/2015/11/07/11/17/red-1031405_640.jpg"},
		{Text: "blue", Pos: PosAdj, IPA: "/bluː/", Category: "color", ImageURL: "https://cdn.pixabay.com/photo/2016/06/02/02/33/triangles-1430105_640.png"},
		{Text: "green", Pos: PosAdj, IPA: "/ɡriːn/", Category: "color", ImageURL: "https://cdn.pixabay.com/photo/2015/01/07/15/51/woman-591576_640.jpg"},
		{Text: "yellow", Pos: PosAdj, IPA: "/ˈjel.oʊ/", Category: "color", ImageURL: "https://cdn.pixabay.com/photo/2016/03/08/20/03/flag-1244649_640.jpg"},
		{Text: "black", Pos: PosAdj, IPA: "/blæk/", Category: "color", ImageURL: "https://cdn.pixabay.com/photo/2016/03/26/22/21/black-1281656_640.jpg"},

		// ---- food ----
		{Text: "bread", Pos: PosNoun, IPA: "/bred/", Category: "food", ImageURL: "https://cdn.pixabay.com/photo/2016/03/26/22/52/bread-1281706_640.jpg"},
		{Text: "egg", Pos: PosNoun, IPA: "/eɡ/", Category: "food", ImageURL: "https://cdn.pixabay.com/photo/2017/04/05/01/12/egg-2203362_640.jpg"},
		{Text: "milk", Pos: PosNoun, IPA: "/mɪlk/", Category: "food", ImageURL: "https://cdn.pixabay.com/photo/2017/07/05/15/41/milk-2474993_640.jpg"},
		{Text: "rice", Pos: PosNoun, IPA: "/raɪs/", Category: "food", ImageURL: "https://cdn.pixabay.com/photo/2016/02/29/05/46/rice-1228437_640.jpg"},
		{Text: "water", Pos: PosNoun, IPA: "/ˈwɔː.tər/", Category: "food", ImageURL: "https://cdn.pixabay.com/photo/2014/09/25/20/05/water-460551_640.jpg"},

		// ---- nature ----
		{Text: "sun", Pos: PosNoun, IPA: "/sʌn/", Category: "nature", ImageURL: "https://cdn.pixabay.com/photo/2016/11/29/05/45/astronomy-1867616_640.jpg"},
		{Text: "moon", Pos: PosNoun, IPA: "/muːn/", Category: "nature", ImageURL: "https://cdn.pixabay.com/photo/2016/01/09/18/27/moon-1130864_640.jpg"},
		{Text: "tree", Pos: PosNoun, IPA: "/triː/", Category: "nature", ImageURL: "https://cdn.pixabay.com/photo/2015/12/01/20/28/tree-1072648_640.jpg"},
		{Text: "flower", Pos: PosNoun, IPA: "/ˈflaʊ.ər/", Category: "nature", ImageURL: "https://cdn.pixabay.com/photo/2015/04/19/08/32/marguerite-729510_640.jpg"},
		{Text: "rain", Pos: PosNoun, IPA: "/reɪn/", Category: "nature", ImageURL: "https://cdn.pixabay.com/photo/2016/11/14/03/16/rain-1822487_640.jpg"},

		// ---- object ----
		{Text: "book", Pos: PosNoun, IPA: "/bʊk/", Category: "object", ImageURL: "https://cdn.pixabay.com/photo/2015/11/19/21/10/glasses-1052010_640.jpg"},
		{Text: "chair", Pos: PosNoun, IPA: "/tʃer/", Category: "object", ImageURL: "https://cdn.pixabay.com/photo/2016/11/19/15/40/chair-1840011_640.jpg"},
		{Text: "table", Pos: PosNoun, IPA: "/ˈteɪ.bəl/", Category: "object", ImageURL: "https://cdn.pixabay.com/photo/2017/08/02/01/01/living-room-2569325_640.jpg"},
		{Text: "door", Pos: PosNoun, IPA: "/dɔːr/", Category: "object", ImageURL: "https://cdn.pixabay.com/photo/2017/03/28/12/17/door-2181977_640.jpg"},
		{Text: "cup", Pos: PosNoun, IPA: "/kʌp/", Category: "object", ImageURL: "https://cdn.pixabay.com/photo/2016/11/18/14/05/brick-2963920_640.jpg"},

		// ---- action (basic verbs, depicted by image) ----
		{Text: "run", Pos: PosVerb, IPA: "/rʌn/", Category: "action", ImageURL: "https://cdn.pixabay.com/photo/2016/11/18/15/31/man-2964481_640.jpg"},
		{Text: "eat", Pos: PosVerb, IPA: "/iːt/", Category: "action", ImageURL: "https://cdn.pixabay.com/photo/2015/03/26/09/39/cupcakes-690040_640.jpg"},
		{Text: "sleep", Pos: PosVerb, IPA: "/sliːp/", Category: "action", ImageURL: "https://cdn.pixabay.com/photo/2017/01/31/21/23/cat-2027400_640.jpg"},
		{Text: "walk", Pos: PosVerb, IPA: "/wɔːk/", Category: "action", ImageURL: "https://cdn.pixabay.com/photo/2016/11/22/19/08/adventure-1850178_640.jpg"},
		{Text: "drink", Pos: PosVerb, IPA: "/drɪŋk/", Category: "action", ImageURL: "https://cdn.pixabay.com/photo/2015/07/09/22/45/tree-838667_640.jpg"},

		// ---- size/shape ----
		{Text: "big", Pos: PosAdj, IPA: "/bɪɡ/", Category: "size", ImageURL: "https://cdn.pixabay.com/photo/2016/11/14/04/45/elephant-1822636_640.jpg"},
		{Text: "small", Pos: PosAdj, IPA: "/smɔːl/", Category: "size", ImageURL: "https://cdn.pixabay.com/photo/2014/10/01/10/11/ladybug-468168_640.jpg"},
		{Text: "hot", Pos: PosAdj, IPA: "/hɒt/", Category: "temperature", ImageURL: "https://cdn.pixabay.com/photo/2016/11/18/17/46/bonfire-2964976_640.jpg"},
		{Text: "cold", Pos: PosAdj, IPA: "/koʊld/", Category: "temperature", ImageURL: "https://cdn.pixabay.com/photo/2015/12/01/20/28/snow-1072649_640.jpg"},

		// ---- number (depicted visually) ----
		{Text: "one", Pos: PosNoun, IPA: "/wʌn/", Category: "number", ImageURL: "https://cdn.pixabay.com/photo/2013/07/13/12/47/number-160095_640.png"},
		{Text: "two", Pos: PosNoun, IPA: "/tuː/", Category: "number", ImageURL: "https://cdn.pixabay.com/photo/2013/07/13/12/47/number-160096_640.png"},
		{Text: "three", Pos: PosNoun, IPA: "/θriː/", Category: "number", ImageURL: "https://cdn.pixabay.com/photo/2013/07/13/12/47/number-160097_640.png"},

		// ---- family ----
		{Text: "baby", Pos: PosNoun, IPA: "/ˈbeɪ.bi/", Category: "family", ImageURL: "https://cdn.pixabay.com/photo/2017/11/10/08/08/baby-2935722_640.jpg"},
		{Text: "man", Pos: PosNoun, IPA: "/mæn/", Category: "family", ImageURL: "https://cdn.pixabay.com/photo/2016/11/21/12/42/beard-1845166_640.jpg"},
		{Text: "woman", Pos: PosNoun, IPA: "/ˈwʊm.ən/", Category: "family", ImageURL: "https://cdn.pixabay.com/photo/2016/11/29/13/14/attractive-1869761_640.jpg"},
	}
}

// RunSeed 将种子数据写入数据库. 已存在的词条 (text+pos) 会跳过.
//
// 返回实际新增的词条数.
func RunSeed(db *gorm.DB) (int, error) {
	repo := NewRepository(db)
	seeds := SeedBasicWords()
	created := 0

	for _, s := range seeds {
		existing, err := repo.FindWordByText(s.Text, s.Pos)
		if err != nil {
			return created, err
		}
		if existing != nil {
			continue
		}

		w := &Word{
			Text:          s.Text,
			Pos:           s.Pos,
			IPA:           s.IPA,
			Tier:          0,
			Category:      s.Category,
			FrequencyRank: created + 1, // 简单按插入顺序排
			Status:        StatusPublished,
		}
		if err := repo.CreateWord(w); err != nil {
			return created, err
		}

		if s.ImageURL != "" {
			img := &WordImage{
				WordID:   w.ID,
				ImageURL: s.ImageURL,
				Source:   "pixabay",
			}
			if err := repo.AddImage(img); err != nil {
				return created, err
			}
		}
		created++
	}
	return created, nil
}
