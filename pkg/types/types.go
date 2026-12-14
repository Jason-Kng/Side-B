package types

type ReleaseSummary struct {
	ID      int
	Artists string
	Title   string
	Year    int
	Country string
	Barcode string
}

type ReleaseData struct {
	Release Release
	Artists []Artist
	Links   []ReleaseArtist
	Tracks  []Track
}

type Release struct {
	ID          int
	MasterID    int
	Title       string
	ArtistsSort string
	Year        int
	ReleaseDate string
	Country     string
	Barcode     string
	Notes       string
	ThumbURL    string
	RawJSON     string
	FetchedAt   string
}

type Artist struct {
	ID       int
	Name     string
	ThumbURL string
}

type ReleaseArtist struct {
	ReleaseID int
	ArtistID  int
	Anv       string
	JoinStr   string
	Position  int
}

type Track struct {
	ReleaseID int
	Position  string
	Title     string
	Duration  string
	TrackIDX  int
	Type      string
}

type CollectionItem struct {
	ID                int
	ReleaseID         int
	DiscogsInstanceID int
	DateAcquired      string
	PersonalRating    int
	PersonalNotes     string
	SyncStatus        string
	CreatedAt         string
}

type Item struct {
	ID          int    `json:"id"`
	Status      string `json:"status"`
	Year        int    `json:"year"`
	ResourceURL string `json:"resource_url"`
	URI         string `json:"uri"`
	Artists     []struct {
		Name         string `json:"name"`
		Anv          string `json:"anv"`
		Join         string `json:"join"`
		Role         string `json:"role"`
		Tracks       string `json:"tracks"`
		ID           int    `json:"id"`
		ResourceURL  string `json:"resource_url"`
		ThumbnailURL string `json:"thumbnail_url"`
	} `json:"artists"`
	ArtistsSort string `json:"artists_sort"`
	Labels      []struct {
		Name           string `json:"name"`
		Catno          string `json:"catno"`
		EntityType     string `json:"entity_type"`
		EntityTypeName string `json:"entity_type_name"`
		ID             int    `json:"id"`
		ResourceURL    string `json:"resource_url"`
		ThumbnailURL   string `json:"thumbnail_url"`
	} `json:"labels"`
	Series    []any `json:"series"`
	Companies []struct {
		Name           string `json:"name"`
		Catno          string `json:"catno"`
		EntityType     string `json:"entity_type"`
		EntityTypeName string `json:"entity_type_name"`
		ID             int    `json:"id"`
		ResourceURL    string `json:"resource_url"`
		ThumbnailURL   string `json:"thumbnail_url,omitempty"`
	} `json:"companies"`
	Formats []struct {
		Name         string   `json:"name"`
		Qty          string   `json:"qty"`
		Descriptions []string `json:"descriptions"`
	} `json:"formats"`
	DataQuality       string  `json:"data_quality"`
	FormatQuantity    int     `json:"format_quantity"`
	DateAdded         string  `json:"date_added"`
	DateChanged       string  `json:"date_changed"`
	NumForSale        int     `json:"num_for_sale"`
	LowestPrice       float64 `json:"lowest_price"`
	MasterID          int     `json:"master_id"`
	MasterURL         string  `json:"master_url"`
	Title             string  `json:"title"`
	Country           string  `json:"country"`
	Released          string  `json:"released"`
	Notes             string  `json:"notes"`
	ReleasedFormatted string  `json:"released_formatted"`
	Identifiers       []struct {
		Type        string `json:"type"`
		Value       string `json:"value"`
		Description string `json:"description,omitempty"`
	} `json:"identifiers"`
	Genres    []string `json:"genres"`
	Styles    []string `json:"styles"`
	Tracklist []struct {
		Position string `json:"position"`
		Type     string `json:"type_"`
		Title    string `json:"title"`
		Duration string `json:"duration"`
	} `json:"tracklist"`
	Extraartists []struct {
		Name        string `json:"name"`
		Anv         string `json:"anv"`
		Join        string `json:"join"`
		Role        string `json:"role"`
		Tracks      string `json:"tracks"`
		ID          int    `json:"id"`
		ResourceURL string `json:"resource_url"`
	} `json:"extraartists"`
	Thumb           string `json:"thumb"`
	EstimatedWeight int    `json:"estimated_weight"`
	BlockedFromSale bool   `json:"blocked_from_sale"`
	IsOffensive     bool   `json:"is_offensive"`
}
