package hikarinagi

import (
	"strconv"
	"time"
)

type listDTO[T any] struct {
	Items []T `json:"items"`
}

type imageDTO struct {
	URL       string  `json:"url"`
	Width     *int    `json:"width"`
	Height    *int    `json:"height"`
	ThumbHash *string `json:"thumb_hash"`
	Sexual    *int    `json:"sexual"`
	Violence  *int    `json:"violence"`
}

type coverDTO struct {
	imageDTO
	Votes    int     `json:"votes"`
	Language *string `json:"language"`
	Kind     *string `json:"kind"`
}

type nameDTO struct {
	Original string  `json:"original"`
	Chinese  *string `json:"chinese"`
	English  *string `json:"english"`
}

type introDTO struct {
	Original          *string `json:"original"`
	Chinese           *string `json:"chinese"`
	MachineTranslated bool    `json:"chinese_machine_translated"`
	English           *string `json:"english"`
}

type releaseDateDTO struct {
	Date   *string `json:"date"`
	Status *string `json:"status"`
}

type makerDTO struct {
	Name       string `json:"name"`
	ProducerID *int   `json:"producer_id"`
}

type creditDTO struct {
	makerDTO
	Code     string    `json:"code"`
	Role     *string   `json:"role"`
	SongKind *string   `json:"song_kind"`
	Image    *imageDTO `json:"image"`
}

type voiceDTO struct {
	Name        string  `json:"name"`
	ChineseName *string `json:"chinese_name"`
}

type castDTO struct {
	CharacterID int        `json:"character_id"`
	Name        nameDTO    `json:"name"`
	Image       *imageDTO  `json:"image"`
	CastRole    *string    `json:"cast_role"`
	Protagonist bool       `json:"protagonist"`
	Voices      []voiceDTO `json:"voices"`
}

type workRefDTO struct {
	Type string `json:"type"`
	ID   int    `json:"id"`
}

type relationDTO struct {
	Relation string     `json:"relation"`
	Work     workRefDTO `json:"work"`
}

type storeDTO struct {
	Channel string  `json:"channel"`
	URL     *string `json:"url"`
}

type releaseDTO struct {
	Bundle bool       `json:"bundle"`
	Stores []storeDTO `json:"stores"`
}

type tagDTO struct {
	Name string `json:"name"`
}

type externalIDDTO struct {
	Site  string `json:"site"`
	Value string `json:"value"`
}

type websiteDTO struct {
	Kind string `json:"kind"`
	URL  string `json:"url"`
}

type galgameDTO struct {
	ID               int             `json:"id"`
	Title            nameDTO         `json:"title"`
	Aliases          []string        `json:"aliases"`
	Intro            introDTO        `json:"intro"`
	Genre            *string         `json:"genre"`
	Release          releaseDateDTO  `json:"release"`
	Platforms        []string        `json:"platforms"`
	OriginalLanguage *string         `json:"original_language"`
	NSFW             bool            `json:"nsfw"`
	Developers       []makerDTO      `json:"developers"`
	Covers           []coverDTO      `json:"covers"`
	Screenshots      []imageDTO      `json:"screenshots"`
	Website          *string         `json:"website"`
	ExternalIDs      []externalIDDTO `json:"external_ids"`
	Tags             []tagDTO        `json:"tags"`
}

type galgameLineDTO struct {
	galgameDTO
	Releases   []releaseDTO  `json:"releases"`
	Credits    []creditDTO   `json:"credits"`
	Characters []castDTO     `json:"characters"`
	Relations  []relationDTO `json:"relations"`
}

type producerDTO struct {
	ID          int             `json:"id"`
	Name        nameDTO         `json:"name"`
	Aliases     []string        `json:"aliases"`
	Intro       introDTO        `json:"intro"`
	Image       *imageDTO       `json:"image"`
	Location    *string         `json:"location"`
	Founded     releaseDateDTO  `json:"founded"`
	Websites    []websiteDTO    `json:"websites"`
	ExternalIDs []externalIDDTO `json:"external_ids"`
}

type genderDTO struct {
	Code string `json:"code"`
}

type factDTO struct {
	Value *float64 `json:"value"`
}

type birthdayDTO struct {
	Month *int `json:"month"`
	Day   *int `json:"day"`
}

type measurementsDTO struct {
	Bust  *float64 `json:"bust"`
	Waist *float64 `json:"waist"`
	Hips  *float64 `json:"hips"`
	Cup   *string  `json:"cup"`
}

type characterDTO struct {
	ID           int              `json:"id"`
	Name         nameDTO          `json:"name"`
	Aliases      []string         `json:"aliases"`
	Intro        introDTO         `json:"intro"`
	Image        *imageDTO        `json:"image"`
	Gender       *genderDTO       `json:"gender"`
	Age          *factDTO         `json:"age"`
	Birthday     *birthdayDTO     `json:"birthday"`
	Height       *factDTO         `json:"height"`
	Weight       *factDTO         `json:"weight"`
	Measurements *measurementsDTO `json:"measurements"`
	BloodType    *string          `json:"blood_type"`
	ExternalIDs  []externalIDDTO  `json:"external_ids"`
}

type searchHitDTO struct {
	Type   string     `json:"type"`
	ID     int        `json:"id"`
	Title  *nameDTO   `json:"title"`
	Name   *nameDTO   `json:"name"`
	Cover  *imageDTO  `json:"cover"`
	Image  *imageDTO  `json:"image"`
	Makers []makerDTO `json:"makers"`
}

type searchPageDTO struct {
	Items []searchHitDTO `json:"items"`
	Meta  struct {
		TotalItems int `json:"total_items"`
	} `json:"meta"`
}

type changeDTO struct {
	Type       string `json:"type"`
	ResourceID int    `json:"resource_id"`
	Kind       string `json:"kind"`
	MergedInto *int   `json:"merged_into"`
}

type changesDTO struct {
	Items   []changeDTO `json:"items"`
	Cursor  string      `json:"cursor"`
	HasMore bool        `json:"has_more"`
}

type snapshotFileDTO struct {
	Type  string `json:"type"`
	URL   string `json:"url"`
	Count int    `json:"count"`
}

type snapshotDTO struct {
	Cursor    string            `json:"cursor"`
	CreatedAt time.Time         `json:"created_at"`
	Files     []snapshotFileDTO `json:"files"`
}

func itoa(value int) string {
	return strconv.Itoa(value)
}
